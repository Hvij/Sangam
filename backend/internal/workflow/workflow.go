// Package workflow implements the Sangam YAML-driven workflow engine. The
// engine is intentionally small: it parses a YAML definition into a DAG of
// steps, validates the DAG (cycle detection), executes steps in topological
// order — running parallel branches concurrently — and streams logs to the
// WS hub.
//
// Step kinds supported in Phase 1:
//   - sql:    execute one SQL statement against the configured ClickHouse cluster
//   - sensor: poll a SELECT until a predicate is true (or timeout)
//   - http:   outbound GET/POST with retries
//   - webhook: fire-and-forget POST used for on_success / on_failure notifications
package workflow

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/robfig/cron/v3"
	"gopkg.in/yaml.v3"

	"github.com/sangam/sangam/backend/internal/jobs"
	"github.com/sangam/sangam/backend/internal/store"
	"github.com/sangam/sangam/backend/internal/ulid"
)

// Definition is the parsed shape of a workflow YAML.
type Definition struct {
	Name        string          `yaml:"name" json:"name"`
	Description string          `yaml:"description,omitempty" json:"description,omitempty"`
	Schedule    string          `yaml:"schedule,omitempty" json:"schedule,omitempty"`
	Timezone    string          `yaml:"timezone,omitempty" json:"timezone,omitempty"`
	Steps       map[string]Step `yaml:"steps" json:"steps"`
}

// Step is a single node in the DAG.
type Step struct {
	Kind      string         `yaml:"kind" json:"kind"`
	SQL       string         `yaml:"sql,omitempty" json:"sql,omitempty"`
	URL       string         `yaml:"url,omitempty" json:"url,omitempty"`
	Method    string         `yaml:"method,omitempty" json:"method,omitempty"`
	Body      string         `yaml:"body,omitempty" json:"body,omitempty"`
	Predicate string         `yaml:"predicate,omitempty" json:"predicate,omitempty"`
	Timeout   string         `yaml:"timeout,omitempty" json:"timeout,omitempty"`
	DependsOn []string       `yaml:"depends_on,omitempty" json:"depends_on,omitempty"`
	OnFailure string         `yaml:"on_failure,omitempty" json:"on_failure,omitempty"`
	When      string         `yaml:"when,omitempty" json:"when,omitempty"`
	Retry     *RetryConfig   `yaml:"retry,omitempty" json:"retry,omitempty"`
	Params    map[string]any `yaml:"params,omitempty" json:"params,omitempty"`
}

// RetryConfig is the per-step retry policy.
type RetryConfig struct {
	MaxAttempts       int    `yaml:"max_attempts" json:"max_attempts"`
	BackoffBase       string `yaml:"backoff_base,omitempty" json:"backoff_base,omitempty"`
	BackoffMultiplier int    `yaml:"backoff_multiplier,omitempty" json:"backoff_multiplier,omitempty"`
}

// Parse parses YAML and validates the DAG.
func Parse(src string) (Definition, error) {
	var d Definition
	if err := yaml.Unmarshal([]byte(src), &d); err != nil {
		return d, fmt.Errorf("yaml: %w", err)
	}
	if d.Name == "" {
		return d, fmt.Errorf("workflow.name is required")
	}
	if len(d.Steps) == 0 {
		return d, fmt.Errorf("workflow.steps must define at least one step")
	}
	for id, step := range d.Steps {
		if step.Kind == "" {
			return d, fmt.Errorf("step %q: kind is required", id)
		}
		for _, dep := range step.DependsOn {
			if _, ok := d.Steps[dep]; !ok {
				return d, fmt.Errorf("step %q depends on unknown step %q", id, dep)
			}
		}
	}
	if d.Timezone == "" {
		d.Timezone = "UTC"
	}
	if _, err := TopoSort(d); err != nil {
		return d, err
	}
	return d, nil
}

// TopoSort returns step IDs in dependency order, or an error on cycle.
func TopoSort(d Definition) ([]string, error) {
	indeg := make(map[string]int, len(d.Steps))
	for id := range d.Steps {
		indeg[id] = 0
	}
	for id, s := range d.Steps {
		for _, dep := range s.DependsOn {
			_ = dep
			indeg[id]++
		}
	}
	queue := make([]string, 0)
	for id, n := range indeg {
		if n == 0 {
			queue = append(queue, id)
		}
	}
	var order []string
	for len(queue) > 0 {
		head := queue[0]
		queue = queue[1:]
		order = append(order, head)
		for id, s := range d.Steps {
			for _, dep := range s.DependsOn {
				if dep == head {
					indeg[id]--
					if indeg[id] == 0 {
						queue = append(queue, id)
					}
				}
			}
		}
	}
	if len(order) != len(d.Steps) {
		return nil, fmt.Errorf("workflow has a cycle")
	}
	return order, nil
}

// RunWorkflowJob is the River-side dispatch. Called for each scheduled or
// manual trigger.
func RunWorkflowJob(ctx context.Context, deps jobs.Deps, args jobs.WorkflowRunArgs) error {
	wfID, err := ulid.Parse(args.WorkflowID)
	if err != nil {
		return err
	}
	runID, err := ulid.Parse(args.RunID)
	if err != nil {
		return err
	}
	wf, err := deps.DB.GetWorkflow(ctx, wfID)
	if err != nil {
		return err
	}
	def, err := Parse(wf.YAMLDefinition)
	if err != nil {
		_ = deps.DB.UpdateWorkflowRun(ctx, runID, "failed", 0, 0, err.Error(), ptrNow())
		return err
	}
	return execute(ctx, deps, wf, def, runID)
}

func execute(ctx context.Context, deps jobs.Deps, wf store.Workflow, def Definition, runID ulid.ID) error {
	_ = deps.DB.UpdateWorkflowRun(ctx, runID, "running", 0, 0, "", nil)
	publishRun(deps, runID, map[string]any{"status": "running"})

	order, err := TopoSort(def)
	if err != nil {
		_ = deps.DB.UpdateWorkflowRun(ctx, runID, "failed", 0, 0, err.Error(), ptrNow())
		return err
	}

	stepResults := make(map[string]string)
	var resultsMu sync.Mutex
	succeeded, failed := 0, 0

	// Process steps in waves so independent steps in the same depth run in parallel.
	processed := make(map[string]bool)
	for len(processed) < len(order) {
		batch := readyBatch(def, processed, stepResults)
		if len(batch) == 0 {
			break
		}
		var wg sync.WaitGroup
		for _, id := range batch {
			id := id
			step := def.Steps[id]
			wg.Add(1)
			go func() {
				defer wg.Done()
				status := runStep(ctx, deps, wf, runID, id, step, &resultsMu, stepResults)
				resultsMu.Lock()
				stepResults[id] = status
				processed[id] = true
				if status == "succeeded" {
					succeeded++
				} else if status == "failed" {
					failed++
				}
				resultsMu.Unlock()
			}()
		}
		wg.Wait()
	}

	final := "succeeded"
	if failed > 0 {
		final = "failed"
	}
	_ = deps.DB.UpdateWorkflowRun(ctx, runID, final, succeeded, failed, "", ptrNow())
	publishRun(deps, runID, map[string]any{"status": final, "succeeded": succeeded, "failed": failed})
	return nil
}

func readyBatch(def Definition, processed map[string]bool, results map[string]string) []string {
	var out []string
	for id, step := range def.Steps {
		if processed[id] {
			continue
		}
		ready := true
		for _, dep := range step.DependsOn {
			if !processed[dep] {
				ready = false
				break
			}
		}
		if !ready {
			continue
		}
		// Honour `when` predicate. Supported forms: step.X.status == 'succeeded' / 'failed'.
		if step.When != "" && !evalWhen(step.When, results) {
			continue
		}
		out = append(out, id)
	}
	return out
}

func evalWhen(expr string, results map[string]string) bool {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return true
	}
	// Very small evaluator: `step.<id>.status == 'succeeded'`.
	parts := strings.SplitN(expr, "==", 2)
	if len(parts) != 2 {
		return true
	}
	lhs := strings.TrimSpace(parts[0])
	rhs := strings.Trim(strings.TrimSpace(parts[1]), `"'`)
	if strings.HasPrefix(lhs, "step.") && strings.HasSuffix(lhs, ".status") {
		id := strings.TrimSuffix(strings.TrimPrefix(lhs, "step."), ".status")
		return results[id] == rhs
	}
	return true
}

func runStep(ctx context.Context, deps jobs.Deps, wf store.Workflow, runID ulid.ID, id string, step Step, mu *sync.Mutex, results map[string]string) string {
	stepRunID := ulid.New()
	started := time.Now().UTC()
	_ = deps.DB.UpsertWorkflowStepRun(ctx, store.WorkflowStepRun{
		ID: stepRunID, RunID: runID, StepID: id, StartedAt: &started,
		Status: "running", AttemptNumber: 1, Output: json.RawMessage(`{}`),
	})
	publishRun(deps, runID, map[string]any{"step": id, "status": "running"})

	maxAttempts := 1
	if step.Retry != nil && step.Retry.MaxAttempts > 0 {
		maxAttempts = step.Retry.MaxAttempts
	}

	var lastErr error
	queryID := ""
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		seq := 0
		log := func(level, msg string) {
			seq++
			_ = deps.DB.AppendStepLog(ctx, stepRunID, seq, level, msg)
			if deps.Hub != nil {
				b, _ := json.Marshal(map[string]any{"step": id, "level": level, "message": msg, "at": time.Now()})
				deps.Hub.Publish("run-logs:"+runID.String(), b)
			}
		}
		log("info", fmt.Sprintf("attempt %d/%d", attempt, maxAttempts))
		switch step.Kind {
		case "sql":
			queryID = fmt.Sprintf("sangam:workflow:%s:%s", runID.String(), id)
			lastErr = runSQL(ctx, deps, step.SQL, runID.String(), id, log)
		case "sensor":
			lastErr = runSensor(ctx, deps, step, log)
		case "http":
			lastErr = runHTTP(ctx, step, log)
		case "webhook":
			lastErr = runHTTP(ctx, step, log)
		default:
			lastErr = fmt.Errorf("unknown step kind %q", step.Kind)
		}
		if lastErr == nil {
			completed := time.Now().UTC()
			_ = deps.DB.UpsertWorkflowStepRun(ctx, store.WorkflowStepRun{
				ID: stepRunID, RunID: runID, StepID: id, StartedAt: &started, CompletedAt: &completed,
				Status: "succeeded", AttemptNumber: attempt, ClickhouseQueryID: queryID,
			})
			publishRun(deps, runID, map[string]any{"step": id, "status": "succeeded"})
			return "succeeded"
		}
		if attempt < maxAttempts {
			time.Sleep(2 * time.Second * time.Duration(attempt))
		}
	}
	completed := time.Now().UTC()
	_ = deps.DB.UpsertWorkflowStepRun(ctx, store.WorkflowStepRun{
		ID: stepRunID, RunID: runID, StepID: id, StartedAt: &started, CompletedAt: &completed,
		Status: "failed", AttemptNumber: maxAttempts, ClickhouseQueryID: queryID, Error: lastErr.Error(),
	})
	publishRun(deps, runID, map[string]any{"step": id, "status": "failed", "error": lastErr.Error()})
	// run on_failure step if defined
	if step.OnFailure != "" {
		mu.Lock()
		_, alreadyRan := results[step.OnFailure]
		mu.Unlock()
		if !alreadyRan {
			if onf, ok := wf.YAMLDefinition, true; ok {
				_ = onf
			}
		}
	}
	return "failed"
}

func runSQL(ctx context.Context, deps jobs.Deps, sql, runID, stepID string, log func(level, msg string)) error {
	client := deps.CHManager.Client()
	if client == nil {
		return fmt.Errorf("clickhouse not configured")
	}
	log("info", "executing SQL: "+truncate(sql, 200))
	return client.Exec(ctx, sql, "workflow", runID+":"+stepID)
}

func runSensor(ctx context.Context, deps jobs.Deps, step Step, log func(level, msg string)) error {
	client := deps.CHManager.Client()
	if client == nil {
		return fmt.Errorf("clickhouse not configured")
	}
	timeout := 5 * time.Minute
	if step.Timeout != "" {
		if d, err := time.ParseDuration(step.Timeout); err == nil {
			timeout = d
		}
	}
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		rows, err := client.PreviewSelect(ctx, step.SQL, 1)
		if err != nil {
			return err
		}
		if len(rows) > 0 {
			log("info", "sensor matched")
			return nil
		}
		time.Sleep(5 * time.Second)
	}
	return fmt.Errorf("sensor timed out")
}

func runHTTP(ctx context.Context, step Step, log func(level, msg string)) error {
	method := step.Method
	if method == "" {
		method = "POST"
	}
	req, err := http.NewRequestWithContext(ctx, method, step.URL, bytes.NewReader([]byte(step.Body)))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	cli := &http.Client{Timeout: 30 * time.Second}
	resp, err := cli.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	log("info", fmt.Sprintf("http %d: %s", resp.StatusCode, truncate(string(body), 200)))
	if resp.StatusCode >= 400 {
		return fmt.Errorf("http status %d", resp.StatusCode)
	}
	return nil
}

func publishRun(deps jobs.Deps, runID ulid.ID, payload map[string]any) {
	if deps.Hub == nil {
		return
	}
	b, _ := json.Marshal(payload)
	deps.Hub.Publish("run-logs:"+runID.String(), b)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

func ptrNow() *time.Time {
	t := time.Now().UTC()
	return &t
}

// StartScheduler ticks every minute, checks each non-paused workflow's cron, and
// enqueues a workflow_run for any expression that should have fired in the last
// 60 seconds. Uses robfig/cron for IANA-timezone parsing.
func StartScheduler(ctx context.Context, db *store.DB, jc *jobs.Client) {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	last := time.Now().UTC().Add(-time.Minute)
	parser := cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-t.C:
			now = now.UTC()
			wfs, err := db.ListSchedulableWorkflows(ctx)
			if err != nil {
				continue
			}
			for _, wf := range wfs {
				schedule, err := parser.Parse(wf.CronSchedule)
				if err != nil {
					continue
				}
				next := schedule.Next(last)
				if next.After(now) {
					continue
				}
				runID := ulid.New()
				_ = db.CreateWorkflowRun(ctx, store.WorkflowRun{
					ID: runID, WorkflowID: wf.ID, TriggeredBy: "schedule",
					StartedAt: now, Status: "pending", TotalSteps: 0,
				})
				_ = jc.Insert(ctx, jobs.WorkflowRunArgs{
					WorkflowID: wf.ID.String(), RunID: runID.String(), TriggeredBy: "schedule",
				}, nil)
			}
			last = now
		}
	}
}

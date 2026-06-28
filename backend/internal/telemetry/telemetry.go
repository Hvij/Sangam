// Package telemetry sends opt-in anonymous usage pings.
//
// Payload schema (JSON):
//
//	{
//	  "version": "v1.0.0",
//	  "build_sha": "abc1234",
//	  "features": { "kafka_pipeline_created": 3 },
//	  "sent_at": "2026-06-28T12:00:00Z"
//	}
//
// The payload never includes table names, SQL queries, credentials, hostnames,
// or any other customer-identifying data. See docs/features/19-opt-in-telemetry.md.
package telemetry

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"math/rand/v2"
	"net/http"
	"sync"
	"time"

	"github.com/sangam/sangam/backend/internal/version"
)

const (
	defaultEndpoint = "https://telemetry.sangam.dev/v1/events"
	defaultInterval = 24 * time.Hour
)

// Payload is the anonymous telemetry ping body.
type Payload struct {
	Version  string           `json:"version"`
	BuildSHA string           `json:"build_sha"`
	Features map[string]int64 `json:"features"`
	SentAt   string           `json:"sent_at"`
}

// Registry holds anonymous feature counters keyed by stable feature names.
type Registry struct {
	mu       sync.Mutex
	counters map[string]int64
}

// DefaultRegistry is the process-wide counter registry used by the reporter.
var DefaultRegistry = NewRegistry()

// NewRegistry returns an empty counter registry.
func NewRegistry() *Registry {
	return &Registry{counters: make(map[string]int64)}
}

// Inc increments the named feature counter by one.
func (r *Registry) Inc(name string) {
	r.IncBy(name, 1)
}

// IncBy increments the named feature counter by n.
func (r *Registry) IncBy(name string, n int64) {
	if n <= 0 {
		return
	}
	r.mu.Lock()
	r.counters[name] += n
	r.mu.Unlock()
}

// Snapshot returns a copy of the current counters.
func (r *Registry) Snapshot() map[string]int64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make(map[string]int64, len(r.counters))
	for k, v := range r.counters {
		out[k] = v
	}
	return out
}

// Inc increments a counter on DefaultRegistry.
func Inc(name string) {
	DefaultRegistry.Inc(name)
}

// ReporterConfig configures the periodic telemetry reporter.
type ReporterConfig struct {
	Enabled  bool
	Endpoint string
	Interval time.Duration
	Registry *Registry
	Client   *http.Client
	Now      func() time.Time
}

// Reporter sends anonymous usage pings on a fixed interval with jitter.
type Reporter struct {
	enabled  bool
	endpoint string
	interval time.Duration
	registry *Registry
	client   *http.Client
	now      func() time.Time
}

// NewReporter builds a reporter. When Enabled is false, Run is a no-op.
func NewReporter(cfg ReporterConfig) *Reporter {
	endpoint := cfg.Endpoint
	if endpoint == "" {
		endpoint = defaultEndpoint
	}
	interval := cfg.Interval
	if interval == 0 {
		interval = defaultInterval
	}
	reg := cfg.Registry
	if reg == nil {
		reg = DefaultRegistry
	}
	client := cfg.Client
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	now := cfg.Now
	if now == nil {
		now = time.Now
	}
	return &Reporter{
		enabled:  cfg.Enabled,
		endpoint: endpoint,
		interval: interval,
		registry: reg,
		client:   client,
		now:      now,
	}
}

// Run sends periodic pings until ctx is cancelled. Disabled reporters return
// immediately without making HTTP calls. Failures are silent (air-gap friendly).
func (r *Reporter) Run(ctx context.Context) {
	if !r.enabled {
		return
	}

	timer := time.NewTimer(r.initialDelay())
	defer timer.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			_ = r.ping(ctx)
			timer.Reset(r.interval + r.jitter())
		}
	}
}

func (r *Reporter) initialDelay() time.Duration {
	return r.jitter()
}

func (r *Reporter) jitter() time.Duration {
	max := r.interval / 12
	if max <= 0 {
		return 0
	}
	return time.Duration(rand.Int64N(int64(max)))
}

func (r *Reporter) buildPayload() Payload {
	info := version.Current()
	features := r.registry.Snapshot()
	if features == nil {
		features = map[string]int64{}
	}
	return Payload{
		Version:  info.Version,
		BuildSHA: info.BuildSHA,
		Features: features,
		SentAt:   r.now().UTC().Format(time.RFC3339),
	}
}

func (r *Reporter) ping(ctx context.Context) error {
	body, err := json.Marshal(r.buildPayload())
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, r.endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := r.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	return nil
}

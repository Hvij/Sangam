// Package health is the shared model for "is this thing all right?". Modules
// register a Provider for each kind of subject they own. The engine checks every
// subject on the workspace's schedule, scores it, keeps its history, and opens
// and resolves issues.
package health

import (
	"context"
	"regexp"
	"strings"
	"time"
)

// State is the outcome of one check.
type State string

// Check states.
const (
	OK   State = "ok"
	Warn State = "warn"
	Crit State = "crit"
	Skip State = "skip" // could not be judged, for example a missing grant
)

// Check is one question asked about a subject.
type Check struct {
	Key    string `json:"key"` // stable: issues are tracked by it
	Title  string `json:"title"`
	State  State  `json:"state"`
	Detail string `json:"detail"`
	Hint   string `json:"hint,omitempty"` // how to fix it, when not OK
	Fatal  bool   `json:"-"`              // nothing else could be judged; if also Crit, score 0
}

// Table is supporting data for people and agents, such as lag per topic.
type Table struct {
	Title   string   `json:"title"`
	Columns []string `json:"columns"`
	Rows    [][]any  `json:"rows"`
}

// Report is everything learned in one round.
type Report struct {
	Checks []Check `json:"checks"`
	Tables []Table `json:"tables"`
}

// Subject is something whose health is tracked.
type Subject struct {
	WorkspaceID string
	Kind        string
	ID          string
	Name        string
}

// Provider supplies the subjects of one kind and knows how to check them.
type Provider interface {
	Kind() string
	// Subjects lists every subject in every workspace. It reads only the state
	// database, because it runs on each tick.
	Subjects(ctx context.Context) ([]Subject, error)
	// Check examines one subject. It must respect ctx's deadline.
	Check(ctx context.Context, s Subject) Report
}

// Health of a subject.
type Health struct {
	SubjectID   string    `json:"subject_id"`
	SubjectKind string    `json:"subject_kind"`
	At          time.Time `json:"at"`
	Status      string    `json:"status"` // healthy, warning, critical, unknown
	Score       int       `json:"score"`  // 0 to 100
	Checks      []Check   `json:"checks"`
	Tables      []Table   `json:"tables"`
}

// Score turns checks into a status and a 0-100 score. A warning costs 15 points
// and a critical check 40, so one critical problem always ranks below two
// warnings. Without a problem, a subject is only healthy if at least half of its
// checks could be judged.
func Score(checks []Check) (status string, score int) {
	status, score = "unknown", 100
	judged, skipped := 0, 0
	for _, c := range checks {
		switch c.State {
		case Crit:
			status, score = "critical", score-40
			if c.Fatal {
				return status, 0
			}
		case Warn:
			score -= 15
			if status != "critical" {
				status = "warning"
			}
		case OK:
			if status == "unknown" {
				status = "healthy"
			}
		}
		if c.State != Skip {
			judged++
		} else if skipped++; c.Fatal {
			skipped = len(checks)
		}
	}
	if judged == 0 || status == "healthy" && skipped > judged {
		return "unknown", 0
	}
	return status, max(score, 5)
}

var (
	urlCredentials = regexp.MustCompile(`(://)[^/\s:@]+:[^/\s@]+@`)
	keyCredentials = regexp.MustCompile(`(?i)\b(password|secret|token|secret_access_key|sasl[._]password)(\s*[=:]\s*)['"]?[^\s'",;)]+['"]?`)
)

// Redact removes credentials and stack traces from error text that came from
// another system, and shortens it.
func Redact(s string) string {
	if i := strings.Index(s, "Stack trace (when copying"); i > 0 {
		s = strings.TrimRight(s[:i], ", \n")
	}
	s = urlCredentials.ReplaceAllString(s, "${1}***@")
	s = keyCredentials.ReplaceAllString(s, "${1}${2}***")
	if r := []rune(s); len(r) > 600 {
		s = string(r[:600]) + "…"
	}
	return s
}

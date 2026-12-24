package health

import (
	"strings"
	"testing"
)

func TestScore(t *testing.T) {
	ok, warn, crit, skip := Check{State: OK}, Check{State: Warn}, Check{State: Crit}, Check{State: Skip}
	fatal := Check{State: Crit, Fatal: true}
	for _, c := range []struct {
		name   string
		checks []Check
		status string
		score  int
	}{
		{"nothing checked", nil, "unknown", 0},
		{"only skipped", []Check{skip, skip}, "unknown", 0},
		{"all fine", []Check{ok, skip, ok}, "healthy", 100},
		{"mostly skipped", []Check{ok, skip, skip}, "unknown", 0},
		{"the check that matters skipped", []Check{ok, ok, {State: Skip, Fatal: true}}, "unknown", 0},
		{"a problem counts even if the rest is skipped", []Check{warn, skip, skip}, "warning", 85},
		{"one warning", []Check{ok, warn}, "warning", 85},
		{"critical outranks warning", []Check{crit, warn}, "critical", 45},
		{"warning after critical", []Check{warn, crit, ok}, "critical", 45},
		{"unusable", []Check{warn, fatal, ok}, "critical", 0},
		{"never zero unless unusable", []Check{crit, crit, crit, crit}, "critical", 5},
	} {
		if status, score := Score(c.checks); status != c.status || score != c.score {
			t.Errorf("%s: got %s %d, want %s %d", c.name, status, score, c.status, c.score)
		}
	}
}

func TestRedact(t *testing.T) {
	for in, gone := range map[string]string{
		"dial amqp://user:p4ss@host:5672/":          "p4ss",
		"token url https://id:s3cr3t@auth/x failed": "s3cr3t",
		"config: password = 'hunter2', retry":       "hunter2",
		"sasl.password=abc123 rejected":             "abc123",
	} {
		if out := Redact(in); strings.Contains(out, gone) || !strings.Contains(out, "***") {
			t.Errorf("Redact(%q) = %q", in, out)
		}
	}
	if out := Redact("Code: 1. Bad thing. Stack trace (when copying this):\n\n0. DB::Exception"); out != "Code: 1. Bad thing." {
		t.Errorf("stack trace kept: %q", out)
	}
	if out := Redact("the host http://a.example:8123/ is down"); out != "the host http://a.example:8123/ is down" {
		t.Errorf("plain address changed: %q", out)
	}
}

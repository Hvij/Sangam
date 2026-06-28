package telemetry

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestReporterDisabledMakesNoHTTPCalls(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)

	reporter := NewReporter(ReporterConfig{
		Enabled:  false,
		Endpoint: srv.URL,
		Interval: time.Millisecond,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	reporter.Run(ctx)

	if got := calls.Load(); got != 0 {
		t.Fatalf("disabled reporter: want 0 HTTP calls, got %d", got)
	}
}

func TestReporterEnabledPayloadMatchesSchema(t *testing.T) {
	t.Parallel()

	fixedNow := time.Date(2026, 6, 28, 12, 0, 0, 0, time.UTC)
	reg := NewRegistry()
	reg.Inc("kafka_pipeline_created")
	reg.IncBy("kafka_pipeline_created", 2)
	reg.Inc("mv_backfill_started")

	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method: want POST, got %s", r.Method)
		}
		if ct := r.Header.Get("Content-Type"); ct != "application/json" {
			t.Errorf("content-type: want application/json, got %q", ct)
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		gotBody = body
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)

	reporter := NewReporter(ReporterConfig{
		Enabled:  true,
		Endpoint: srv.URL,
		Interval: time.Hour,
		Registry: reg,
		Client:   srv.Client(),
		Now:      func() time.Time { return fixedNow },
	})

	if err := reporter.ping(context.Background()); err != nil {
		t.Fatalf("ping: %v", err)
	}

	var payload Payload
	if err := json.Unmarshal(gotBody, &payload); err != nil {
		t.Fatalf("unmarshal payload: %v", err)
	}

	if payload.Version == "" {
		t.Error("version: want non-empty")
	}
	if payload.BuildSHA == "" {
		t.Error("build_sha: want non-empty")
	}
	if payload.SentAt != fixedNow.UTC().Format(time.RFC3339) {
		t.Errorf("sent_at: want %q, got %q", fixedNow.UTC().Format(time.RFC3339), payload.SentAt)
	}
	if payload.Features["kafka_pipeline_created"] != 3 {
		t.Errorf("features[kafka_pipeline_created]: want 3, got %d", payload.Features["kafka_pipeline_created"])
	}
	if payload.Features["mv_backfill_started"] != 1 {
		t.Errorf("features[mv_backfill_started]: want 1, got %d", payload.Features["mv_backfill_started"])
	}
}

func TestRegistrySnapshotIsCopy(t *testing.T) {
	t.Parallel()

	reg := NewRegistry()
	reg.Inc("feature_a")

	snap := reg.Snapshot()
	snap["feature_a"] = 99
	snap["feature_b"] = 1

	if reg.Snapshot()["feature_a"] != 1 {
		t.Fatalf("snapshot mutation affected registry")
	}
}

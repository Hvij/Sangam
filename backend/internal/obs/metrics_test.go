package obs

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

func TestMetricsHandler(t *testing.T) {
	t.Parallel()

	m := New(nil)
	m.RefreshUptime()

	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rec := httptest.NewRecorder()
	m.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status: got %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{
		"sangam_build_info",
		"sangam_uptime_seconds",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("body missing %q", want)
		}
	}
}

func TestHTTPMiddlewareRecordsMetrics(t *testing.T) {
	t.Parallel()

	m := New(nil)
	r := chi.NewRouter()
	r.Use(m.HTTPMiddleware)
	r.Get("/api/v1/clusters", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/clusters", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status: got %d, want 200", rec.Code)
	}

	scrape := httptest.NewRecorder()
	m.Handler().ServeHTTP(scrape, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	body := scrape.Body.String()
	if !strings.Contains(body, `sangam_http_requests_total`) {
		t.Fatalf("expected sangam_http_requests_total in metrics output")
	}
	if !strings.Contains(body, `/api/v1/clusters`) {
		t.Fatalf("expected route label in metrics output")
	}
}

func TestHTTPMiddlewareSkipsMetricsPath(t *testing.T) {
	t.Parallel()

	m := New(nil)
	hits := 0
	r := chi.NewRouter()
	r.Use(m.HTTPMiddleware)
	r.Get("/metrics", func(w http.ResponseWriter, _ *http.Request) {
		hits++
		_, _ = io.WriteString(w, "ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if hits != 1 {
		t.Fatalf("handler hits: got %d, want 1", hits)
	}

	scrape := httptest.NewRecorder()
	m.Handler().ServeHTTP(scrape, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if strings.Contains(scrape.Body.String(), `route="/metrics"`) {
		t.Fatal("did not expect self-scrape to record /metrics route")
	}
}

func TestStatusClass(t *testing.T) {
	t.Parallel()

	cases := map[int]string{
		200: "2xx",
		404: "4xx",
		503: "5xx",
	}
	for code, want := range cases {
		if got := statusClass(code); got != want {
			t.Errorf("statusClass(%d): got %q, want %q", code, got, want)
		}
	}
}

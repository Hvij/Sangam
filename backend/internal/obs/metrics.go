// Package obs exposes Sangam self-observability: Prometheus metrics and HTTP instrumentation.
package obs

import (
	"net/http"
	"runtime"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/sangam/sangam/backend/internal/version"
)

// Metrics holds the Prometheus registry and instrumented collectors for Sangam.
type Metrics struct {
	Registry *prometheus.Registry

	HTTPRequestDuration *prometheus.HistogramVec
	HTTPRequestsTotal   *prometheus.CounterVec
	UptimeSeconds       prometheus.Gauge

	startedAt time.Time
}

// New creates a dedicated Prometheus registry with baseline self-health metrics.
// When pool is non-nil, a River queue depth collector is registered.
func New(pool *pgxpool.Pool) *Metrics {
	reg := prometheus.NewRegistry()

	httpDuration := prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "sangam_http_request_seconds",
		Help:    "HTTP request duration in seconds.",
		Buckets: prometheus.DefBuckets,
	}, []string{"route", "method"})
	httpTotal := prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "sangam_http_requests_total",
		Help: "Total HTTP requests.",
	}, []string{"route", "method", "status"})
	uptime := prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "sangam_uptime_seconds",
		Help: "Process uptime in seconds.",
	})
	buildInfo := prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "sangam_build_info",
		Help: "Build information (value is always 1).",
	}, []string{"version", "build_sha", "go_version"})

	reg.MustRegister(httpDuration, httpTotal, uptime, buildInfo)

	info := version.Current()
	buildInfo.WithLabelValues(info.Version, info.BuildSHA, runtime.Version()).Set(1)

	m := &Metrics{
		Registry:            reg,
		HTTPRequestDuration: httpDuration,
		HTTPRequestsTotal:   httpTotal,
		UptimeSeconds:       uptime,
		startedAt:           time.Now().UTC(),
	}
	if pool != nil {
		reg.MustRegister(NewRiverQueueCollector(pool))
	}
	return m
}

// Handler serves Prometheus metrics from the dedicated registry.
func (m *Metrics) Handler() http.Handler {
	return promhttp.HandlerFor(m.Registry, promhttp.HandlerOpts{})
}

// RefreshUptime updates the uptime gauge. Call periodically or on each scrape via middleware.
func (m *Metrics) RefreshUptime() {
	m.UptimeSeconds.Set(time.Since(m.startedAt).Seconds())
}

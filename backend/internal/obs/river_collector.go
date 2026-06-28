package obs

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
)

// RiverQueueCollector reports sangam_river_queue_depth from the river_job table.
type RiverQueueCollector struct {
	pool *pgxpool.Pool
	desc *prometheus.Desc
}

// NewRiverQueueCollector builds a collector that queries Postgres on each scrape.
func NewRiverQueueCollector(pool *pgxpool.Pool) *RiverQueueCollector {
	return &RiverQueueCollector{
		pool: pool,
		desc: prometheus.NewDesc(
			"sangam_river_queue_depth",
			"River job queue depth by queue and state.",
			[]string{"queue", "state"},
			nil,
		),
	}
}

// Describe implements prometheus.Collector.
func (c *RiverQueueCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.desc
}

// Collect implements prometheus.Collector.
func (c *RiverQueueCollector) Collect(ch chan<- prometheus.Metric) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	rows, err := c.pool.Query(ctx, `
		SELECT queue, state::text, count(*)
		FROM river_job
		GROUP BY queue, state
	`)
	if err != nil {
		return
	}
	defer rows.Close()

	for rows.Next() {
		var queue, state string
		var count int64
		if err := rows.Scan(&queue, &state, &count); err != nil {
			return
		}
		ch <- prometheus.MustNewConstMetric(c.desc, prometheus.GaugeValue, float64(count), queue, state)
	}
}

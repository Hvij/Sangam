package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/sangam/sangam/backend/internal/ch"
)

// QueriesHandlers serves slow-queries + EXPLAIN endpoints.
type QueriesHandlers struct {
	CHManager *ch.Manager
}

// Slow reads system.query_log and returns the top-N slow queries grouped by normalized_query_hash.
func (h *QueriesHandlers) Slow(w http.ResponseWriter, r *http.Request) {
	client := h.CHManager.Client()
	if client == nil {
		WriteProblem(w, r, http.StatusServiceUnavailable, "clickhouse-unreachable", "ClickHouse unreachable", "")
		return
	}
	q := `
SELECT
  normalizeQuery(query) AS query_pattern,
  count() AS executions,
  avg(query_duration_ms) / 1000.0 AS avg_seconds,
  max(query_duration_ms) / 1000.0 AS max_seconds,
  sum(read_rows) AS read_rows,
  sum(read_bytes) AS read_bytes,
  any(user) AS user,
  max(event_time) AS last_seen
FROM system.query_log
WHERE event_time >= now() - INTERVAL 24 HOUR
  AND type = 'QueryFinish'
  AND query NOT LIKE '%system.%'
GROUP BY query_pattern
HAVING avg_seconds > 1
ORDER BY avg_seconds DESC
LIMIT 100`
	rows, err := client.PreviewSelect(r.Context(), q, 100)
	if err != nil {
		WriteProblem(w, r, http.StatusBadGateway, "clickhouse-error", "Failed to query system.query_log", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": rows})
}

type explainRequest struct {
	SQL  string `json:"sql"`
	Mode string `json:"mode"` // PLAN | PIPELINE | SYNTAX
}

// Explain wraps the provided SELECT in `EXPLAIN <mode>` and returns the plan as
// a list of strings. Refuses anything that isn't a SELECT.
func (h *QueriesHandlers) Explain(w http.ResponseWriter, r *http.Request) {
	client := h.CHManager.Client()
	if client == nil {
		WriteProblem(w, r, http.StatusServiceUnavailable, "clickhouse-unreachable", "ClickHouse unreachable", "")
		return
	}
	var req explainRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid body", err.Error())
		return
	}
	sql := strings.TrimSpace(req.SQL)
	upper := strings.ToUpper(sql)
	if !(strings.HasPrefix(upper, "SELECT") || strings.HasPrefix(upper, "WITH")) {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Only SELECT statements may be explained", "")
		return
	}
	mode := strings.ToUpper(strings.TrimSpace(req.Mode))
	if mode == "" {
		mode = "PLAN"
	}
	switch mode {
	case "PLAN", "PIPELINE", "SYNTAX", "ESTIMATE":
	default:
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid mode", "PLAN | PIPELINE | SYNTAX | ESTIMATE")
		return
	}
	rows, err := client.PreviewSelect(r.Context(), "EXPLAIN "+mode+" "+sql, 500)
	if err != nil {
		WriteProblem(w, r, http.StatusBadGateway, "clickhouse-error", "EXPLAIN failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"mode": mode, "rows": rows})
}

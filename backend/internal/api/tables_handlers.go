package api

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/sangam/sangam/backend/internal/ch"
)

// TablesHandlers serves table introspection endpoints.
type TablesHandlers struct {
	CHManager *ch.Manager
}

type tableListItem struct {
	Database     string    `json:"database"`
	Name         string    `json:"name"`
	Engine       string    `json:"engine"`
	Rows         uint64    `json:"rows"`
	Bytes        uint64    `json:"bytes"`
	LastModified time.Time `json:"last_modified"`
}

type tableListResponse struct {
	Items []tableListItem `json:"items"`
}

type tableDetailResponse struct {
	Database    string `json:"database"`
	Name        string `json:"name"`
	Engine      string `json:"engine"`
	Rows        uint64 `json:"rows"`
	Bytes       uint64 `json:"bytes"`
	OrderBy     string `json:"order_by,omitempty"`
	PartitionBy string `json:"partition_by,omitempty"`
	PrimaryKey  string `json:"primary_key,omitempty"`
	TTL         string `json:"ttl,omitempty"`
	CreateQuery string `json:"create_query,omitempty"`
}

type columnItem struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Default  string `json:"default,omitempty"`
	Comment  string `json:"comment,omitempty"`
	Nullable bool   `json:"nullable"`
}

type columnsResponse struct {
	Items []columnItem `json:"items"`
}

// ListTables returns ClickHouse tables.
func (h *TablesHandlers) ListTables(w http.ResponseWriter, r *http.Request) {
	client := h.CHManager.Client()
	if client == nil {
		WriteProblem(w, r, http.StatusServiceUnavailable, "clickhouse-not-configured",
			"ClickHouse not configured", "Save a cluster connection in Settings first")
		return
	}
	includeSystem := r.URL.Query().Get("include_system") == "true"
	rows, err := client.ListTables(r.Context(), includeSystem)
	if err != nil {
		WriteProblem(w, r, http.StatusServiceUnavailable, "clickhouse-error",
			"Failed to list tables", err.Error())
		return
	}
	items := make([]tableListItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, tableListItem{
			Database: row.Database, Name: row.Name, Engine: row.Engine,
			Rows: row.TotalRows, Bytes: row.TotalBytes, LastModified: row.MetadataMod,
		})
	}
	writeJSON(w, http.StatusOK, tableListResponse{Items: items})
}

// GetTable returns table metadata.
func (h *TablesHandlers) GetTable(w http.ResponseWriter, r *http.Request) {
	client := h.CHManager.Client()
	if client == nil {
		WriteProblem(w, r, http.StatusServiceUnavailable, "clickhouse-not-configured",
			"ClickHouse not configured", "Save a cluster connection in Settings first")
		return
	}
	db := chi.URLParam(r, "database")
	table := chi.URLParam(r, "table")
	d, err := client.GetTable(r.Context(), db, table)
	if err != nil {
		WriteProblem(w, r, http.StatusNotFound, "not-found", "Table not found", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, tableDetailResponse{
		Database: d.Database, Name: d.Name, Engine: d.Engine,
		Rows: d.TotalRows, Bytes: d.TotalBytes,
		OrderBy: d.OrderBy, PartitionBy: d.PartitionBy,
		PrimaryKey: d.PrimaryKey, TTL: d.TTL, CreateQuery: d.CreateQuery,
	})
}

// ListColumns returns columns for a table.
func (h *TablesHandlers) ListColumns(w http.ResponseWriter, r *http.Request) {
	client := h.CHManager.Client()
	if client == nil {
		WriteProblem(w, r, http.StatusServiceUnavailable, "clickhouse-not-configured",
			"ClickHouse not configured", "")
		return
	}
	db := chi.URLParam(r, "database")
	table := chi.URLParam(r, "table")
	cols, err := client.ListColumns(r.Context(), db, table)
	if err != nil {
		WriteProblem(w, r, http.StatusNotFound, "not-found", "Table not found", err.Error())
		return
	}
	items := make([]columnItem, 0, len(cols))
	for _, c := range cols {
		items = append(items, columnItem{
			Name: c.Name, Type: c.Type, Default: c.Default,
			Comment: c.Comment, Nullable: c.Nullable,
		})
	}
	writeJSON(w, http.StatusOK, columnsResponse{Items: items})
}

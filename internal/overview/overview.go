// Package overview answers "is everything all right?" for a whole workspace.
package overview

import (
	"context"
	"net/http"

	"github.com/Hvij/Sangam/internal/clusters"
	"github.com/Hvij/Sangam/internal/health"
	"github.com/Hvij/Sangam/internal/platform/httpx"
	"github.com/Hvij/Sangam/internal/platform/mcpx"
	"github.com/Hvij/Sangam/internal/sources"
)

// Service combines the other modules' lists with their health.
type Service struct {
	Clusters *clusters.Service
	Sources  *sources.Service
	Health   *health.Engine
}

// Item is a monitored thing. Status is "unknown" until its first check ends.
type Item struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Kind      string `json:"kind"` // clickhouse, a source kind, or a table engine
	Cluster   string `json:"cluster,omitempty"`
	ClusterID string `json:"cluster_id,omitempty"`
	Status    string `json:"status"`
	Score     int    `json:"score"`
	Checked   bool   `json:"checked"`
	Failing   int    `json:"failing_checks"`
}

// Overview is the state of a workspace.
type Overview struct {
	Clusters  []Item         `json:"clusters"`
	Sources   []Item         `json:"sources"`
	Pipelines []Item         `json:"pipelines"`
	Issues    []health.Issue `json:"open_issues"`
}

// Get builds the overview from the state database only, so it stays fast when a
// cluster is down.
func (s *Service) Get(ctx context.Context, workspaceID string) (*Overview, error) {
	latest, err := s.Health.All(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	item := func(i Item) Item {
		i.Status = "unknown"
		if h := latest[i.ID]; h != nil {
			i.Status, i.Score, i.Checked = h.Status, h.Score, true
			for _, c := range h.Checks {
				if c.State == health.Warn || c.State == health.Crit {
					i.Failing++
				}
			}
		}
		return i
	}
	out := &Overview{Clusters: []Item{}, Sources: []Item{}, Pipelines: []Item{}}
	cs, err := s.Clusters.List(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	for _, c := range cs {
		out.Clusters = append(out.Clusters, item(Item{ID: c.ID, Name: c.Name, Kind: "clickhouse"}))
	}
	ss, err := s.Sources.List(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	for _, c := range ss {
		out.Sources = append(out.Sources, item(Item{ID: c.ID, Name: c.Name, Kind: c.Kind}))
	}
	ps, err := s.Sources.Pipelines(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	for _, p := range ps {
		out.Pipelines = append(out.Pipelines, item(Item{ID: p.ID, Name: p.Database + "." + p.Name, Kind: p.Engine, Cluster: p.Cluster, ClusterID: p.ClusterID}))
	}
	out.Issues, err = s.Health.Issues(ctx, workspaceID, "", false)
	return out, err
}

// Routes registers the module's endpoints.
func (s *Service) Routes(r *httpx.Router) {
	r.Workspace("GET /overview", httpx.Viewer, "", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		return s.Get(r.Context(), httpx.Caller(r.Context()).WorkspaceID)
	})
}

// Tools registers the module's MCP tools.
func (s *Service) Tools(t *mcpx.Registry) {
	mcpx.Add(t, mcpx.Tool{Name: "get_overview",
		Description: "Start here. Returns every ClickHouse cluster, data source (Kafka, S3, Postgres) and ingestion pipeline with its id, status and health score from 0 to 100, plus all open issues, worst first."},
		func(ctx context.Context, p httpx.Principal, _ struct{}) (*Overview, error) {
			return s.Get(ctx, p.WorkspaceID)
		})
}

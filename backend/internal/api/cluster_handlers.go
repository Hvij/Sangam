package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/sangam/sangam/backend/internal/ch"
	"github.com/sangam/sangam/backend/internal/store"
	"github.com/sangam/sangam/backend/internal/ulid"
)

var clusterNameRe = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,62}$`)

// ClusterHandlers handles ClickHouse cluster endpoints.
type ClusterHandlers struct {
	DB        *store.DB
	CHManager *ch.Manager
}

type clusterResponse struct {
	ID                 string          `json:"id"`
	Name               string          `json:"name"`
	Configured         bool            `json:"configured"`
	IsDefault          bool            `json:"is_default"`
	Host               string          `json:"host"`
	Port               int             `json:"port"`
	Database           string          `json:"database"`
	Username           string          `json:"username"`
	HasPassword        bool            `json:"has_password"`
	Secure             bool            `json:"secure"`
	ConnectionSettings json.RawMessage `json:"connection_settings,omitempty"`
	Version            string          `json:"version,omitempty"`
	Connected          bool            `json:"connected"`
}

type clusterCreateRequest struct {
	Name     string `json:"name"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Database string `json:"database"`
	Username string `json:"username"`
	Password string `json:"password,omitempty"`
	Secure   bool   `json:"secure"`
}

type clusterPatchRequest struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Database string `json:"database"`
	Username string `json:"username"`
	Password string `json:"password,omitempty"`
	Secure   bool   `json:"secure"`
}

type clusterTestResponse struct {
	Connected bool   `json:"connected"`
	Version   string `json:"version,omitempty"`
	Message   string `json:"message,omitempty"`
}

// List returns all ClickHouse clusters (redacted passwords).
func (h *ClusterHandlers) List(w http.ResponseWriter, r *http.Request) {
	clusters, err := h.DB.ListClusters(r.Context())
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
		return
	}
	active := h.CHManager.Client()
	items := make([]clusterResponse, 0, len(clusters))
	for _, c := range clusters {
		resp := clusterFromStore(c)
		if active != nil && c.IsDefault {
			if v, err := active.Ping(r.Context()); err == nil {
				resp.Connected = true
				resp.Version = v
			}
		}
		items = append(items, resp)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// GetDefault returns the active default cluster (alias: /clusters/default).
func (h *ClusterHandlers) GetDefault(w http.ResponseWriter, r *http.Request) {
	h.getByName(w, r, h.resolveDefaultName(r.Context()))
}

// Get returns one cluster by name.
func (h *ClusterHandlers) Get(w http.ResponseWriter, r *http.Request) {
	h.getByName(w, r, chi.URLParam(r, "name"))
}

func (h *ClusterHandlers) getByName(w http.ResponseWriter, r *http.Request, name string) {
	c, err := h.DB.GetClusterByName(r.Context(), name)
	if store.IsNotFound(err) {
		writeJSON(w, http.StatusOK, clusterResponse{Name: name, Configured: false, Connected: false})
		return
	}
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
		return
	}
	resp := clusterFromStore(c)
	if c.IsDefault {
		if client := h.CHManager.Client(); client != nil {
			if v, err := client.Ping(r.Context()); err == nil {
				resp.Connected = true
				resp.Version = v
			}
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

// Create registers a new ClickHouse cluster after a successful connection test.
func (h *ClusterHandlers) Create(w http.ResponseWriter, r *http.Request) {
	var req clusterCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid request body", err.Error())
		return
	}
	name := strings.TrimSpace(strings.ToLower(req.Name))
	if !clusterNameRe.MatchString(name) {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid cluster name",
			"Use lowercase letters, digits, hyphens; must start with a letter (max 63 chars)")
		return
	}
	if _, err := h.DB.GetClusterByName(r.Context(), name); err == nil {
		WriteProblem(w, r, http.StatusConflict, "already-exists", "Cluster already exists", name)
		return
	} else if !store.IsNotFound(err) {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
		return
	}
	saved, err := h.saveCluster(r.Context(), name, req.Host, req.Port, req.Database, req.Username, req.Password, req.Secure, false)
	if err != nil {
		writeClusterSaveError(w, r, err)
		return
	}
	count, _ := h.DB.CountClusters(r.Context())
	if count <= 1 {
		saved, _ = h.DB.SetDefaultCluster(r.Context(), saved.Name)
	} else if req.Name == "default" {
		saved, _ = h.DB.SetDefaultCluster(r.Context(), saved.Name)
	}
	if saved.IsDefault {
		if err := h.connectManager(r.Context(), saved); err != nil {
			WriteProblem(w, r, http.StatusInternalServerError, "internal", "Saved but failed to connect", err.Error())
			return
		}
	}
	resp := clusterFromStore(saved)
	if saved.IsDefault {
		resp.Connected = true
	}
	writeJSON(w, http.StatusCreated, resp)
}

// PatchDefault updates the default cluster (legacy route).
func (h *ClusterHandlers) PatchDefault(w http.ResponseWriter, r *http.Request) {
	name := h.resolveDefaultName(r.Context())
	if name == "" {
		name = "default"
	}
	h.patchByName(w, r, name)
}

// Patch updates cluster credentials after testing.
func (h *ClusterHandlers) Patch(w http.ResponseWriter, r *http.Request) {
	h.patchByName(w, r, chi.URLParam(r, "name"))
}

func (h *ClusterHandlers) patchByName(w http.ResponseWriter, r *http.Request, name string) {
	var req clusterPatchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid request body", err.Error())
		return
	}
	existing, err := h.DB.GetClusterByName(r.Context(), name)
	if store.IsNotFound(err) {
		// Legacy: allow PATCH /default to create the first cluster named default.
		if name == "default" {
			saved, saveErr := h.saveCluster(r.Context(), name, req.Host, req.Port, req.Database, req.Username, req.Password, req.Secure, true)
			if saveErr != nil {
				writeClusterSaveError(w, r, saveErr)
				return
			}
			saved, _ = h.DB.SetDefaultCluster(r.Context(), saved.Name)
			_ = h.connectManager(r.Context(), saved)
			resp := clusterFromStore(saved)
			resp.Connected = true
			writeJSON(w, http.StatusOK, resp)
			return
		}
		WriteProblem(w, r, http.StatusNotFound, "not-found", "Cluster not found", name)
		return
	}
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
		return
	}
	password := req.Password
	if password == "" {
		pw, decErr := h.CHManager.DecryptPassword(existing.PasswordEncrypted)
		if decErr != nil {
			WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Password required", "Provide password for new connection")
			return
		}
		password = pw
	}
	saved, err := h.saveCluster(r.Context(), name, req.Host, req.Port, req.Database, req.Username, password, req.Secure, existing.IsDefault)
	if err != nil {
		writeClusterSaveError(w, r, err)
		return
	}
	if saved.IsDefault {
		if err := h.connectManager(r.Context(), saved); err != nil {
			WriteProblem(w, r, http.StatusInternalServerError, "internal", "Saved but failed to connect", err.Error())
			return
		}
	}
	resp := clusterFromStore(saved)
	if saved.IsDefault {
		if v, err := h.CHManager.Client().Ping(r.Context()); err == nil {
			resp.Connected = true
			resp.Version = v
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

// Delete removes a cluster. Cannot delete the only remaining cluster if it is default.
func (h *ClusterHandlers) Delete(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "name")
	c, err := h.DB.GetClusterByName(r.Context(), name)
	if store.IsNotFound(err) {
		WriteProblem(w, r, http.StatusNotFound, "not-found", "Cluster not found", name)
		return
	}
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
		return
	}
	count, err := h.DB.CountClusters(r.Context())
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
		return
	}
	if count == 1 {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Cannot delete last cluster",
			"Add another cluster and activate it before deleting this one")
		return
	}
	if c.IsDefault {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Cannot delete active cluster",
			"Activate another cluster first")
		return
	}
	if err := h.DB.DeleteClusterByName(r.Context(), name); err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Activate sets the cluster as default and reconnects the manager.
func (h *ClusterHandlers) Activate(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "name")
	if _, err := h.DB.GetClusterByName(r.Context(), name); store.IsNotFound(err) {
		WriteProblem(w, r, http.StatusNotFound, "not-found", "Cluster not found", name)
		return
	} else if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
		return
	}
	saved, err := h.DB.SetDefaultCluster(r.Context(), name)
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
		return
	}
	if err := h.connectManager(r.Context(), saved); err != nil {
		WriteProblem(w, r, http.StatusBadGateway, "clickhouse-unreachable", "ClickHouse cluster unreachable", err.Error())
		return
	}
	resp := clusterFromStore(saved)
	if v, err := h.CHManager.Client().Ping(r.Context()); err == nil {
		resp.Connected = true
		resp.Version = v
	}
	writeJSON(w, http.StatusOK, resp)
}

// TestDefault tests the default cluster (legacy).
func (h *ClusterHandlers) TestDefault(w http.ResponseWriter, r *http.Request) {
	name := h.resolveDefaultName(r.Context())
	if name == "" {
		h.testWithoutCluster(w, r)
		return
	}
	h.testByName(w, r, name)
}

// Test tests connectivity for a named cluster without saving.
func (h *ClusterHandlers) Test(w http.ResponseWriter, r *http.Request) {
	h.testByName(w, r, chi.URLParam(r, "name"))
}

func (h *ClusterHandlers) testByName(w http.ResponseWriter, r *http.Request, name string) {
	cfg, err := h.resolveTestConfig(r.Context(), r, name)
	if err != nil {
		var valErr validationError
		if errors.As(err, &valErr) {
			WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid request", valErr.Error())
			return
		}
		if store.IsNotFound(err) {
			h.testWithoutCluster(w, r)
			return
		}
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid request", err.Error())
		return
	}
	version, err := ch.TestConnection(r.Context(), cfg)
	if err != nil {
		writeJSON(w, http.StatusOK, clusterTestResponse{Connected: false, Message: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, clusterTestResponse{Connected: true, Version: version})
}

func (h *ClusterHandlers) testWithoutCluster(w http.ResponseWriter, r *http.Request) {
	cfg, err := h.resolveTestConfig(r.Context(), r, "")
	if err != nil {
		var valErr validationError
		if errors.As(err, &valErr) {
			WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid request", valErr.Error())
			return
		}
		WriteProblem(w, r, http.StatusBadRequest, "not-configured", "Cluster not configured",
			"Enter host, port, and username to test a new connection")
		return
	}
	version, err := ch.TestConnection(r.Context(), cfg)
	if err != nil {
		writeJSON(w, http.StatusOK, clusterTestResponse{Connected: false, Message: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, clusterTestResponse{Connected: true, Version: version})
}

func (h *ClusterHandlers) saveCluster(ctx context.Context, name, host string, port int, database, username, password string, secure, isDefault bool) (store.Cluster, error) {
	host = strings.TrimSpace(host)
	username = strings.TrimSpace(username)
	database = strings.TrimSpace(database)
	if host == "" || username == "" {
		return store.Cluster{}, validationError{msg: "host and username are required"}
	}
	if port == 0 {
		port = 9000
	}
	if database == "" {
		database = "default"
	}
	if err := validateClickHousePort(port); err != nil {
		return store.Cluster{}, validationError{msg: err.Error()}
	}
	host = ch.NormalizeHost(host)
	cfg := ch.ClusterConfig{
		Host: host, Port: port, Database: database,
		Username: username, Password: password, Secure: secure,
	}
	if _, err := ch.TestConnection(ctx, cfg); err != nil {
		return store.Cluster{}, fmt.Errorf("clickhouse: %w", err)
	}
	enc, err := h.CHManager.EncryptPassword(password)
	if err != nil {
		return store.Cluster{}, err
	}
	id := ulid.New()
	if existing, err := h.DB.GetClusterByName(ctx, name); err == nil {
		id = existing.ID
		isDefault = existing.IsDefault || isDefault
	}
	return h.DB.UpsertCluster(ctx, store.Cluster{
		ID: id, Name: name, Host: host, Port: port, Database: database,
		Username: username, PasswordEncrypted: enc, Secure: secure, IsDefault: isDefault,
		ConnectionSettings: json.RawMessage(`{}`),
	})
}

func (h *ClusterHandlers) connectManager(ctx context.Context, c store.Cluster) error {
	pw, err := h.CHManager.DecryptPassword(c.PasswordEncrypted)
	if err != nil {
		return err
	}
	client, err := ch.NewClient(ctx, ch.ClusterConfig{
		Host: c.Host, Port: c.Port, Database: c.Database,
		Username: c.Username, Password: pw, Secure: c.Secure,
	})
	if err != nil {
		return err
	}
	h.CHManager.SetClient(client)
	return nil
}

func (h *ClusterHandlers) resolveDefaultName(ctx context.Context) string {
	if c, err := h.DB.GetDefaultCluster(ctx); err == nil {
		return c.Name
	}
	if _, err := h.DB.GetClusterByName(ctx, "default"); err == nil {
		return "default"
	}
	return ""
}

func writeClusterSaveError(w http.ResponseWriter, r *http.Request, err error) {
	var valErr validationError
	if errors.As(err, &valErr) {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid request", valErr.Error())
		return
	}
	if strings.HasPrefix(err.Error(), "clickhouse:") {
		WriteProblem(w, r, http.StatusBadRequest, "clickhouse-unreachable",
			"ClickHouse cluster unreachable", strings.TrimPrefix(err.Error(), "clickhouse: "))
		return
	}
	WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", err.Error())
}

type validationError struct{ msg string }

func (e validationError) Error() string { return e.msg }

func (h *ClusterHandlers) resolveTestConfig(ctx context.Context, r *http.Request, name string) (ch.ClusterConfig, error) {
	req, hasBody, err := decodeClusterPatchRequest(r)
	if err != nil {
		return ch.ClusterConfig{}, err
	}
	if hasBody && req.Host != "" {
		pw := req.Password
		if pw == "" && name != "" {
			if existing, err := h.DB.GetClusterByName(ctx, name); err == nil {
				pw, _ = h.CHManager.DecryptPassword(existing.PasswordEncrypted)
			}
		}
		req.Password = pw
		return h.clusterConfigFromRequest(req)
	}
	if name != "" {
		existing, err := h.DB.GetClusterByName(ctx, name)
		if err != nil {
			return ch.ClusterConfig{}, err
		}
		pw, err := h.CHManager.DecryptPassword(existing.PasswordEncrypted)
		if err != nil {
			return ch.ClusterConfig{}, err
		}
		return ch.ClusterConfig{
			Host: existing.Host, Port: existing.Port, Database: existing.Database,
			Username: existing.Username, Password: pw, Secure: existing.Secure,
		}, nil
	}
	return ch.ClusterConfig{}, pgxNoCluster
}

var pgxNoCluster = validationError{msg: "cluster not configured"}

func decodeClusterPatchRequest(r *http.Request) (clusterPatchRequest, bool, error) {
	if r.Body == nil || r.Body == http.NoBody {
		return clusterPatchRequest{}, false, nil
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return clusterPatchRequest{}, false, err
	}
	if len(body) == 0 {
		return clusterPatchRequest{}, false, nil
	}
	var req clusterPatchRequest
	if err := json.Unmarshal(body, &req); err != nil {
		return clusterPatchRequest{}, false, err
	}
	return req, true, nil
}

func (h *ClusterHandlers) clusterConfigFromRequest(req clusterPatchRequest) (ch.ClusterConfig, error) {
	req.Host = strings.TrimSpace(req.Host)
	req.Username = strings.TrimSpace(req.Username)
	req.Database = strings.TrimSpace(req.Database)
	if req.Host == "" {
		return ch.ClusterConfig{}, validationError{msg: "host is required"}
	}
	if req.Username == "" {
		return ch.ClusterConfig{}, validationError{msg: "username is required"}
	}
	if req.Port == 0 {
		req.Port = 9000
	}
	if req.Database == "" {
		req.Database = "default"
	}
	if err := validateClickHousePort(req.Port); err != nil {
		return ch.ClusterConfig{}, validationError{msg: err.Error()}
	}
	return ch.ClusterConfig{
		Host: ch.NormalizeHost(req.Host), Port: req.Port, Database: req.Database,
		Username: req.Username, Password: req.Password, Secure: req.Secure,
	}, nil
}

func validateClickHousePort(port int) error {
	switch port {
	case 8123, 8443, 7183:
		return fmt.Errorf("port %d is the HTTP interface; Sangam uses the native protocol on port 9000 (or 9440 with TLS)", port)
	default:
		return nil
	}
}

func clusterFromStore(c store.Cluster) clusterResponse {
	return clusterResponse{
		ID: c.ID.String(), Name: c.Name, Configured: true, IsDefault: c.IsDefault,
		Host: c.Host, Port: c.Port, Database: c.Database,
		Username: c.Username, HasPassword: len(c.PasswordEncrypted) > 0,
		Secure: c.Secure, ConnectionSettings: c.ConnectionSettings,
	}
}

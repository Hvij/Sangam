package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/sangam/sangam/backend/internal/ch"
	"github.com/sangam/sangam/backend/internal/store"
	"github.com/sangam/sangam/backend/internal/ulid"
)

// ClusterHandlers handles ClickHouse cluster endpoints.
type ClusterHandlers struct {
	DB        *store.DB
	CHManager *ch.Manager
}

type clusterResponse struct {
	Name              string          `json:"name"`
	Configured        bool            `json:"configured"`
	Host              string          `json:"host"`
	Port              int             `json:"port"`
	Database          string          `json:"database"`
	Username          string          `json:"username"`
	HasPassword       bool            `json:"has_password"`
	Secure            bool            `json:"secure"`
	ConnectionSettings json.RawMessage `json:"connection_settings,omitempty"`
	Version           string          `json:"version,omitempty"`
	Connected         bool            `json:"connected"`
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

// GetDefault returns the default cluster config (redacted password).
func (h *ClusterHandlers) GetDefault(w http.ResponseWriter, r *http.Request) {
	c, err := h.DB.GetClusterByName(r.Context(), "default")
	if store.IsNotFound(err) {
		writeJSON(w, http.StatusOK, clusterResponse{Name: "default", Configured: false, Connected: false})
		return
	}
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
		return
	}
	resp := clusterFromStore(c)
	if client := h.CHManager.Client(); client != nil {
		if v, err := client.Ping(r.Context()); err == nil {
			resp.Connected = true
			resp.Version = v
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

// PatchDefault updates cluster after testing connection.
func (h *ClusterHandlers) PatchDefault(w http.ResponseWriter, r *http.Request) {
	var req clusterPatchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid request body", err.Error())
		return
	}
	if req.Host == "" || req.Username == "" {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Missing required fields", "host and username are required")
		return
	}
	if req.Port == 0 {
		req.Port = 9000
	}
	if req.Database == "" {
		req.Database = "default"
	}
	if err := validateClickHousePort(req.Port); err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid port", err.Error())
		return
	}
	password := req.Password
	if password == "" {
		existing, err := h.DB.GetClusterByName(r.Context(), "default")
		if err == nil {
			pw, err := h.CHManager.DecryptPassword(existing.PasswordEncrypted)
			if err != nil {
				WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Password required", "Provide password for new connection")
				return
			}
			password = pw
		} else if !store.IsNotFound(err) {
			WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
			return
		}
		// First-time save: empty password is valid (e.g. local ClickHouse default user).
	}
	cfg := ch.ClusterConfig{
		Host: req.Host, Port: req.Port, Database: req.Database,
		Username: req.Username, Password: password, Secure: req.Secure,
	}
	version, err := ch.TestConnection(r.Context(), cfg)
	if err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "clickhouse-unreachable",
			"ClickHouse cluster unreachable", err.Error())
		return
	}
	enc, err := h.CHManager.EncryptPassword(password)
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
		return
	}
	id := ulid.New()
	existing, err := h.DB.GetClusterByName(r.Context(), "default")
	if err == nil {
		id = existing.ID
	}
	saved, err := h.DB.UpsertCluster(r.Context(), store.Cluster{
		ID: id, Name: "default", Host: req.Host, Port: req.Port,
		Database: req.Database, Username: req.Username,
		PasswordEncrypted: enc, Secure: req.Secure,
		ConnectionSettings: json.RawMessage(`{}`),
	})
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
		return
	}
	client, err := ch.NewClient(r.Context(), cfg)
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", err.Error())
		return
	}
	h.CHManager.SetClient(client)
	resp := clusterFromStore(saved)
	resp.Connected = true
	resp.Version = version
	writeJSON(w, http.StatusOK, resp)
}

// TestDefault tests connectivity without saving.
func (h *ClusterHandlers) TestDefault(w http.ResponseWriter, r *http.Request) {
	cfg, err := h.resolveTestConfig(r.Context(), r)
	if err != nil {
		var valErr validationError
		if errors.As(err, &valErr) {
			WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid request", valErr.Error())
			return
		}
		if store.IsNotFound(err) {
			WriteProblem(w, r, http.StatusBadRequest, "not-configured", "Cluster not configured", "Enter host, port, and username to test a new connection")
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

type validationError struct{ msg string }

func (e validationError) Error() string { return e.msg }

func (h *ClusterHandlers) resolveTestConfig(ctx context.Context, r *http.Request) (ch.ClusterConfig, error) {
	req, hasBody, err := decodeClusterPatchRequest(r)
	if err != nil {
		return ch.ClusterConfig{}, err
	}
	if hasBody && req.Host != "" {
		return h.clusterConfigFromRequest(ctx, req)
	}
	existing, err := h.DB.GetClusterByName(ctx, "default")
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

func (h *ClusterHandlers) clusterConfigFromRequest(ctx context.Context, req clusterPatchRequest) (ch.ClusterConfig, error) {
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

	pw := req.Password
	if pw == "" {
		existing, err := h.DB.GetClusterByName(ctx, "default")
		if err == nil {
			pw, _ = h.CHManager.DecryptPassword(existing.PasswordEncrypted)
		}
	}
	return ch.ClusterConfig{
		Host: req.Host, Port: req.Port, Database: req.Database,
		Username: req.Username, Password: pw, Secure: req.Secure,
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
		Name: c.Name, Configured: true, Host: c.Host, Port: c.Port, Database: c.Database,
		Username: c.Username, HasPassword: len(c.PasswordEncrypted) > 0,
		Secure: c.Secure, ConnectionSettings: c.ConnectionSettings,
	}
}

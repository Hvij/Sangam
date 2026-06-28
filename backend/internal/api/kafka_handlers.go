package api

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/sangam/sangam/backend/internal/ch"
	"github.com/sangam/sangam/backend/internal/kafka"
	"github.com/sangam/sangam/backend/internal/store"
	"github.com/sangam/sangam/backend/internal/ulid"
)

// KafkaBrokersHandlers serves the broker CRUD + topic-sampling endpoints.
//
// Per the project plan, brokers are treated as open (no SASL/TLS) for Phase 1.
// The columns for SASL/TLS exist in the schema but are not surfaced in the API yet.
type KafkaBrokersHandlers struct {
	DB        *store.DB
	CHManager *ch.Manager
}

type brokerResponse struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	BootstrapServers string `json:"bootstrap_servers"`
	TLSEnabled       bool   `json:"tls_enabled"`
}

type createBrokerRequest struct {
	Name             string `json:"name"`
	BootstrapServers string `json:"bootstrap_servers"`
}

// List returns registered brokers.
func (h *KafkaBrokersHandlers) List(w http.ResponseWriter, r *http.Request) {
	items, err := h.DB.ListKafkaBrokers(r.Context())
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", err.Error())
		return
	}
	out := make([]brokerResponse, 0, len(items))
	for _, b := range items {
		out = append(out, brokerResponse{
			ID: b.ID.String(), Name: b.Name, BootstrapServers: b.BootstrapServers, TLSEnabled: b.TLSEnabled,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

// Create registers a broker.
func (h *KafkaBrokersHandlers) Create(w http.ResponseWriter, r *http.Request) {
	var req createBrokerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid body", err.Error())
		return
	}
	if req.Name == "" || req.BootstrapServers == "" {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "name and bootstrap_servers are required", "")
		return
	}
	b := store.KafkaBroker{
		ID: ulid.New(), Name: req.Name, BootstrapServers: req.BootstrapServers,
	}
	if err := h.DB.CreateKafkaBroker(r.Context(), b); err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "duplicate", "Broker name already in use", err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, brokerResponse{ID: b.ID.String(), Name: b.Name, BootstrapServers: b.BootstrapServers})
}

// Delete removes a broker.
func (h *KafkaBrokersHandlers) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := ulid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid id", err.Error())
		return
	}
	if err := h.DB.DeleteKafkaBroker(r.Context(), id); err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ListTopics queries the broker for its topic list.
func (h *KafkaBrokersHandlers) ListTopics(w http.ResponseWriter, r *http.Request) {
	id, err := ulid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid id", err.Error())
		return
	}
	b, err := h.DB.GetKafkaBroker(r.Context(), id)
	if err != nil {
		WriteProblem(w, r, http.StatusNotFound, "not-found", "Broker not found", "")
		return
	}
	topics, err := kafka.ListTopics(r.Context(), b.BootstrapServers)
	if err != nil {
		WriteProblem(w, r, http.StatusBadGateway, "kafka-unreachable", "Failed to list topics", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": topics})
}

type sampleRequest struct {
	Topic       string `json:"topic"`
	MaxMessages int    `json:"max_messages"`
}

// SampleTopic samples the latest N messages from a topic and returns inferred schema.
func (h *KafkaBrokersHandlers) SampleTopic(w http.ResponseWriter, r *http.Request) {
	id, err := ulid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid id", err.Error())
		return
	}
	var req sampleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid body", err.Error())
		return
	}
	if req.Topic == "" {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "topic is required", "")
		return
	}
	b, err := h.DB.GetKafkaBroker(r.Context(), id)
	if err != nil {
		WriteProblem(w, r, http.StatusNotFound, "not-found", "Broker not found", "")
		return
	}
	result, err := kafka.SampleTopic(r.Context(), b.BootstrapServers, req.Topic, req.MaxMessages)
	if err != nil {
		WriteProblem(w, r, http.StatusBadGateway, "kafka-error", "Failed to sample topic", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

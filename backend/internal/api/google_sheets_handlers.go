package api

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/sangam/sangam/backend/internal/ch"
	gsheetpkg "github.com/sangam/sangam/backend/internal/gsheet"
	"github.com/sangam/sangam/backend/internal/store"
	"github.com/sangam/sangam/backend/internal/ulid"
)

// GoogleSheetsHandlers serves Google Sheets connection CRUD + preview.
type GoogleSheetsHandlers struct {
	DB        *store.DB
	CHManager *ch.Manager
}

type gsheetConnectionResponse struct {
	ID                  string `json:"id"`
	Name                string `json:"name"`
	ServiceAccountEmail string `json:"service_account_email"`
	HasCredentials      bool   `json:"has_credentials"`
}

type createGSheetConnectionRequest struct {
	Name                string `json:"name"`
	ServiceAccountJSON  string `json:"service_account_json"`
}

type gsheetPreviewRequest struct {
	SpreadsheetID string `json:"spreadsheet_id"`
	SheetName     string `json:"sheet_name"`
	Range         string `json:"range"`
}

type gsheetSheetsRequest struct {
	SpreadsheetID string `json:"spreadsheet_id"`
}

// List returns registered Google Sheets connections.
func (h *GoogleSheetsHandlers) List(w http.ResponseWriter, r *http.Request) {
	items, err := h.DB.ListGoogleSheetsConnections(r.Context())
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", err.Error())
		return
	}
	out := make([]gsheetConnectionResponse, 0, len(items))
	for _, c := range items {
		out = append(out, gsheetConnectionResponse{
			ID: c.ID.String(), Name: c.Name, ServiceAccountEmail: c.ServiceAccountEmail,
			HasCredentials: len(c.CredentialsEnc) > 0,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

// Create stores an encrypted service-account JSON profile.
func (h *GoogleSheetsHandlers) Create(w http.ResponseWriter, r *http.Request) {
	var req createGSheetConnectionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid body", err.Error())
		return
	}
	if req.Name == "" || req.ServiceAccountJSON == "" {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "name and service_account_json are required", "")
		return
	}
	if !json.Valid([]byte(req.ServiceAccountJSON)) {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "service_account_json must be valid JSON", "")
		return
	}
	_, email, err := gsheetpkg.NewSheetsService(r.Context(), []byte(req.ServiceAccountJSON))
	if err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-credentials", "Invalid service account JSON", err.Error())
		return
	}
	enc, err := h.CHManager.EncryptPassword(req.ServiceAccountJSON)
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
		return
	}
	c := store.GoogleSheetsConnection{
		ID: ulid.New(), Name: req.Name, ServiceAccountEmail: email, CredentialsEnc: enc,
	}
	if err := h.DB.CreateGoogleSheetsConnection(r.Context(), c); err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "duplicate", "Connection name already in use", err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, gsheetConnectionResponse{
		ID: c.ID.String(), Name: c.Name, ServiceAccountEmail: c.ServiceAccountEmail, HasCredentials: true,
	})
}

// Delete removes a connection.
func (h *GoogleSheetsHandlers) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := ulid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid id", err.Error())
		return
	}
	if err := h.DB.DeleteGoogleSheetsConnection(r.Context(), id); err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// PreviewSheet infers schema from a spreadsheet tab.
func (h *GoogleSheetsHandlers) PreviewSheet(w http.ResponseWriter, r *http.Request) {
	id, err := ulid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid id", err.Error())
		return
	}
	conn, err := h.DB.GetGoogleSheetsConnection(r.Context(), id)
	if err != nil {
		WriteProblem(w, r, http.StatusNotFound, "not-found", "Connection not found", "")
		return
	}
	var req gsheetPreviewRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid body", err.Error())
		return
	}
	if req.SpreadsheetID == "" {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "spreadsheet_id is required", "")
		return
	}
	plain, err := h.CHManager.DecryptPassword(conn.CredentialsEnc)
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
		return
	}
	result, err := gsheetpkg.Describe(r.Context(), []byte(plain), gsheetpkg.DescribeInput{
		SpreadsheetID: req.SpreadsheetID, SheetName: req.SheetName, Range: req.Range,
	})
	if err != nil {
		WriteProblem(w, r, http.StatusBadGateway, "gsheet-error", "Failed to read spreadsheet", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// ListSheets returns tab names for a spreadsheet.
func (h *GoogleSheetsHandlers) ListSheets(w http.ResponseWriter, r *http.Request) {
	id, err := ulid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid id", err.Error())
		return
	}
	conn, err := h.DB.GetGoogleSheetsConnection(r.Context(), id)
	if err != nil {
		WriteProblem(w, r, http.StatusNotFound, "not-found", "Connection not found", "")
		return
	}
	var req gsheetSheetsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid body", err.Error())
		return
	}
	spreadsheetID := gsheetpkg.ParseSpreadsheetID(req.SpreadsheetID)
	if spreadsheetID == "" {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "spreadsheet_id is required", "")
		return
	}
	plain, err := h.CHManager.DecryptPassword(conn.CredentialsEnc)
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
		return
	}
	svc, _, err := gsheetpkg.NewSheetsService(r.Context(), []byte(plain))
	if err != nil {
		WriteProblem(w, r, http.StatusBadGateway, "gsheet-error", "Failed to connect", err.Error())
		return
	}
	meta, err := svc.Spreadsheets.Get(spreadsheetID).Fields("sheets.properties.title").Context(r.Context()).Do()
	if err != nil {
		WriteProblem(w, r, http.StatusBadGateway, "gsheet-error", "Failed to list sheets", err.Error())
		return
	}
	titles := make([]string, 0)
	for _, sh := range meta.Sheets {
		if sh.Properties != nil && sh.Properties.Title != "" {
			titles = append(titles, sh.Properties.Title)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": titles, "spreadsheet_id": spreadsheetID})
}

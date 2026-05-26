package api

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/sangam/sangam/backend/internal/ch"
	s3pkg "github.com/sangam/sangam/backend/internal/s3"
	"github.com/sangam/sangam/backend/internal/store"
	"github.com/sangam/sangam/backend/internal/ulid"
)

// S3BucketsHandlers serves bucket CRUD + path preview.
//
// Path is mandatory. Access key / secret key are optional — ClickHouse may already
// have read access via IAM role or instance profile.
type S3BucketsHandlers struct {
	DB        *store.DB
	CHManager *ch.Manager
}

type bucketResponse struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Endpoint string `json:"endpoint"`
	Region   string `json:"region"`
	Bucket   string `json:"bucket"`
	HasKey   bool   `json:"has_key"`
}

type createBucketRequest struct {
	Name            string `json:"name"`
	Endpoint        string `json:"endpoint"`
	Region          string `json:"region"`
	Bucket          string `json:"bucket"`
	AccessKeyID     string `json:"access_key_id"`     // optional
	SecretAccessKey string `json:"secret_access_key"` // optional
}

// List returns registered buckets.
func (h *S3BucketsHandlers) List(w http.ResponseWriter, r *http.Request) {
	items, err := h.DB.ListS3Buckets(r.Context())
	if err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", err.Error())
		return
	}
	out := make([]bucketResponse, 0, len(items))
	for _, b := range items {
		out = append(out, bucketResponse{
			ID: b.ID.String(), Name: b.Name, Endpoint: b.Endpoint, Region: b.Region,
			Bucket: b.Bucket, HasKey: len(b.SecretAccessKeyEnc) > 0,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

// Create registers a bucket.
func (h *S3BucketsHandlers) Create(w http.ResponseWriter, r *http.Request) {
	var req createBucketRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid body", err.Error())
		return
	}
	if req.Name == "" {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "name is required", "")
		return
	}
	if req.Bucket == "" {
		req.Bucket = s3pkg.CredentialProfileBucket
	}
	b := store.S3Bucket{
		ID: ulid.New(), Name: req.Name, Endpoint: req.Endpoint, Region: req.Region,
		Bucket: req.Bucket, AccessKeyID: req.AccessKeyID,
	}
	if req.SecretAccessKey != "" {
		enc, err := h.CHManager.EncryptPassword(req.SecretAccessKey)
		if err != nil {
			WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", "")
			return
		}
		b.SecretAccessKeyEnc = enc
	}
	if err := h.DB.CreateS3Bucket(r.Context(), b); err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "duplicate", "Bucket name already in use", err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, bucketResponse{
		ID: b.ID.String(), Name: b.Name, Endpoint: b.Endpoint, Region: b.Region,
		Bucket: b.Bucket, HasKey: len(b.SecretAccessKeyEnc) > 0,
	})
}

// Delete removes a bucket.
func (h *S3BucketsHandlers) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := ulid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid id", err.Error())
		return
	}
	if err := h.DB.DeleteS3Bucket(r.Context(), id); err != nil {
		WriteProblem(w, r, http.StatusInternalServerError, "internal", "Internal error", err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type previewRequest struct {
	Path            string `json:"path"`              // required
	Format          string `json:"format"`            // optional, inferred otherwise
	AccessKeyID     string `json:"access_key_id"`     // optional override
	SecretAccessKey string `json:"secret_access_key"` // optional override
	StructureHint   string `json:"structure_hint"`    // optional
	WithSample      bool   `json:"with_sample"`
}

// PreviewPattern runs DESCRIBE on `s3(<path>, ...)` to surface the inferred schema
// and (optionally) a small preview of rows.
func (h *S3BucketsHandlers) PreviewPattern(w http.ResponseWriter, r *http.Request) {
	client := h.CHManager.Client()
	if client == nil {
		WriteProblem(w, r, http.StatusServiceUnavailable, "clickhouse-unreachable", "ClickHouse unreachable", "")
		return
	}
	id, err := ulid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid id", err.Error())
		return
	}
	bucket, err := h.DB.GetS3Bucket(r.Context(), id)
	if err != nil {
		WriteProblem(w, r, http.StatusNotFound, "not-found", "Bucket not found", "")
		return
	}
	var req previewRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "Invalid body", err.Error())
		return
	}
	if req.Path == "" {
		WriteProblem(w, r, http.StatusBadRequest, "invalid-request", "path is required", "")
		return
	}

	ak := req.AccessKeyID
	if ak == "" {
		ak = bucket.AccessKeyID
	}
	sk := req.SecretAccessKey
	if sk == "" && len(bucket.SecretAccessKeyEnc) > 0 {
		if dec, err := h.CHManager.DecryptPassword(bucket.SecretAccessKeyEnc); err == nil {
			sk = dec
		}
	}
	result, err := s3pkg.Describe(r.Context(), client, s3pkg.DescribeInput{
		Path: req.Path, Format: req.Format, AccessKeyID: ak, SecretAccessKey: sk,
		StructureHint: req.StructureHint,
	}, req.WithSample)
	if err != nil {
		WriteProblem(w, r, http.StatusBadGateway, "s3-describe-error", "Failed to describe path", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}


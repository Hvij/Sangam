package api

import (
	"net/http"

	"github.com/sangam/sangam/backend/internal/version"
)

// SystemHandlers serves admin-only system metadata.
type SystemHandlers struct {
	EncryptionKey []byte
}

type systemInfoResponse struct {
	Version                  string `json:"version"`
	BuildSHA                 string `json:"build_sha"`
	BuildDate                string `json:"build_date"`
	EncryptionKeyFingerprint string `json:"encryption_key_fingerprint"`
}

// GetInfo returns build metadata and the encryption key fingerprint (never the key).
func (h *SystemHandlers) GetInfo(w http.ResponseWriter, r *http.Request) {
	info := version.Current()
	writeJSON(w, http.StatusOK, systemInfoResponse{
		Version:                  info.Version,
		BuildSHA:                 info.BuildSHA,
		BuildDate:                info.BuildDate,
		EncryptionKeyFingerprint: version.EncryptionKeyFingerprint(h.EncryptionKey),
	})
}

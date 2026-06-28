package version

import (
	"crypto/sha256"
	"encoding/hex"
)

// EncryptionKeyFingerprint returns the SHA-256 hex digest of the encryption key.
// Used for backup/restore verification and the admin System settings page — never
// expose the key itself.
func EncryptionKeyFingerprint(key []byte) string {
	sum := sha256.Sum256(key)
	return hex.EncodeToString(sum[:])
}

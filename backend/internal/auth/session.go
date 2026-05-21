package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
)

const SessionCookieName = "sangam_session"

// NewSessionToken generates a random session token.
func NewSessionToken() (string, []byte, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", nil, err
	}
	token := hex.EncodeToString(b)
	hash := sha256.Sum256([]byte(token))
	return token, hash[:], nil
}

// HashSessionToken hashes a session token for lookup.
func HashSessionToken(token string) []byte {
	hash := sha256.Sum256([]byte(token))
	return hash[:]
}

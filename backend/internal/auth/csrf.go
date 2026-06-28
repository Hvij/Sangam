package auth

import (
	"encoding/hex"
)

const CSRFCookieName = "sangam_csrf"

// NewCSRFToken generates a random CSRF double-submit value.
func NewCSRFToken() (string, error) {
	b := make([]byte, 32)
	if _, err := readRand(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

package auth

import (
	"encoding/hex"
	"fmt"
	"strings"
)

const APITokenPrefix = "sng_"

// NewAPIToken generates a bearer token, its lookup prefix, and an Argon2id hash.
func NewAPIToken() (plaintext, prefix, hash string, err error) {
	b := make([]byte, 32)
	if _, err = readRand(b); err != nil {
		return "", "", "", err
	}
	plaintext = APITokenPrefix + hex.EncodeToString(b)
	prefix = TokenPrefix(plaintext)
	hash, err = HashPassword(plaintext)
	if err != nil {
		return "", "", "", err
	}
	return plaintext, prefix, hash, nil
}

// TokenPrefix returns the lookup prefix for a bearer token.
func TokenPrefix(token string) string {
	if !strings.HasPrefix(token, APITokenPrefix) {
		return token
	}
	body := strings.TrimPrefix(token, APITokenPrefix)
	if len(body) < 8 {
		return token
	}
	return APITokenPrefix + body[:8]
}

// VerifyAPIToken checks a plaintext token against a stored Argon2id hash.
func VerifyAPIToken(plaintext, hash string) (bool, error) {
	if plaintext == "" || hash == "" {
		return false, nil
	}
	return VerifyPassword(plaintext, hash)
}

// ValidTokenScope reports whether scope is read_only or read_write.
func ValidTokenScope(scope string) bool {
	return scope == "read_only" || scope == "read_write"
}

// NormalizeTokenScope returns scope or an error for invalid values.
func NormalizeTokenScope(scope string) (string, error) {
	scope = strings.TrimSpace(scope)
	if !ValidTokenScope(scope) {
		return "", fmt.Errorf("invalid scope")
	}
	return scope, nil
}

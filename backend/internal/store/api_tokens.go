package store

import (
	"context"
	"time"

	"github.com/sangam/sangam/backend/internal/ulid"
)

// APIToken is a bearer token row (metadata only — never the plaintext secret).
type APIToken struct {
	ID            ulid.ID
	UserID        *ulid.ID
	IsAdminToken  bool
	Name          string
	TokenPrefix   string
	TokenHash     string
	Scope         string
	LastUsedAt    *time.Time
	ExpiresAt     *time.Time
	RevokedAt     *time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
	OwnerEmail    string
	OwnerName     string
	OwnerRole     string
}

// CreateAPIToken inserts a new API token row.
func (db *DB) CreateAPIToken(ctx context.Context, t APIToken) error {
	var uid []byte
	if t.UserID != nil {
		uid = t.UserID[:]
	}
	_, err := db.pool.Exec(ctx, `
INSERT INTO api_tokens (id, user_id, is_admin_token, name, token_prefix, token_hash, scope, expires_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		t.ID[:], uid, t.IsAdminToken, t.Name, t.TokenPrefix, t.TokenHash, t.Scope, t.ExpiresAt)
	return err
}

// ListAPITokensForUser returns active tokens owned by a database user.
func (db *DB) ListAPITokensForUser(ctx context.Context, userID ulid.ID) ([]APIToken, error) {
	rows, err := db.pool.Query(ctx, `
SELECT id, user_id, is_admin_token, name, token_prefix, token_hash, scope, last_used_at, expires_at, revoked_at, created_at, updated_at
FROM api_tokens
WHERE user_id = $1 AND revoked_at IS NULL
  AND (expires_at IS NULL OR expires_at > now())
ORDER BY created_at DESC`, userID[:])
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanAPITokens(rows)
}

// ListAdminAPITokens returns active env-admin tokens (no users row).
func (db *DB) ListAdminAPITokens(ctx context.Context) ([]APIToken, error) {
	rows, err := db.pool.Query(ctx, `
SELECT id, user_id, is_admin_token, name, token_prefix, token_hash, scope, last_used_at, expires_at, revoked_at, created_at, updated_at
FROM api_tokens
WHERE is_admin_token = true AND revoked_at IS NULL
  AND (expires_at IS NULL OR expires_at > now())
ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanAPITokens(rows)
}

// GetAPITokenByID loads token metadata by id.
func (db *DB) GetAPITokenByID(ctx context.Context, id ulid.ID) (APIToken, error) {
	var t APIToken
	var uid []byte
	err := db.pool.QueryRow(ctx, `
SELECT id, user_id, is_admin_token, name, token_prefix, token_hash, scope, last_used_at, expires_at, revoked_at, created_at, updated_at
FROM api_tokens
WHERE id = $1`, id[:]).Scan(
		&t.ID, &uid, &t.IsAdminToken, &t.Name, &t.TokenPrefix, &t.TokenHash, &t.Scope,
		&t.LastUsedAt, &t.ExpiresAt, &t.RevokedAt, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		return t, err
	}
	if len(uid) == 16 {
		var userID ulid.ID
		copy(userID[:], uid)
		t.UserID = &userID
	}
	return t, nil
}

// ListAPITokensByPrefix returns candidate tokens for bearer authentication.
func (db *DB) ListAPITokensByPrefix(ctx context.Context, prefix string) ([]APIToken, error) {
	rows, err := db.pool.Query(ctx, `
SELECT t.id, t.user_id, t.is_admin_token, t.name, t.token_prefix, t.token_hash, t.scope,
       t.last_used_at, t.expires_at, t.revoked_at, t.created_at, t.updated_at,
       COALESCE(u.email, ''), COALESCE(u.name, ''), COALESCE(u.role, '')
FROM api_tokens t
LEFT JOIN users u ON u.id = t.user_id
WHERE t.token_prefix = $1
  AND t.revoked_at IS NULL
  AND (t.expires_at IS NULL OR t.expires_at > now())
  AND (t.is_admin_token = true OR (u.id IS NOT NULL AND u.is_active = true))`, prefix)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tokens []APIToken
	for rows.Next() {
		var t APIToken
		var uid []byte
		if err := rows.Scan(
			&t.ID, &uid, &t.IsAdminToken, &t.Name, &t.TokenPrefix, &t.TokenHash, &t.Scope,
			&t.LastUsedAt, &t.ExpiresAt, &t.RevokedAt, &t.CreatedAt, &t.UpdatedAt,
			&t.OwnerEmail, &t.OwnerName, &t.OwnerRole,
		); err != nil {
			return nil, err
		}
		if len(uid) == 16 {
			var userID ulid.ID
			copy(userID[:], uid)
			t.UserID = &userID
		}
		tokens = append(tokens, t)
	}
	return tokens, rows.Err()
}

// RevokeAPIToken marks a token revoked.
func (db *DB) RevokeAPIToken(ctx context.Context, id ulid.ID) error {
	_, err := db.pool.Exec(ctx, `
UPDATE api_tokens SET revoked_at = now(), updated_at = now()
WHERE id = $1 AND revoked_at IS NULL`, id[:])
	return err
}

// TouchAPITokenLastUsed updates last_used_at.
func (db *DB) TouchAPITokenLastUsed(ctx context.Context, id ulid.ID) error {
	_, err := db.pool.Exec(ctx, `UPDATE api_tokens SET last_used_at = now() WHERE id = $1`, id[:])
	return err
}

func scanAPITokens(rows interface {
	Next() bool
	Scan(dest ...any) error
	Err() error
}) ([]APIToken, error) {
	var tokens []APIToken
	for rows.Next() {
		var t APIToken
		var uid []byte
		if err := rows.Scan(
			&t.ID, &uid, &t.IsAdminToken, &t.Name, &t.TokenPrefix, &t.TokenHash, &t.Scope,
			&t.LastUsedAt, &t.ExpiresAt, &t.RevokedAt, &t.CreatedAt, &t.UpdatedAt,
		); err != nil {
			return nil, err
		}
		if len(uid) == 16 {
			var userID ulid.ID
			copy(userID[:], uid)
			t.UserID = &userID
		}
		tokens = append(tokens, t)
	}
	return tokens, rows.Err()
}

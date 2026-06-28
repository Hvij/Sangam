package store

import (
	"context"
	"time"

	"github.com/sangam/sangam/backend/internal/ulid"
)

// GoogleSheetsConnection is a registered Google service-account profile.
type GoogleSheetsConnection struct {
	ID                  ulid.ID
	Name                string
	ServiceAccountEmail string
	CredentialsEnc      []byte
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

// ListGoogleSheetsConnections returns all connections.
func (db *DB) ListGoogleSheetsConnections(ctx context.Context) ([]GoogleSheetsConnection, error) {
	rows, err := db.pool.Query(ctx, `
SELECT id, name, service_account_email, credentials_encrypted, created_at, updated_at
FROM google_sheets_connections ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []GoogleSheetsConnection
	for rows.Next() {
		var c GoogleSheetsConnection
		if err := rows.Scan(&c.ID, &c.Name, &c.ServiceAccountEmail, &c.CredentialsEnc, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// GetGoogleSheetsConnection loads one connection.
func (db *DB) GetGoogleSheetsConnection(ctx context.Context, id ulid.ID) (GoogleSheetsConnection, error) {
	var c GoogleSheetsConnection
	err := db.pool.QueryRow(ctx, `
SELECT id, name, service_account_email, credentials_encrypted, created_at, updated_at
FROM google_sheets_connections WHERE id = $1`, id[:]).Scan(
		&c.ID, &c.Name, &c.ServiceAccountEmail, &c.CredentialsEnc, &c.CreatedAt, &c.UpdatedAt,
	)
	return c, err
}

// CreateGoogleSheetsConnection inserts a connection.
func (db *DB) CreateGoogleSheetsConnection(ctx context.Context, c GoogleSheetsConnection) error {
	_, err := db.pool.Exec(ctx, `
INSERT INTO google_sheets_connections (id, name, service_account_email, credentials_encrypted)
VALUES ($1, $2, $3, $4)`,
		c.ID[:], c.Name, c.ServiceAccountEmail, c.CredentialsEnc)
	return err
}

// DeleteGoogleSheetsConnection removes a connection.
func (db *DB) DeleteGoogleSheetsConnection(ctx context.Context, id ulid.ID) error {
	_, err := db.pool.Exec(ctx, `DELETE FROM google_sheets_connections WHERE id = $1`, id[:])
	return err
}

// UpdatePipelineLastSynced sets last_synced_at for a pipeline.
func (db *DB) UpdatePipelineLastSynced(ctx context.Context, id ulid.ID, at time.Time) error {
	_, err := db.pool.Exec(ctx, `
UPDATE pipelines SET last_synced_at = $2, updated_at = now() WHERE id = $1`, id[:], at.UTC())
	return err
}

// ListActiveGSheetPipelines returns non-paused Google Sheets pipelines.
func (db *DB) ListActiveGSheetPipelines(ctx context.Context) ([]Pipeline, error) {
	return db.ListPipelines(ctx, "gsheet")
}

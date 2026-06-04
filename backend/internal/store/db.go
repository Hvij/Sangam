package store

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sangam/sangam/backend/internal/ulid"
)

// DB wraps the Postgres connection pool and queries.
type DB struct {
	pool *pgxpool.Pool
}

// NewDB creates a store from a connection pool.
func NewDB(pool *pgxpool.Pool) *DB {
	return &DB{pool: pool}
}

// User represents a user row.
type User struct {
	ID                 ulid.ID
	Email              string
	PasswordHash       string
	Name               string
	Role               string
	MustChangePassword bool
	IsActive           bool
	LastLoginAt        *time.Time
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

// SessionUser is a session left-joined with its user. For an env-admin session
// (IsAdminSession=true) there is no users row: UserID is the zero value and the user
// fields are empty — the caller fills identity from configuration.
type SessionUser struct {
	SessionID          ulid.ID
	UserID             ulid.ID
	IsAdminSession     bool
	ExpiresAt          time.Time
	Email              string
	Name               string
	Role               string
	MustChangePassword bool
}

// Cluster is a ClickHouse cluster row.
type Cluster struct {
	ID                 ulid.ID
	Name               string
	Host               string
	Port               int
	Database           string
	Username           string
	PasswordEncrypted  []byte
	Secure             bool
	IsDefault          bool
	ConnectionSettings json.RawMessage
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

// GetUserByEmail loads a user by email.
func (db *DB) GetUserByEmail(ctx context.Context, email string) (User, error) {
	var u User
	err := db.pool.QueryRow(ctx, `
SELECT id, email, password_hash, name, role, must_change_password, is_active, last_login_at, created_at, updated_at
FROM users WHERE email = $1 AND is_active = true`, email).Scan(
		&u.ID, &u.Email, &u.PasswordHash, &u.Name, &u.Role, &u.MustChangePassword, &u.IsActive,
		&u.LastLoginAt, &u.CreatedAt, &u.UpdatedAt,
	)
	return u, err
}

// GetUserByID loads a user by ID.
func (db *DB) GetUserByID(ctx context.Context, id ulid.ID) (User, error) {
	var u User
	err := db.pool.QueryRow(ctx, `
SELECT id, email, password_hash, name, role, must_change_password, is_active, last_login_at, created_at, updated_at
FROM users WHERE id = $1`, id[:]).Scan(
		&u.ID, &u.Email, &u.PasswordHash, &u.Name, &u.Role, &u.MustChangePassword, &u.IsActive,
		&u.LastLoginAt, &u.CreatedAt, &u.UpdatedAt,
	)
	return u, err
}

// CountUsers returns user count.
func (db *DB) CountUsers(ctx context.Context) (int64, error) {
	var n int64
	err := db.pool.QueryRow(ctx, `SELECT count(*) FROM users`).Scan(&n)
	return n, err
}

// CreateUser inserts a new user.
func (db *DB) CreateUser(ctx context.Context, u User) error {
	_, err := db.pool.Exec(ctx, `
INSERT INTO users (id, email, password_hash, name, role, must_change_password)
VALUES ($1, $2, $3, $4, $5, $6)`,
		u.ID[:], u.Email, u.PasswordHash, u.Name, u.Role, u.MustChangePassword)
	return err
}

// UpdateUserPassword updates password and clears must_change_password.
func (db *DB) UpdateUserPassword(ctx context.Context, id ulid.ID, hash string) error {
	_, err := db.pool.Exec(ctx, `
UPDATE users SET password_hash = $2, must_change_password = false, updated_at = now() WHERE id = $1`,
		id[:], hash)
	return err
}

// ListUsers returns all users ordered by email.
func (db *DB) ListUsers(ctx context.Context) ([]User, error) {
	rows, err := db.pool.Query(ctx, `
SELECT id, email, password_hash, name, role, must_change_password, is_active, last_login_at, created_at, updated_at
FROM users ORDER BY email`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var users []User
	for rows.Next() {
		var u User
		if err := rows.Scan(
			&u.ID, &u.Email, &u.PasswordHash, &u.Name, &u.Role, &u.MustChangePassword, &u.IsActive,
			&u.LastLoginAt, &u.CreatedAt, &u.UpdatedAt,
		); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

// UpdateUser updates profile fields for a user.
func (db *DB) UpdateUser(ctx context.Context, id ulid.ID, name, role string, isActive bool) error {
	_, err := db.pool.Exec(ctx, `
UPDATE users SET name = $2, role = $3, is_active = $4, updated_at = now() WHERE id = $1`,
		id[:], name, role, isActive)
	return err
}

// SetUserPassword sets password and optional must_change_password flag.
func (db *DB) SetUserPassword(ctx context.Context, id ulid.ID, hash string, mustChange bool) error {
	_, err := db.pool.Exec(ctx, `
UPDATE users SET password_hash = $2, must_change_password = $3, updated_at = now() WHERE id = $1`,
		id[:], hash, mustChange)
	return err
}

// CountActiveAdmins returns active users with admin role.
func (db *DB) CountActiveAdmins(ctx context.Context) (int64, error) {
	var n int64
	err := db.pool.QueryRow(ctx, `
SELECT count(*) FROM users WHERE role = 'admin' AND is_active = true`).Scan(&n)
	return n, err
}

// UpdateUserLastLogin sets last_login_at.
func (db *DB) UpdateUserLastLogin(ctx context.Context, id ulid.ID) error {
	_, err := db.pool.Exec(ctx, `UPDATE users SET last_login_at = now() WHERE id = $1`, id[:])
	return err
}

// CreateSession inserts a session. userID is nil for an env-admin session, which sets
// is_admin_session and carries no users foreign key.
func (db *DB) CreateSession(ctx context.Context, id ulid.ID, userID *ulid.ID, isAdmin bool, tokenHash []byte, expires time.Time, ua, ip string) error {
	var uid []byte
	if userID != nil {
		uid = userID[:]
	}
	_, err := db.pool.Exec(ctx, `
INSERT INTO sessions (id, user_id, is_admin_session, token_hash, expires_at, user_agent, ip_address)
VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		id[:], uid, isAdmin, tokenHash, expires, ua, ip)
	return err
}

// GetSessionByTokenHash loads a live session left-joined with its user. Admin sessions
// have no user row; their identity is resolved from configuration by the caller.
func (db *DB) GetSessionByTokenHash(ctx context.Context, tokenHash []byte) (SessionUser, error) {
	var s SessionUser
	var uid []byte
	var email, name, role *string
	var mustChange *bool
	err := db.pool.QueryRow(ctx, `
SELECT s.id, s.user_id, s.is_admin_session, s.expires_at, u.email, u.name, u.role, u.must_change_password
FROM sessions s
LEFT JOIN users u ON u.id = s.user_id
WHERE s.token_hash = $1 AND s.expires_at > now()
  AND (s.is_admin_session = true OR (u.id IS NOT NULL AND u.is_active = true))`, tokenHash).Scan(
		&s.SessionID, &uid, &s.IsAdminSession, &s.ExpiresAt, &email, &name, &role, &mustChange,
	)
	if err != nil {
		return s, err
	}
	if len(uid) == 16 {
		copy(s.UserID[:], uid)
	}
	if email != nil {
		s.Email = *email
	}
	if name != nil {
		s.Name = *name
	}
	if role != nil {
		s.Role = *role
	}
	if mustChange != nil {
		s.MustChangePassword = *mustChange
	}
	return s, nil
}

// DeleteSessionByTokenHash removes a session.
func (db *DB) DeleteSessionByTokenHash(ctx context.Context, tokenHash []byte) error {
	_, err := db.pool.Exec(ctx, `DELETE FROM sessions WHERE token_hash = $1`, tokenHash)
	return err
}

// CountRecentFailedLogins counts failed attempts in 15 minutes.
func (db *DB) CountRecentFailedLogins(ctx context.Context, email string) (int64, error) {
	var n int64
	err := db.pool.QueryRow(ctx, `
SELECT count(*) FROM login_attempts
WHERE email = $1 AND success = false AND attempted_at > now() - interval '15 minutes'`, email).Scan(&n)
	return n, err
}

// InsertLoginAttempt records a login attempt.
func (db *DB) InsertLoginAttempt(ctx context.Context, email string, success bool) error {
	_, err := db.pool.Exec(ctx, `INSERT INTO login_attempts (email, success) VALUES ($1, $2)`, email, success)
	return err
}

// GetClusterByName loads cluster config.
func (db *DB) GetClusterByName(ctx context.Context, name string) (Cluster, error) {
	var c Cluster
	err := db.pool.QueryRow(ctx, `
SELECT id, name, host, port, database, username, password_encrypted, secure, is_default, connection_settings, created_at, updated_at
FROM clickhouse_clusters WHERE name = $1`, name).Scan(
		&c.ID, &c.Name, &c.Host, &c.Port, &c.Database, &c.Username, &c.PasswordEncrypted,
		&c.Secure, &c.IsDefault, &c.ConnectionSettings, &c.CreatedAt, &c.UpdatedAt,
	)
	return c, err
}

// GetDefaultCluster returns the active default cluster.
func (db *DB) GetDefaultCluster(ctx context.Context) (Cluster, error) {
	var c Cluster
	err := db.pool.QueryRow(ctx, `
SELECT id, name, host, port, database, username, password_encrypted, secure, is_default, connection_settings, created_at, updated_at
FROM clickhouse_clusters WHERE is_default = true LIMIT 1`).Scan(
		&c.ID, &c.Name, &c.Host, &c.Port, &c.Database, &c.Username, &c.PasswordEncrypted,
		&c.Secure, &c.IsDefault, &c.ConnectionSettings, &c.CreatedAt, &c.UpdatedAt,
	)
	return c, err
}

// ListClusters returns all registered ClickHouse clusters.
func (db *DB) ListClusters(ctx context.Context) ([]Cluster, error) {
	rows, err := db.pool.Query(ctx, `
SELECT id, name, host, port, database, username, password_encrypted, secure, is_default, connection_settings, created_at, updated_at
FROM clickhouse_clusters ORDER BY is_default DESC, name ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Cluster
	for rows.Next() {
		var c Cluster
		if err := rows.Scan(
			&c.ID, &c.Name, &c.Host, &c.Port, &c.Database, &c.Username, &c.PasswordEncrypted,
			&c.Secure, &c.IsDefault, &c.ConnectionSettings, &c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// CountClusters returns how many clusters exist.
func (db *DB) CountClusters(ctx context.Context) (int64, error) {
	var n int64
	err := db.pool.QueryRow(ctx, `SELECT count(*) FROM clickhouse_clusters`).Scan(&n)
	return n, err
}

// UpsertCluster saves cluster configuration.
func (db *DB) UpsertCluster(ctx context.Context, c Cluster) (Cluster, error) {
	settings := c.ConnectionSettings
	if settings == nil {
		settings = json.RawMessage(`{}`)
	}
	err := db.pool.QueryRow(ctx, `
INSERT INTO clickhouse_clusters (id, name, host, port, database, username, password_encrypted, secure, is_default, connection_settings)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
ON CONFLICT (name) DO UPDATE SET
  host = EXCLUDED.host, port = EXCLUDED.port, database = EXCLUDED.database,
  username = EXCLUDED.username, password_encrypted = EXCLUDED.password_encrypted,
  secure = EXCLUDED.secure, is_default = EXCLUDED.is_default,
  connection_settings = EXCLUDED.connection_settings,
  updated_at = now()
RETURNING id, name, host, port, database, username, password_encrypted, secure, is_default, connection_settings, created_at, updated_at`,
		c.ID[:], c.Name, c.Host, c.Port, c.Database, c.Username, c.PasswordEncrypted, c.Secure, c.IsDefault, settings,
	).Scan(
		&c.ID, &c.Name, &c.Host, &c.Port, &c.Database, &c.Username, &c.PasswordEncrypted,
		&c.Secure, &c.IsDefault, &c.ConnectionSettings, &c.CreatedAt, &c.UpdatedAt,
	)
	return c, err
}

// SetDefaultCluster marks one cluster as the active default.
func (db *DB) SetDefaultCluster(ctx context.Context, name string) (Cluster, error) {
	tx, err := db.pool.Begin(ctx)
	if err != nil {
		return Cluster{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `UPDATE clickhouse_clusters SET is_default = false WHERE is_default = true`); err != nil {
		return Cluster{}, err
	}
	var c Cluster
	err = tx.QueryRow(ctx, `
UPDATE clickhouse_clusters SET is_default = true, updated_at = now() WHERE name = $1
RETURNING id, name, host, port, database, username, password_encrypted, secure, is_default, connection_settings, created_at, updated_at`, name).Scan(
		&c.ID, &c.Name, &c.Host, &c.Port, &c.Database, &c.Username, &c.PasswordEncrypted,
		&c.Secure, &c.IsDefault, &c.ConnectionSettings, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return Cluster{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Cluster{}, err
	}
	return c, nil
}

// DeleteClusterByName removes a cluster by name.
func (db *DB) DeleteClusterByName(ctx context.Context, name string) error {
	tag, err := db.pool.Exec(ctx, `DELETE FROM clickhouse_clusters WHERE name = $1`, name)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

// InsertAuditLog appends an audit entry. actorEmail records the acting principal's
// email directly so env-admin actions (which have no actor_user_id) stay attributable.
func (db *DB) InsertAuditLog(ctx context.Context, id ulid.ID, actorUserID *ulid.ID, actorKind, actorEmail, action, resourceKind, resourceID, requestID, ip, ua string, before, after json.RawMessage) error {
	var actorBytes []byte
	if actorUserID != nil {
		actorBytes = actorUserID[:]
	}
	_, err := db.pool.Exec(ctx, `
INSERT INTO audit_log (id, actor_user_id, actor_kind, actor_email, action, resource_kind, resource_id, before_state, after_state, request_id, ip_address, user_agent)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
		id[:], actorBytes, actorKind, actorEmail, action, resourceKind, resourceID, before, after, requestID, ip, ua)
	return err
}

// Pool returns the underlying pool.
func (db *DB) Pool() *pgxpool.Pool {
	return db.pool
}

// IsNotFound returns true if err is pgx.ErrNoRows.
func IsNotFound(err error) bool {
	return err == pgx.ErrNoRows
}

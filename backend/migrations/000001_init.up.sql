CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = now();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TABLE users (
  id bytea PRIMARY KEY,
  email text NOT NULL UNIQUE,
  password_hash text NOT NULL,
  name text NOT NULL DEFAULT '',
  role text NOT NULL CHECK (role IN ('admin', 'engineer', 'viewer')),
  must_change_password boolean NOT NULL DEFAULT false,
  is_active boolean NOT NULL DEFAULT true,
  last_login_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TRIGGER users_updated_at
  BEFORE UPDATE ON users
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE sessions (
  id bytea PRIMARY KEY,
  user_id bytea NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  token_hash bytea NOT NULL UNIQUE,
  expires_at timestamptz NOT NULL,
  user_agent text,
  ip_address text,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX sessions_token_hash_idx ON sessions(token_hash);
CREATE INDEX sessions_user_id_idx ON sessions(user_id);

CREATE TABLE clickhouse_clusters (
  id bytea PRIMARY KEY,
  name text NOT NULL UNIQUE,
  host text NOT NULL,
  port int NOT NULL DEFAULT 9000,
  database text NOT NULL DEFAULT 'default',
  username text NOT NULL,
  password_encrypted bytea NOT NULL,
  secure boolean NOT NULL DEFAULT false,
  connection_settings jsonb NOT NULL DEFAULT '{}',
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TRIGGER clickhouse_clusters_updated_at
  BEFORE UPDATE ON clickhouse_clusters
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE audit_log (
  id bytea PRIMARY KEY,
  actor_user_id bytea REFERENCES users(id),
  actor_kind text NOT NULL CHECK (actor_kind IN ('user', 'api_token', 'system')),
  action text NOT NULL,
  resource_kind text NOT NULL,
  resource_id text,
  before_state jsonb,
  after_state jsonb,
  request_id text NOT NULL,
  ip_address text,
  user_agent text,
  occurred_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX audit_log_occurred_at_idx ON audit_log(occurred_at DESC);
CREATE INDEX audit_log_actor_user_id_idx ON audit_log(actor_user_id);

CREATE TABLE login_attempts (
  email text NOT NULL,
  attempted_at timestamptz NOT NULL DEFAULT now(),
  success boolean NOT NULL DEFAULT false
);

CREATE INDEX login_attempts_email_time_idx ON login_attempts(email, attempted_at DESC);

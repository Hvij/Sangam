CREATE TABLE api_tokens (
  id bytea PRIMARY KEY,
  user_id bytea REFERENCES users(id) ON DELETE CASCADE,
  is_admin_token boolean NOT NULL DEFAULT false,
  name text NOT NULL,
  token_prefix text NOT NULL,
  token_hash text NOT NULL,
  scope text NOT NULL CHECK (scope IN ('read_only', 'read_write')),
  last_used_at timestamptz,
  expires_at timestamptz,
  revoked_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT api_tokens_owner_check CHECK (
    (is_admin_token = true AND user_id IS NULL)
    OR (is_admin_token = false AND user_id IS NOT NULL)
  )
);

CREATE TRIGGER api_tokens_updated_at
  BEFORE UPDATE ON api_tokens
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE INDEX api_tokens_user_id_idx ON api_tokens(user_id) WHERE revoked_at IS NULL;
CREATE INDEX api_tokens_prefix_idx ON api_tokens(token_prefix) WHERE revoked_at IS NULL;

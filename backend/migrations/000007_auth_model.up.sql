-- Auth model conformance (CLAUDE.md §2.1, phase-1.md §2.2):
-- the admin is an env-only identity with no users row, so an admin session has no
-- user_id and must be flagged explicitly.
ALTER TABLE sessions ALTER COLUMN user_id DROP NOT NULL;
ALTER TABLE sessions ADD COLUMN is_admin_session boolean NOT NULL DEFAULT false;

-- Attribute every audit entry to an email directly. Env-admin actions have no
-- actor_user_id, so the actor email cannot be derived from a users join.
ALTER TABLE audit_log ADD COLUMN actor_email text;

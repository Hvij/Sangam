ALTER TABLE audit_log DROP COLUMN actor_email;

-- Admin sessions have no user_id; remove them before restoring the NOT NULL constraint.
DELETE FROM sessions WHERE user_id IS NULL;
ALTER TABLE sessions DROP COLUMN is_admin_session;
ALTER TABLE sessions ALTER COLUMN user_id SET NOT NULL;

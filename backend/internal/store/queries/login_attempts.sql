-- name: InsertLoginAttempt :exec
INSERT INTO login_attempts (email, success) VALUES ($1, $2);

-- name: CountRecentFailedLogins :one
SELECT count(*)::bigint FROM login_attempts
WHERE email = $1 AND success = false AND attempted_at > now() - interval '15 minutes';

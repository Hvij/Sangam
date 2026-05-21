-- name: InsertAuditLog :one
INSERT INTO audit_log (
  id, actor_user_id, actor_kind, action, resource_kind, resource_id,
  before_state, after_state, request_id, ip_address, user_agent
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
RETURNING *;

-- name: ListAuditLog :many
SELECT * FROM audit_log
ORDER BY occurred_at DESC
LIMIT $1 OFFSET $2;

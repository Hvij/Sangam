package store

import (
	"context"
	"encoding/json"
	"time"

	"github.com/sangam/sangam/backend/internal/ulid"
)

// AuditEvent is a single audit_log row.
type AuditEvent struct {
	ID           ulid.ID
	ActorUserID  *ulid.ID
	ActorKind    string
	ActorEmail   string
	Action       string
	ResourceKind string
	ResourceID   string
	BeforeState  json.RawMessage
	AfterState   json.RawMessage
	RequestID    string
	IPAddress    string
	UserAgent    string
	OccurredAt   time.Time
}

// ListAuditEvents returns recent audit events with simple filters. Pagination uses
// the occurred_at + id pair as a cursor.
func (db *DB) ListAuditEvents(ctx context.Context, actorEmail, action, resourceKind string, since, until *time.Time, limit int) ([]AuditEvent, error) {
	if limit <= 0 {
		limit = 100
	}
	q := `
SELECT a.id, a.actor_user_id, a.actor_kind, COALESCE(NULLIF(a.actor_email, ''), u.email, ''), a.action, a.resource_kind, a.resource_id,
  a.before_state, a.after_state, a.request_id, a.ip_address, a.user_agent, a.occurred_at
FROM audit_log a
LEFT JOIN users u ON u.id = a.actor_user_id
WHERE 1=1`
	args := []interface{}{}
	if actorEmail != "" {
		args = append(args, actorEmail)
		q += " AND COALESCE(NULLIF(a.actor_email, ''), u.email, '') ILIKE $" + numToParam(len(args))
	}
	if action != "" {
		args = append(args, action+"%")
		q += " AND a.action ILIKE $" + numToParam(len(args))
	}
	if resourceKind != "" {
		args = append(args, resourceKind)
		q += " AND a.resource_kind = $" + numToParam(len(args))
	}
	if since != nil {
		args = append(args, *since)
		q += " AND a.occurred_at >= $" + numToParam(len(args))
	}
	if until != nil {
		args = append(args, *until)
		q += " AND a.occurred_at <= $" + numToParam(len(args))
	}
	args = append(args, limit)
	q += " ORDER BY a.occurred_at DESC LIMIT $" + numToParam(len(args))
	rows, err := db.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AuditEvent
	for rows.Next() {
		var e AuditEvent
		var actor []byte
		if err := rows.Scan(&e.ID, &actor, &e.ActorKind, &e.ActorEmail, &e.Action, &e.ResourceKind, &e.ResourceID,
			&e.BeforeState, &e.AfterState, &e.RequestID, &e.IPAddress, &e.UserAgent, &e.OccurredAt); err != nil {
			return nil, err
		}
		if len(actor) == 16 {
			var id ulid.ID
			copy(id[:], actor)
			e.ActorUserID = &id
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func numToParam(n int) string {
	switch n {
	case 1:
		return "1"
	case 2:
		return "2"
	case 3:
		return "3"
	case 4:
		return "4"
	case 5:
		return "5"
	case 6:
		return "6"
	case 7:
		return "7"
	case 8:
		return "8"
	default:
		return "1"
	}
}

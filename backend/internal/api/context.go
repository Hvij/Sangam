package api

import (
	"context"

	"github.com/sangam/sangam/backend/internal/ulid"
)

type ctxKey int

const (
	requestIDKey ctxKey = iota
	userKey
)

// UserContext holds authenticated user info.
type UserContext struct {
	ID                 ulid.ID
	Email              string
	Name               string
	Role               string
	MustChangePassword bool
}

// WithRequestID attaches a request ID to context.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey, id)
}

// RequestIDFromContext returns the request ID.
func RequestIDFromContext(ctx context.Context) string {
	v, _ := ctx.Value(requestIDKey).(string)
	return v
}

// WithUser attaches user to context.
func WithUser(ctx context.Context, u UserContext) context.Context {
	return context.WithValue(ctx, userKey, u)
}

// UserFromContext returns the authenticated user.
func UserFromContext(ctx context.Context) (UserContext, bool) {
	u, ok := ctx.Value(userKey).(UserContext)
	return u, ok
}

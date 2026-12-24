// Package httpx holds the HTTP conventions every module shares: who is calling,
// how routes declare the role they need, how errors look, and how changes reach
// the audit log.
package httpx

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Role is a workspace role. Higher roles include every lower one.
type Role string

// The fixed workspace roles.
const (
	Viewer Role = "viewer" // sees everything except secrets
	Editor Role = "editor" // also runs SQL, kills queries, manages sources
	Admin  Role = "admin"  // also manages clusters, members, tokens, alerts
	Owner  Role = "owner"  // also manages owners and creates workspaces
)

var rank = map[Role]int{Viewer: 1, Editor: 2, Admin: 3, Owner: 4}

// Valid reports whether r is one of the fixed roles.
func (r Role) Valid() bool { return rank[r] > 0 }

// Includes reports whether r has at least the rights of other.
func (r Role) Includes(other Role) bool { return rank[r] >= rank[other] }

// Principal is the authenticated caller.
type Principal struct {
	UserID      string // empty for API tokens
	Name        string // email, or the token's name
	WorkspaceID string // empty until a workspace route resolves it
	Role        Role
	Via         string // "session" or "token"
	AllowSQL    bool   // whether SQL may be run; always true for sessions
}

type principalKey struct{}

// WithPrincipal attaches the caller to ctx.
func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, p)
}

// Caller returns the caller attached to ctx.
func Caller(ctx context.Context) Principal {
	p, _ := ctx.Value(principalKey{}).(Principal)
	return p
}

// Error is an error whose message is safe and useful to show to the caller.
type Error struct {
	Status  int
	Code    string
	Message string
}

func (e *Error) Error() string { return e.Message }

// Errorf makes an Error. The code is derived from the status.
func Errorf(status int, format string, args ...any) *Error {
	code := strings.ReplaceAll(strings.ToLower(http.StatusText(status)), " ", "_")
	return &Error{status, code, fmt.Sprintf(format, args...)}
}

// Handler returns a value to send as JSON, or nil for 204 No Content.
type Handler func(w http.ResponseWriter, r *http.Request) (any, error)

// Authenticator resolves callers. The identity module implements it.
type Authenticator interface {
	// Authenticate returns the caller, or an *Error with status 401.
	Authenticate(r *http.Request) (Principal, error)
	// Authorize fills in the caller's role in a workspace, or returns an *Error
	// with status 404 if they are not in it.
	Authorize(ctx context.Context, p Principal, workspaceID string) (Principal, error)
}

// Auditor records changes. The audit module implements it.
type Auditor interface {
	Record(ctx context.Context, p Principal, action, target, ip string)
}

// Router registers routes with the access rule each one needs.
type Router struct {
	Mux   *http.ServeMux
	Auth  Authenticator
	Audit Auditor
}

// Public registers a route that needs no login.
func (rt *Router) Public(pattern string, h Handler) {
	method, path, _ := strings.Cut(pattern, " ")
	rt.Mux.HandleFunc(method+" /api/v1"+path, func(w http.ResponseWriter, r *http.Request) { serve(w, r, h) })
}

// User registers a route for any signed-in person, outside a workspace.
func (rt *Router) User(pattern string, h Handler) {
	rt.Public(pattern, func(w http.ResponseWriter, r *http.Request) (any, error) {
		p, err := rt.Auth.Authenticate(r)
		if err != nil {
			return nil, err
		}
		if p.UserID == "" {
			return nil, Errorf(http.StatusForbidden, "API tokens cannot use this endpoint. Sign in instead.")
		}
		return h(w, r.WithContext(WithPrincipal(r.Context(), p)))
	})
}

type auditKey struct{}

// Target names the thing a request changed, for the audit log.
func Target(r *http.Request, target string) {
	if t, ok := r.Context().Value(auditKey{}).(*string); ok {
		*t = target
	}
}

// Workspace registers a route under /workspaces/{ws} that needs at least role.
// Routes that change something must name an action; the audit
// log gets each success, and each failure of an attempt that named its target,
// because part of it may have happened.
func (rt *Router) Workspace(pattern string, role Role, action string, h Handler) {
	method, path, _ := strings.Cut(pattern, " ")
	if method != http.MethodGet && action == "" {
		panic("route " + pattern + " changes state but names no audit action")
	}
	rt.Public(method+" /workspaces/{ws}"+path, func(w http.ResponseWriter, r *http.Request) (any, error) {
		p, err := rt.Auth.Authenticate(r)
		if err != nil {
			return nil, err
		}
		if p, err = rt.Auth.Authorize(r.Context(), p, r.PathValue("ws")); err != nil {
			return nil, err
		}
		if !p.Role.Includes(role) {
			return nil, Errorf(http.StatusForbidden, "This needs the %s role. You are %s here.", role, p.Role)
		}
		var target string
		ctx := context.WithValue(WithPrincipal(r.Context(), p), auditKey{}, &target)
		out, err := h(w, r.WithContext(ctx))
		if action != "" && (err == nil || target != "") {
			if err != nil {
				target += " (failed)"
			}
			rt.Audit.Record(context.WithoutCancel(ctx), p, action, target, ClientIP(r))
		}
		return out, err
	})
}

func serve(w http.ResponseWriter, r *http.Request, h Handler) {
	out, err := h(w, r)
	if err != nil {
		WriteError(w, r, err)
		return
	}
	if out == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// WriteError sends err. Anything that is not an *Error is logged and hidden,
// except the two Postgres outcomes every module meets: not found and duplicate.
func WriteError(w http.ResponseWriter, r *http.Request, err error) {
	var e *Error
	var pg *pgconn.PgError
	switch {
	case errors.As(err, &e):
	case errors.Is(err, pgx.ErrNoRows):
		e = Errorf(http.StatusNotFound, "Not found. It may have been deleted.")
	case errors.As(err, &pg) && pg.Code == "23505":
		e = Errorf(http.StatusConflict, "That name is already in use. Choose another.")
	case errors.As(err, &pg) && pg.Code == "22P02":
		e = Errorf(http.StatusNotFound, "Not found. The ID in the address is not valid.")
	case errors.Is(err, context.Canceled):
		return
	default:
		slog.Error("request failed", "method", r.Method, "path", r.URL.Path, "err", err)
		e = Errorf(http.StatusInternalServerError, "Something went wrong on the server. The server log has the details.")
	}
	writeJSON(w, e.Status, map[string]any{"error": map[string]string{"code": e.Code, "message": e.Message}})
}

// Decode reads a JSON body into v, rejecting unknown fields and large bodies.
func Decode(w http.ResponseWriter, r *http.Request, v any) error {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		return Errorf(http.StatusBadRequest, "The request body is not valid: %v", err)
	}
	return nil
}

// ClientIP returns the peer address. Forwarded headers are not trusted because
// anyone can send them.
func ClientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// IntParam reads a query parameter, using def when it is missing or outside
// the range.
func IntParam(r *http.Request, name string, def, low, high int) int {
	n, err := strconv.Atoi(r.URL.Query().Get(name))
	if err != nil || n < low || n > high {
		return def
	}
	return n
}

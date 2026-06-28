package auth

import (
	"context"
	"crypto/subtle"
	"sync"

	"github.com/sangam/sangam/backend/internal/ulid"
)

// Identity is an authenticated principal returned by a Provider.
type Identity struct {
	UserID             ulid.ID // zero value for the env admin, which has no users row
	Email              string
	Name               string
	Role               string // admin | engineer | viewer
	IsAdminSession     bool   // true only for the env-admin identity
	MustChangePassword bool
}

// Provider authenticates an (email, password) pair.
//
// matched is false when the credentials do not resolve to this provider's identity
// (wrong password, unknown user, disabled login). err is reserved for infrastructure
// failures such as a database error — never for a simple credential mismatch, so the
// caller can distinguish "try the next provider / reject" from "the request failed".
type Provider interface {
	Authenticate(ctx context.Context, email, password string) (id Identity, matched bool, err error)
}

// EnvAdminProvider authenticates the bootstrap admin whose credentials live only in the
// environment (CLAUDE.md §2.1). Nothing about the admin is read from or written to
// Postgres. Both fields are compared in constant time so a failed login does not reveal
// which one mismatched.
type EnvAdminProvider struct {
	Email    string
	Password string
	Name     string // display name; defaults to "Admin"
}

// Authenticate returns the admin identity when email and password both match the
// configured env credentials. When either env value is empty, admin login is disabled.
func (p *EnvAdminProvider) Authenticate(_ context.Context, email, password string) (Identity, bool, error) {
	if p.Email == "" || p.Password == "" {
		return Identity{}, false, nil
	}
	// Evaluate both comparisons unconditionally; do not short-circuit on the email.
	emailOK := subtle.ConstantTimeCompare([]byte(email), []byte(p.Email)) == 1
	passOK := subtle.ConstantTimeCompare([]byte(password), []byte(p.Password)) == 1
	if !emailOK || !passOK {
		return Identity{}, false, nil
	}
	name := p.Name
	if name == "" {
		name = "Admin"
	}
	return Identity{Email: p.Email, Name: name, Role: "admin", IsAdminSession: true}, true, nil
}

// DBUser is the minimal user record LocalDBProvider verifies against. The api layer
// adapts store.User into this shape so the auth package stays free of a store import.
type DBUser struct {
	ID                 ulid.ID
	Email              string
	PasswordHash       string
	Name               string
	Role               string
	MustChangePassword bool
}

var (
	dummyHashOnce sync.Once
	dummyHashVal  string
)

// dummyHash returns a valid argon2id hash used to spend equivalent CPU verifying a
// password when the user does not exist, so login latency does not reveal whether an
// account exists. Computed lazily once.
func dummyHash() string {
	dummyHashOnce.Do(func() {
		if h, err := HashPassword("sangam-dummy-verify-target"); err == nil {
			dummyHashVal = h
		}
	})
	return dummyHashVal
}

// LocalDBProvider authenticates users stored in Postgres with Argon2id.
type LocalDBProvider struct {
	// Lookup returns the user for an email. found is false when no such active user
	// exists; err is reserved for infrastructure failures.
	Lookup func(ctx context.Context, email string) (user DBUser, found bool, err error)
	// ReservedEmail is the env-admin email. It is never authenticated here, so a stale
	// users row that happens to share the admin email cannot be used to log in.
	ReservedEmail string
}

// Authenticate verifies the password against the stored Argon2id hash. It refuses the
// reserved admin email and performs a dummy verification for unknown users.
func (p *LocalDBProvider) Authenticate(ctx context.Context, email, password string) (Identity, bool, error) {
	if p.ReservedEmail != "" && subtle.ConstantTimeCompare([]byte(email), []byte(p.ReservedEmail)) == 1 {
		return Identity{}, false, nil
	}
	u, found, err := p.Lookup(ctx, email)
	if err != nil {
		return Identity{}, false, err
	}
	if !found {
		_, _ = VerifyPassword(password, dummyHash())
		return Identity{}, false, nil
	}
	ok, err := VerifyPassword(password, u.PasswordHash)
	if err != nil || !ok {
		return Identity{}, false, nil
	}
	return Identity{
		UserID: u.ID, Email: u.Email, Name: u.Name, Role: u.Role,
		MustChangePassword: u.MustChangePassword,
	}, true, nil
}

package auth

import (
	"context"
	"errors"
	"testing"

	"github.com/sangam/sangam/backend/internal/ulid"
)

func TestEnvAdminProvider(t *testing.T) {
	p := &EnvAdminProvider{Email: "admin@example.com", Password: "s3cret-pw"}

	t.Run("correct credentials match", func(t *testing.T) {
		id, ok, err := p.Authenticate(context.Background(), "admin@example.com", "s3cret-pw")
		if err != nil || !ok {
			t.Fatalf("expected match, got ok=%v err=%v", ok, err)
		}
		if !id.IsAdminSession || id.Role != "admin" || id.Email != "admin@example.com" {
			t.Fatalf("unexpected identity: %+v", id)
		}
		if id.Name != "Admin" {
			t.Fatalf("expected default name Admin, got %q", id.Name)
		}
	})

	t.Run("wrong password does not match", func(t *testing.T) {
		if _, ok, _ := p.Authenticate(context.Background(), "admin@example.com", "nope"); ok {
			t.Fatal("expected no match on wrong password")
		}
	})

	t.Run("wrong email does not match", func(t *testing.T) {
		if _, ok, _ := p.Authenticate(context.Background(), "someone@example.com", "s3cret-pw"); ok {
			t.Fatal("expected no match on wrong email")
		}
	})

	t.Run("disabled when env empty", func(t *testing.T) {
		empty := &EnvAdminProvider{}
		if _, ok, _ := empty.Authenticate(context.Background(), "", ""); ok {
			t.Fatal("admin login must be disabled when env credentials are empty")
		}
	})
}

func TestLocalDBProvider(t *testing.T) {
	hash, err := HashPassword("user-password")
	if err != nil {
		t.Fatal(err)
	}
	uid := ulid.New()
	lookup := func(_ context.Context, email string) (DBUser, bool, error) {
		if email == "eng@example.com" {
			return DBUser{ID: uid, Email: email, PasswordHash: hash, Role: "engineer"}, true, nil
		}
		return DBUser{}, false, nil
	}

	t.Run("correct password matches", func(t *testing.T) {
		p := &LocalDBProvider{Lookup: lookup}
		id, ok, err := p.Authenticate(context.Background(), "eng@example.com", "user-password")
		if err != nil || !ok {
			t.Fatalf("expected match, got ok=%v err=%v", ok, err)
		}
		if id.IsAdminSession || id.Role != "engineer" || id.UserID != uid {
			t.Fatalf("unexpected identity: %+v", id)
		}
	})

	t.Run("wrong password does not match", func(t *testing.T) {
		p := &LocalDBProvider{Lookup: lookup}
		if _, ok, _ := p.Authenticate(context.Background(), "eng@example.com", "wrong"); ok {
			t.Fatal("expected no match on wrong password")
		}
	})

	t.Run("unknown user does not match", func(t *testing.T) {
		p := &LocalDBProvider{Lookup: lookup}
		if _, ok, err := p.Authenticate(context.Background(), "ghost@example.com", "whatever"); ok || err != nil {
			t.Fatalf("expected clean no-match for unknown user, ok=%v err=%v", ok, err)
		}
	})

	t.Run("reserved admin email is never authenticated", func(t *testing.T) {
		called := false
		p := &LocalDBProvider{
			ReservedEmail: "admin@example.com",
			Lookup: func(ctx context.Context, email string) (DBUser, bool, error) {
				called = true
				return lookup(ctx, email)
			},
		}
		if _, ok, _ := p.Authenticate(context.Background(), "admin@example.com", "user-password"); ok {
			t.Fatal("reserved admin email must not authenticate via the DB provider")
		}
		if called {
			t.Fatal("lookup must not run for the reserved admin email")
		}
	})

	t.Run("infrastructure error propagates", func(t *testing.T) {
		boom := errors.New("db down")
		p := &LocalDBProvider{Lookup: func(context.Context, string) (DBUser, bool, error) {
			return DBUser{}, false, boom
		}}
		if _, _, err := p.Authenticate(context.Background(), "eng@example.com", "x"); !errors.Is(err, boom) {
			t.Fatalf("expected infrastructure error to propagate, got %v", err)
		}
	})
}

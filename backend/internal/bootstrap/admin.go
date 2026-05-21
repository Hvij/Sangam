package bootstrap

import (
	"context"
	"log/slog"

	"github.com/sangam/sangam/backend/internal/auth"
	"github.com/sangam/sangam/backend/internal/config"
	"github.com/sangam/sangam/backend/internal/store"
	"github.com/sangam/sangam/backend/internal/ulid"
)

// syncDefaultAdmin ensures the bootstrap admin from .env exists and matches env credentials.
func syncDefaultAdmin(ctx context.Context, cfg config.Config, db *store.DB) error {
	email := cfg.BootstrapEmail
	password := cfg.BootstrapPassword
	if email == "" || password == "" {
		return nil
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}

	u, err := db.GetUserByEmail(ctx, email)
	if err == nil {
		if err := db.SyncBootstrapUser(ctx, u.ID, hash); err != nil {
			return err
		}
		slog.Info("default admin synced from env", "email", email)
		return nil
	}
	if !store.IsNotFound(err) {
		return err
	}

	n, err := db.CountUsers(ctx)
	if err != nil {
		return err
	}
	if n > 0 {
		return nil
	}

	newUser := store.User{
		ID: ulid.New(), Email: email, PasswordHash: hash,
		Name: "Admin", Role: "admin", MustChangePassword: false,
	}
	if err := db.CreateUser(ctx, newUser); err != nil {
		return err
	}
	slog.Info("default admin created from env", "email", email)
	return nil
}

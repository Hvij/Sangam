package bootstrap

import (
	"context"
	"log/slog"

	"github.com/sangam/sangam/backend/internal/config"
	"github.com/sangam/sangam/backend/internal/store"
)

// checkAdminIdentity validates the env-only admin identity (CLAUDE.md §2.1). The admin
// is never written to Postgres — not even as a hash. This logs the configured state and
// warns if a database user shadows the reserved admin email. Such a row can never be
// used to log in (LocalDBProvider refuses the reserved email), so we warn rather than
// delete user data on startup.
func checkAdminIdentity(ctx context.Context, cfg config.Config, db *store.DB) error {
	if cfg.BootstrapEmail == "" || cfg.BootstrapPassword == "" {
		slog.Warn("admin login disabled: set SANGAM_BOOTSTRAP_ADMIN_EMAIL and SANGAM_BOOTSTRAP_ADMIN_PASSWORD")
		return nil
	}
	if _, err := db.GetUserByEmail(ctx, cfg.BootstrapEmail); err == nil {
		slog.Warn("a database user shadows the env-admin email; it cannot be used to log in and should be removed",
			"email", cfg.BootstrapEmail)
	} else if !store.IsNotFound(err) {
		return err
	}
	slog.Info("env-admin login enabled", "email", cfg.BootstrapEmail)
	return nil
}

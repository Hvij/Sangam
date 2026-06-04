package bootstrap

import (
	"context"
	"log/slog"

	"github.com/sangam/sangam/backend/internal/ch"
	"github.com/sangam/sangam/backend/internal/config"
	"github.com/sangam/sangam/backend/internal/store"
)

// Run syncs the default admin from .env and reconnects to ClickHouse using credentials
// stored in the database. ClickHouse credentials are never read from environment; they
// must be configured through the in-app Settings page.
func Run(ctx context.Context, cfg config.Config, db *store.DB, chMgr *ch.Manager) error {
	if err := checkAdminIdentity(ctx, cfg, db); err != nil {
		return err
	}

	c, err := db.GetDefaultCluster(ctx)
	if store.IsNotFound(err) {
		c, err = db.GetClusterByName(ctx, "default")
	}
	if store.IsNotFound(err) {
		slog.Info("clickhouse not configured — admin must set credentials in Settings")
		return nil
	}
	if err != nil {
		return err
	}
	pw, err := chMgr.DecryptPassword(c.PasswordEncrypted)
	if err != nil {
		return err
	}
	client, err := ch.NewClient(ctx, ch.ClusterConfig{
		Host: c.Host, Port: c.Port, Database: c.Database,
		Username: c.Username, Password: pw, Secure: c.Secure,
	})
	if err != nil {
		slog.Warn("clickhouse connect on startup failed", "err", err)
		return nil
	}
	chMgr.SetClient(client)
	slog.Info("clickhouse connected", "host", c.Host)
	return nil
}

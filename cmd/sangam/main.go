// Command sangam runs the control plane.
//
//	sangam [flags]                         run the server
//	sangam [flags] reset-password <email>  print a new password for an account
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"
	"time"

	"github.com/Hvij/Sangam/internal/app"
	"github.com/Hvij/Sangam/internal/identity"
	"github.com/Hvij/Sangam/internal/platform/db"
	"github.com/Hvij/Sangam/internal/platform/secret"
)

// These three flags are the only settings outside the UI: they say where the
// settings themselves are kept.
var (
	addr    = flag.String("addr", ":8088", "address to listen on")
	dbURL   = flag.String("db", "postgres://sangam:sangam@localhost:5432/sangam", "Postgres connection URL")
	dataDir = flag.String("data", "./data", "directory for the master encryption key; back it up")
)

func main() {
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		slog.Error("sangam stopped", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	box, err := secret.LoadOrCreate(*dataDir)
	if err != nil {
		return err
	}
	pool, err := db.Open(ctx, *dbURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if flag.Arg(0) == "reset-password" {
		password, err := identity.ResetPassword(ctx, pool, flag.Arg(1))
		if err == nil {
			fmt.Println("New password:", password)
		}
		return err
	}

	a := app.New(pool, box, version())
	monitor := make(chan struct{})
	go func() {
		defer close(monitor)
		a.Run(ctx)
	}()

	server := &http.Server{Addr: *addr, Handler: a.Handler, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute}
	failed := make(chan error, 1)
	go func() { failed <- server.ListenAndServe() }()
	slog.Info("sangam is running", "addr", *addr, "version", version())

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	slog.Info("shutting down")
	stopCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(stopCtx); err != nil && !errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	<-monitor
	return nil
}

// release is set by the container build, which has no git history to read.
var release string

func version() string {
	if release != "" {
		return release
	}
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "dev"
	}
	for _, s := range info.Settings {
		if s.Key == "vcs.revision" {
			return s.Value[:min(len(s.Value), 12)]
		}
	}
	return "dev"
}

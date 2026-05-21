package main

import (
	"fmt"
	"os"

	"github.com/sangam/sangam/backend/internal/config"
	migratepkg "github.com/sangam/sangam/backend/internal/migrate"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "config: %v\n", err)
		os.Exit(1)
	}
	cmd := "up"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}
	var runErr error
	switch cmd {
	case "up":
		runErr = migratepkg.Up(cfg.DBURL, cfg.MigrationsPath)
	case "down":
		runErr = migratepkg.Down(cfg.DBURL, cfg.MigrationsPath)
	default:
		fmt.Fprintf(os.Stderr, "usage: migrate [up|down]\n")
		os.Exit(1)
	}
	if runErr != nil {
		fmt.Fprintf(os.Stderr, "migrate: %v\n", runErr)
		os.Exit(1)
	}
}

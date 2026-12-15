package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/wellora/wellora/services/api/internal/migrator"
)

func main() {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		slog.Error("DATABASE_URL is required")
		os.Exit(1)
	}

	command := "up"
	if len(os.Args) > 1 {
		command = os.Args[1]
	}

	var err error
	switch command {
	case "up":
		err = migrator.Up(databaseURL)
	case "status":
		err = migrator.Status(databaseURL)
	default:
		err = fmt.Errorf("unknown command %q (use up or status)", command)
	}

	if err != nil {
		slog.Error("migration failed", "error", err)
		os.Exit(1)
	}

	slog.Info("migrations complete", "command", command)
}

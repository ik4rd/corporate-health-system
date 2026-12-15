package main

import (
	"context"
	"encoding/json"
	"flag"
	"log/slog"
	"os"
	"time"

	"github.com/wellora/wellora/services/api/internal/importer"
	"github.com/wellora/wellora/services/api/internal/logging"
)

func main() {
	options := importer.Options{
		DatabaseURL:  os.Getenv("DATABASE_URL"),
		DemoPassword: os.Getenv("DEMO_PASSWORD"),
	}

	flag.StringVar(&options.Directory, "dir", "/seed/generated", "directory with generated CSV files")
	flag.BoolVar(&options.Calculate, "calculate", true, "calculate FINDRISC snapshots for imported surveys")
	flag.Parse()

	if options.DatabaseURL == "" {
		slog.Error("DATABASE_URL is required")
		os.Exit(1)
	}
	production := os.Getenv("APP_ENV") == "production"
	if options.DemoPassword == "" || (production && options.DemoPassword == "demo123") {
		slog.Error("set DEMO_PASSWORD before importing; the demo password is not allowed in production")
		os.Exit(1)
	}
	slog.SetDefault(logging.New(os.Getenv("LOG_LEVEL"), production))

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	report, err := importer.Run(ctx, options)
	if writeErr := json.NewEncoder(os.Stdout).Encode(report); writeErr != nil {
		slog.Error("cannot write import report", "error", writeErr)
		os.Exit(1)
	}
	if err != nil {
		slog.Error("import failed", "error", err)
		os.Exit(1)
	}
}

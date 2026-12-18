package main

import (
	"log/slog"
	"os"

	"github.com/JoseTobias/transactions-go/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("Failed to load configuration", "error", err)
		os.Exit(1)
	}

	slog.Info("Configuration loaded successfully",
		"port", cfg.AppPort,
		"db_host", cfg.DB.Host,
	)
}

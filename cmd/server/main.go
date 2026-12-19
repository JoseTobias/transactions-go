package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/JoseTobias/transactions-go/internal/config"
	"github.com/JoseTobias/transactions-go/internal/database"
)

func main() {
	if err := run(); err != nil {
		slog.Error("Application failed to start", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	db, err := database.Connect(ctx, cfg.DB)
	if err != nil {
		return err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer sqlDB.Close()

	slog.Info("Database connection established")

	if err := database.Migrate(db); err != nil {
		return err
	}

	slog.Info("Database migrations completed")

	return nil
}

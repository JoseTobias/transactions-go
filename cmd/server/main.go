package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/JoseTobias/transactions-go/internal/config"
	"github.com/JoseTobias/transactions-go/internal/database"
	accountHandler "github.com/JoseTobias/transactions-go/internal/handlers/account"
	transactionHandler "github.com/JoseTobias/transactions-go/internal/handlers/transaction"
	accountRepository "github.com/JoseTobias/transactions-go/internal/repositories/account"
	transactionRepository "github.com/JoseTobias/transactions-go/internal/repositories/transaction"
	"github.com/JoseTobias/transactions-go/internal/routes"
	accountService "github.com/JoseTobias/transactions-go/internal/services/account"
	transactionService "github.com/JoseTobias/transactions-go/internal/services/transaction"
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

	accountRepo := accountRepository.New(db)
	accountSvc := accountService.New(accountRepo)
	accountHdl := accountHandler.New(accountSvc)

	transactionRepo := transactionRepository.New(db)
	transactionSvc := transactionService.New(transactionRepo)
	transactionHdl := transactionHandler.New(transactionSvc)

	router := routes.New(accountHdl, transactionHdl)

	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.AppPort),
		Handler:           router,
		ReadTimeout:       10 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	slog.Info("HTTP server starting", "address", server.Addr)

	return server.ListenAndServe()
}

package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/JoseTobias/transactions-go/internal/config"
	"github.com/JoseTobias/transactions-go/internal/database"
	"github.com/JoseTobias/transactions-go/internal/routes"

	accountHandler "github.com/JoseTobias/transactions-go/internal/handlers/account"
	transactionHandler "github.com/JoseTobias/transactions-go/internal/handlers/transaction"
	accountRepository "github.com/JoseTobias/transactions-go/internal/repositories/account"
	transactionRepository "github.com/JoseTobias/transactions-go/internal/repositories/transaction"
	accountService "github.com/JoseTobias/transactions-go/internal/services/account"
	transactionService "github.com/JoseTobias/transactions-go/internal/services/transaction"
)

func main() {
	if err := run(); err != nil {
		slog.Error("Application failed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	dbCtx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)

	db, err := database.Connect(dbCtx, cfg.DB)
	cancel()

	if err != nil {
		return err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("get database connection pool: %w", err)
	}

	defer func() {
		if err := sqlDB.Close(); err != nil {
			slog.Error("Failed to close database", "error", err)
		}
	}()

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

	return startServer(server)
}

func startServer(server *http.Server) error {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	serverErrors := make(chan error, 1)

	go func() {
		slog.Info("HTTP server starting", "address", server.Addr)

		serverErrors <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("start HTTP server: %w", err)
		}

		return nil

	case <-ctx.Done():
		slog.Info("Shutdown signal received")
	}

	stop()

	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		15*time.Second,
	)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		_ = server.Close()

		return fmt.Errorf("shutdown HTTP server: %w", err)
	}

	slog.Info("HTTP server stopped gracefully")

	return nil
}

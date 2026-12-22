//go:build integration

package integration_test

import (
	"context"
	"net/url"
	"strconv"
	"testing"
	"time"

	"github.com/JoseTobias/transactions-go/internal/config"
	"github.com/JoseTobias/transactions-go/internal/database"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"gorm.io/gorm"
)

func setupDatabase(t *testing.T) *gorm.DB {
	t.Helper()

	ctx, cancel := context.WithTimeout(
		t.Context(),
		2*time.Minute,
	)
	defer cancel()

	const (
		dbName     = "transactions_test"
		dbUser     = "test"
		dbPassword = "test"
	)

	container, err := postgres.Run(
		ctx,
		"postgres:17-alpine",
		postgres.WithDatabase(dbName),
		postgres.WithUsername(dbUser),
		postgres.WithPassword(dbPassword),
		postgres.BasicWaitStrategies(),
	)

	testcontainers.CleanupContainer(t, container)

	if err != nil {
		t.Fatalf("failed to start postgres container: %v", err)
	}

	dsn, err := container.ConnectionString(ctx)
	if err != nil {
		t.Fatalf("failed to get connection string: %v", err)
	}

	parsedDSN, err := url.Parse(dsn)
	if err != nil {
		t.Fatalf("failed to parse connection string: %v", err)
	}

	port, err := strconv.Atoi(parsedDSN.Port())
	if err != nil {
		t.Fatalf("failed to parse postgres port: %v", err)
	}

	db, err := database.Connect(ctx, config.DatabaseConfig{
		Host:     parsedDSN.Hostname(),
		Port:     port,
		User:     dbUser,
		Password: dbPassword,
		Name:     dbName,
		SSLMode:  "disable",
	})
	if err != nil {
		t.Fatalf("failed to connect to database: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("failed to get connection pool: %v", err)
	}

	t.Cleanup(func() {
		if err := sqlDB.Close(); err != nil {
			t.Errorf("failed to close database: %v", err)
		}
	})

	if err := database.Migrate(db.WithContext(ctx)); err != nil {
		t.Fatalf("failed to run migrations: %v", err)
	}

	return db
}

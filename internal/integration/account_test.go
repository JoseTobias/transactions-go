//go:build integration

package integration_test

import (
	"errors"
	"sync"
	"testing"

	"github.com/JoseTobias/transactions-go/internal/domain"
	accountrepo "github.com/JoseTobias/transactions-go/internal/repositories/account"
)

func TestAccountRepository(t *testing.T) {
	db := setupDatabase(t)
	repository := accountrepo.New(db)

	t.Run("create and find account", func(t *testing.T) {
		ctx := t.Context()

		account, err := repository.Create(ctx, domain.Account{
			DocumentNumber: "00123456789",
		})
		if err != nil {
			t.Fatalf("failed to create account: %v", err)
		}

		if account == nil {
			t.Fatal("expected account, got nil")
		}

		if account.ID <= 0 {
			t.Errorf("expected positive ID, got %d", account.ID)
		}

		if account.CreatedAt.IsZero() {
			t.Error("expected created_at to be populated")
		}

		found, err := repository.FindByID(ctx, account.ID)
		if err != nil {
			t.Fatalf("failed to find account: %v", err)
		}

		if found == nil {
			t.Fatal("expected account, got nil")
		}

		if found.ID != account.ID {
			t.Errorf(
				"expected ID %d, got %d",
				account.ID,
				found.ID,
			)
		}

		if found.DocumentNumber != "00123456789" {
			t.Errorf(
				"unexpected document number: %q",
				found.DocumentNumber,
			)
		}

		if found.CreatedAt.IsZero() {
			t.Error("expected persisted created_at")
		}
	})

	t.Run("duplicate document", func(t *testing.T) {
		ctx := t.Context()

		input := domain.Account{
			DocumentNumber: "12345678901",
		}

		_, err := repository.Create(ctx, input)
		if err != nil {
			t.Fatalf("failed to create account: %v", err)
		}

		account, err := repository.Create(ctx, input)

		if !errors.Is(err, domain.ErrAccountAlreadyExists) {
			t.Fatalf(
				"expected account already exists, got %v",
				err,
			)
		}

		if account != nil {
			t.Errorf("expected nil account, got %+v", account)
		}
	})

	t.Run("account not found", func(t *testing.T) {
		account, err := repository.FindByID(
			t.Context(),
			999999,
		)

		if !errors.Is(err, domain.ErrAccountNotFound) {
			t.Fatalf("expected account not found, got %v", err)
		}

		if account != nil {
			t.Errorf("expected nil account, got %+v", account)
		}
	})

	t.Run("concurrent account creation", func(t *testing.T) {
		ctx := t.Context()

		const (
			workers        = 10
			documentNumber = "98765432100"
		)

		start := make(chan struct{})
		results := make(chan error, workers)

		var wg sync.WaitGroup

		for i := 0; i < workers; i++ {
			wg.Add(1)

			go func() {
				defer wg.Done()

				<-start

				_, err := repository.Create(ctx, domain.Account{
					DocumentNumber: documentNumber,
				})

				results <- err
			}()
		}

		close(start)

		wg.Wait()
		close(results)

		successes := 0
		duplicates := 0

		for err := range results {
			switch {
			case err == nil:
				successes++

			case errors.Is(err, domain.ErrAccountAlreadyExists):
				duplicates++

			default:
				t.Errorf("unexpected error: %v", err)
			}
		}

		if successes != 1 {
			t.Errorf("expected 1 success, got %d", successes)
		}

		if duplicates != workers-1 {
			t.Errorf(
				"expected %d duplicates, got %d",
				workers-1,
				duplicates,
			)
		}

		var count int64

		err := db.WithContext(ctx).
			Table("accounts").
			Where("document_number = ?", documentNumber).
			Count(&count).Error

		if err != nil {
			t.Fatalf("failed to count accounts: %v", err)
		}

		if count != 1 {
			t.Errorf("expected 1 persisted account, got %d", count)
		}
	})
}

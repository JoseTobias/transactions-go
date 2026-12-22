//go:build integration

package integration_test

import (
	"errors"
	"testing"
	"time"

	"github.com/JoseTobias/transactions-go/internal/domain"
	"github.com/JoseTobias/transactions-go/internal/models"
	accountrepo "github.com/JoseTobias/transactions-go/internal/repositories/account"
	transactionrepo "github.com/JoseTobias/transactions-go/internal/repositories/transaction"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

func TestTransactionRepository(t *testing.T) {
	db := setupDatabase(t)

	accountRepository := accountrepo.New(db)
	repository := transactionrepo.New(db)

	account, err := accountRepository.Create(
		t.Context(),
		domain.Account{
			DocumentNumber: "00111222333",
		},
	)
	if err != nil {
		t.Fatalf("failed to create account: %v", err)
	}

	if account == nil {
		t.Fatal("expected account, got nil")
	}

	tests := []struct {
		name            string
		operationTypeID domain.OperationType
		amount          domain.Money
		wantAmount      domain.Money
	}{
		{
			name:            "normal purchase",
			operationTypeID: 1,
			amount:          12345,
			wantAmount:      -12345,
		},
		{
			name:            "purchase with installments",
			operationTypeID: 2,
			amount:          12345,
			wantAmount:      -12345,
		},
		{
			name:            "withdrawal",
			operationTypeID: 3,
			amount:          12345,
			wantAmount:      -12345,
		},
		{
			name:            "credit voucher",
			operationTypeID: 4,
			amount:          12345,
			wantAmount:      12345,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := t.Context()

			input, err := domain.NewTransaction(
				account.ID,
				tt.operationTypeID,
				tt.amount,
			)
			if err != nil {
				t.Fatalf("failed to build transaction: %v", err)
			}

			transaction, err := repository.Create(ctx, input)
			if err != nil {
				t.Fatalf("failed to create transaction: %v", err)
			}

			if transaction == nil {
				t.Fatal("expected transaction, got nil")
			}

			if transaction.ID <= 0 {
				t.Errorf(
					"expected positive ID, got %d",
					transaction.ID,
				)
			}

			if transaction.AccountID != account.ID {
				t.Errorf(
					"expected account ID %d, got %d",
					account.ID,
					transaction.AccountID,
				)
			}

			if transaction.OperationTypeID != tt.operationTypeID {
				t.Errorf(
					"expected operation type %d, got %d",
					tt.operationTypeID,
					transaction.OperationTypeID,
				)
			}

			if transaction.Amount != tt.wantAmount {
				t.Errorf(
					"expected amount %d, got %d",
					tt.wantAmount,
					transaction.Amount,
				)
			}

			if transaction.EventDate.IsZero() {
				t.Error("expected event date to be populated")
			}

			var stored models.Transaction

			err = db.WithContext(ctx).
				First(&stored, transaction.ID).Error

			if err != nil {
				t.Fatalf("failed to find persisted transaction: %v", err)
			}

			if stored.AccountID != account.ID {
				t.Errorf(
					"expected persisted account ID %d, got %d",
					account.ID,
					stored.AccountID,
				)
			}

			if stored.OperationTypeID != int16(tt.operationTypeID) {
				t.Errorf(
					"expected persisted operation type %d, got %d",
					tt.operationTypeID,
					stored.OperationTypeID,
				)
			}

			if stored.AmountCents != int64(tt.wantAmount) {
				t.Errorf(
					"expected persisted amount %d, got %d",
					tt.wantAmount,
					stored.AmountCents,
				)
			}

			if stored.EventDate.IsZero() {
				t.Error("expected persisted event date")
			}
		})
	}

	t.Run("account not found", func(t *testing.T) {
		ctx := t.Context()

		input, err := domain.NewTransaction(
			999999,
			1,
			12345,
		)
		if err != nil {
			t.Fatalf("failed to build transaction: %v", err)
		}

		transaction, err := repository.Create(ctx, input)

		if !errors.Is(err, domain.ErrAccountNotFound) {
			t.Fatalf(
				"expected account not found, got %v",
				err,
			)
		}

		if transaction != nil {
			t.Errorf(
				"expected nil transaction, got %+v",
				transaction,
			)
		}
	})

	t.Run("database constraints", func(t *testing.T) {
		testTransactionConstraints(t, db, account.ID)
	})
}

func testTransactionConstraints(
	t *testing.T,
	db *gorm.DB,
	accountID int64,
) {
	t.Helper()

	tests := []struct {
		name            string
		operationTypeID int16
		amountCents     int64
	}{
		{
			name:            "positive normal purchase",
			operationTypeID: 1,
			amountCents:     100,
		},
		{
			name:            "positive purchase with installments",
			operationTypeID: 2,
			amountCents:     100,
		},
		{
			name:            "positive withdrawal",
			operationTypeID: 3,
			amountCents:     100,
		},
		{
			name:            "negative credit voucher",
			operationTypeID: 4,
			amountCents:     -100,
		},
		{
			name:            "invalid operation type",
			operationTypeID: 5,
			amountCents:     100,
		},
		{
			name:            "zero amount",
			operationTypeID: 1,
			amountCents:     0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := t.Context()

			countBefore := countTransactions(t, db, accountID)

			transaction := models.Transaction{
				AccountID:       accountID,
				OperationTypeID: tt.operationTypeID,
				AmountCents:     tt.amountCents,
				EventDate:       time.Now().UTC(),
			}

			err := db.WithContext(ctx).
				Omit("Account").
				Create(&transaction).Error

			if err == nil {
				t.Fatal("expected check constraint violation")
			}

			var pgErr *pgconn.PgError

			if !errors.Is(err, gorm.ErrCheckConstraintViolated) &&
				(!errors.As(err, &pgErr) || pgErr.Code != "23514") {
				t.Fatalf(
					"expected check constraint violation, got %v",
					err,
				)
			}

			countAfter := countTransactions(t, db, accountID)

			if countAfter != countBefore {
				t.Errorf(
					"expected %d transactions, got %d",
					countBefore,
					countAfter,
				)
			}
		})
	}
}

func countTransactions(
	t *testing.T,
	db *gorm.DB,
	accountID int64,
) int64 {
	t.Helper()

	var count int64

	err := db.WithContext(t.Context()).
		Model(&models.Transaction{}).
		Where("account_id = ?", accountID).
		Count(&count).Error

	if err != nil {
		t.Fatalf("failed to count transactions: %v", err)
	}

	return count
}

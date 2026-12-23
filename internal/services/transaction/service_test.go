package transaction

import (
	"context"
	"errors"
	"testing"

	"github.com/JoseTobias/transactions-go/internal/domain"
)

type mockRepository struct {
	createCalls int

	createFn func(
		context.Context,
		domain.Transaction,
	) (*domain.Transaction, error)
}

func (m *mockRepository) Create(
	ctx context.Context,
	transaction domain.Transaction,
) (*domain.Transaction, error) {
	m.createCalls++

	return m.createFn(ctx, transaction)
}

func TestService_Create(t *testing.T) {
	errDatabaseUnavailable := errors.New("database unavailable")

	tests := []struct {
		name            string
		accountID       int64
		operationType   domain.OperationType
		amount          string
		repositoryError error
		wantError       error
		wantAmount      domain.Money
		wantCreateCalls int
	}{
		{
			name:            "normal purchase",
			accountID:       1,
			operationType:   domain.NormalPurchase,
			amount:          "123.45",
			wantAmount:      -12345,
			wantCreateCalls: 1,
		},
		{
			name:            "purchase with installments",
			accountID:       1,
			operationType:   domain.PurchaseWithInstallments,
			amount:          "123.45",
			wantAmount:      -12345,
			wantCreateCalls: 1,
		},
		{
			name:            "withdrawal",
			accountID:       1,
			operationType:   domain.Withdrawal,
			amount:          "123.45",
			wantAmount:      -12345,
			wantCreateCalls: 1,
		},
		{
			name:            "credit voucher",
			accountID:       1,
			operationType:   domain.CreditVoucher,
			amount:          "123.45",
			wantAmount:      12345,
			wantCreateCalls: 1,
		},
		{
			name:            "invalid amount",
			accountID:       1,
			operationType:   domain.NormalPurchase,
			amount:          "0",
			wantError:       domain.ErrInvalidAmount,
			wantCreateCalls: 0,
		},
		{
			name:            "invalid account ID",
			accountID:       0,
			operationType:   domain.NormalPurchase,
			amount:          "1",
			wantError:       domain.ErrInvalidAccountID,
			wantCreateCalls: 0,
		},
		{
			name:            "invalid operation type",
			accountID:       1,
			operationType:   9,
			amount:          "1",
			wantError:       domain.ErrInvalidOperationType,
			wantCreateCalls: 0,
		},
		{
			name:            "account not found",
			accountID:       1,
			operationType:   domain.NormalPurchase,
			amount:          "1",
			repositoryError: domain.ErrAccountNotFound,
			wantError:       domain.ErrAccountNotFound,
			wantAmount:      -100,
			wantCreateCalls: 1,
		},
		{
			name:            "unexpected repository error",
			accountID:       1,
			operationType:   domain.NormalPurchase,
			amount:          "1",
			repositoryError: errDatabaseUnavailable,
			wantError:       errDatabaseUnavailable,
			wantAmount:      -100,
			wantCreateCalls: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := t.Context()
			var want domain.Transaction

			repository := &mockRepository{
				createFn: func(
					gotCtx context.Context,
					transaction domain.Transaction,
				) (*domain.Transaction, error) {
					if gotCtx != ctx {
						t.Error("expected service context to be passed to repository")
					}

					if transaction.AccountID != tt.accountID {
						t.Errorf(
							"expected account ID %d, got %d",
							tt.accountID,
							transaction.AccountID,
						)
					}

					if transaction.OperationTypeID != tt.operationType {
						t.Errorf(
							"expected operation type %d, got %d",
							tt.operationType,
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

					if tt.repositoryError != nil {
						return nil, tt.repositoryError
					}

					transaction.ID = 42
					want = transaction

					return &transaction, nil
				},
			}

			service := New(repository)

			transaction, err := service.Create(
				ctx,
				tt.accountID,
				tt.operationType,
				tt.amount,
			)

			if repository.createCalls != tt.wantCreateCalls {
				t.Errorf(
					"expected %d Create calls, got %d",
					tt.wantCreateCalls,
					repository.createCalls,
				)
			}

			if !errors.Is(err, tt.wantError) {
				t.Fatalf(
					"expected error %v, got %v",
					tt.wantError,
					err,
				)
			}

			if tt.wantError != nil {
				if transaction != nil {
					t.Errorf("expected nil transaction, got %+v", transaction)
				}

				return
			}

			if transaction == nil {
				t.Fatal("expected transaction, got nil")
			}

			if transaction.ID != want.ID {
				t.Errorf(
					"expected transaction ID %d, got %d",
					want.ID,
					transaction.ID,
				)
			}

			if transaction.AccountID != want.AccountID {
				t.Errorf(
					"expected account ID %d, got %d",
					want.AccountID,
					transaction.AccountID,
				)
			}

			if transaction.OperationTypeID != want.OperationTypeID {
				t.Errorf(
					"expected operation type %d, got %d",
					want.OperationTypeID,
					transaction.OperationTypeID,
				)
			}

			if transaction.Amount != want.Amount {
				t.Errorf(
					"expected amount %d, got %d",
					want.Amount,
					transaction.Amount,
				)
			}

			if !transaction.EventDate.Equal(want.EventDate) {
				t.Errorf(
					"expected event date %v, got %v",
					want.EventDate,
					transaction.EventDate,
				)
			}
		})
	}
}

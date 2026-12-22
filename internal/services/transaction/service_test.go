package transaction

import (
	"context"
	"errors"
	"testing"

	"github.com/JoseTobias/transactions-go/internal/domain"
)

type mockRepository struct {
	create func(context.Context, domain.Transaction) (*domain.Transaction, error)
}

func (m mockRepository) Create(ctx context.Context, tx domain.Transaction) (*domain.Transaction, error) {
	return m.create(ctx, tx)
}

func TestServiceCreate(t *testing.T) {
	unavailable := errors.New("database unavailable")
	for _, tc := range []struct {
		name      string
		account   int64
		operation domain.OperationType
		amount    string
		repoErr   error
		wantErr   error
		called    bool
	}{
		{"purchase", 1, 1, "123.45", nil, nil, true},
		{"credit", 1, 4, "123.45", nil, nil, true},
		{"invalid amount", 1, 1, "0", nil, domain.ErrInvalidAmount, false},
		{"invalid account", 0, 1, "1", nil, domain.ErrInvalidAccountID, false},
		{"invalid operation", 1, 9, "1", nil, domain.ErrInvalidOperationType, false},
		{"repository failure", 1, 1, "1", unavailable, unavailable, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			called := false
			repo := mockRepository{create: func(gotCtx context.Context, tx domain.Transaction) (*domain.Transaction, error) {
				called = true
				if gotCtx != ctx {
					t.Error("context was not propagated")
				}
				if tx.AccountID != tc.account || tx.OperationTypeID != tc.operation || tx.EventDate.IsZero() {
					t.Errorf("unexpected transaction: %+v", tx)
				}
				if tc.amount == "123.45" {
					want := domain.Money(-12345)
					if tc.operation == 4 {
						want = 12345
					}
					if tx.Amount != want {
						t.Errorf("amount: got %d want %d", tx.Amount, want)
					}
				}
				if tc.repoErr != nil {
					return nil, tc.repoErr
				}
				return &tx, nil
			}}
			got, err := New(repo).Create(ctx, tc.account, tc.operation, tc.amount)
			if !errors.Is(err, tc.wantErr) || called != tc.called {
				t.Fatalf("error %v, called %v", err, called)
			}
			if (got == nil) != (tc.wantErr != nil) {
				t.Errorf("unexpected result: %+v", got)
			}
		})
	}
}

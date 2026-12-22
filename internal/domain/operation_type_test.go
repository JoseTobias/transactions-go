package domain

import (
	"errors"
	"math"
	"testing"
)

func TestOperationType_ApplySign(t *testing.T) {
	tests := []struct {
		name          string
		operationType OperationType
		amount        Money
		want          Money
		wantError     error
	}{
		{
			name:          "normal purchase",
			operationType: NormalPurchase,
			amount:        10000,
			want:          -10000,
		},
		{
			name:          "purchase with installments",
			operationType: PurchaseWithInstallments,
			amount:        10000,
			want:          -10000,
		},
		{
			name:          "withdrawal",
			operationType: Withdrawal,
			amount:        10000,
			want:          -10000,
		},
		{
			name:          "credit voucher",
			operationType: CreditVoucher,
			amount:        10000,
			want:          10000,
		},
		{
			name:          "single cent purchase",
			operationType: NormalPurchase,
			amount:        1,
			want:          -1,
		},
		{
			name:          "maximum purchase amount",
			operationType: NormalPurchase,
			amount:        math.MaxInt64,
			want:          -math.MaxInt64,
		},
		{
			name:          "maximum credit amount",
			operationType: CreditVoucher,
			amount:        math.MaxInt64,
			want:          math.MaxInt64,
		},
		{
			name:          "zero amount",
			operationType: NormalPurchase,
			amount:        0,
			wantError:     ErrInvalidAmount,
		},
		{
			name:          "negative amount",
			operationType: CreditVoucher,
			amount:        -100,
			wantError:     ErrInvalidAmount,
		},
		{
			name:          "minimum int64",
			operationType: NormalPurchase,
			amount:        math.MinInt64,
			wantError:     ErrInvalidAmount,
		},
		{
			name:          "invalid operation type",
			operationType: 99,
			amount:        100,
			wantError:     ErrInvalidOperationType,
		},
		{
			name:          "zero operation type",
			operationType: 0,
			amount:        100,
			wantError:     ErrInvalidOperationType,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			amount, err := tt.operationType.ApplySign(tt.amount)

			if !errors.Is(err, tt.wantError) {
				t.Fatalf(
					"expected error %v, got %v",
					tt.wantError,
					err,
				)
			}

			if amount != tt.want {
				t.Errorf(
					"expected amount %d, got %d",
					tt.want,
					amount,
				)
			}
		})
	}
}

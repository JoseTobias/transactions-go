package transaction

import (
	"context"

	"github.com/JoseTobias/transactions-go/internal/domain"
)

type Repository interface {
	Create(
		ctx context.Context,
		transaction domain.Transaction,
	) (*domain.Transaction, error)
}

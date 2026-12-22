package transaction

import (
	"context"

	"github.com/JoseTobias/transactions-go/internal/domain"
)

type Service interface {
	Create(
		ctx context.Context,
		accountID int64,
		operationType domain.OperationType,
		amount string,
	) (*domain.Transaction, error)
}

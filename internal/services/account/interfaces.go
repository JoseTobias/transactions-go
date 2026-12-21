package account

import (
	"context"

	"github.com/JoseTobias/transactions-go/internal/domain"
)

type Repository interface {
	Create(ctx context.Context, account domain.Account) (*domain.Account, error)
	FindByID(ctx context.Context, id int64) (*domain.Account, error)
}

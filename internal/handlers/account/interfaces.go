package account

import (
	"context"

	"github.com/JoseTobias/transactions-go/internal/domain"
)

type Service interface {
	Create(ctx context.Context, documentNumber string) (*domain.Account, error)
	FindByID(ctx context.Context, id int64) (*domain.Account, error)
}

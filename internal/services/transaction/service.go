package transaction

import (
	"context"

	"github.com/JoseTobias/transactions-go/internal/domain"
)

type Service struct {
	repository Repository
}

func New(repository Repository) *Service {
	return &Service{
		repository: repository,
	}
}

func (s *Service) Create(
	ctx context.Context,
	accountID int64,
	operationType domain.OperationType,
	amount string,
) (*domain.Transaction, error) {
	money, err := domain.ParseMoney(amount)
	if err != nil {
		return nil, err
	}

	transaction, err := domain.NewTransaction(
		accountID,
		operationType,
		money,
	)
	if err != nil {
		return nil, err
	}

	return s.repository.Create(ctx, transaction)
}

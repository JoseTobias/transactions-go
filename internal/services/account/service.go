package account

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
	documentNumber string,
) (*domain.Account, error) {
	account, err := domain.NewAccount(documentNumber)
	if err != nil {
		return nil, err
	}

	return s.repository.Create(ctx, account)
}

func (s *Service) FindByID(
	ctx context.Context,
	id int64,
) (*domain.Account, error) {
	if id <= 0 {
		return nil, domain.ErrInvalidAccountID
	}

	return s.repository.FindByID(ctx, id)
}

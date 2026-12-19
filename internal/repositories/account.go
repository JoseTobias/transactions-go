package repositories

import (
	"context"
	"errors"
	"fmt"

	"github.com/JoseTobias/transactions-go/internal/domain"
	"github.com/JoseTobias/transactions-go/internal/models"
	"gorm.io/gorm"
)

type AccountRepository struct {
	db *gorm.DB
}

func NewAccountRepository(db *gorm.DB) *AccountRepository {
	return &AccountRepository{
		db: db,
	}
}

func (r *AccountRepository) Create(
	ctx context.Context,
	account domain.Account,
) (*domain.Account, error) {
	model := models.Account{
		DocumentNumber: account.DocumentNumber,
	}

	if err := r.db.WithContext(ctx).Create(&model).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, domain.ErrAccountAlreadyExists
		}

		return nil, fmt.Errorf("create account: %w", err)
	}

	return toAccountDomain(model), nil
}

func (r *AccountRepository) FindByID(
	ctx context.Context,
	id int64,
) (*domain.Account, error) {
	var model models.Account

	if err := r.db.WithContext(ctx).First(&model, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrAccountNotFound
		}

		return nil, fmt.Errorf("find account by ID: %w", err)
	}

	return toAccountDomain(model), nil
}

func toAccountDomain(model models.Account) *domain.Account {
	return &domain.Account{
		ID:             model.ID,
		DocumentNumber: model.DocumentNumber,
		CreatedAt:      model.CreatedAt,
	}
}

package transaction

import (
	"context"
	"errors"
	"fmt"

	"github.com/JoseTobias/transactions-go/internal/domain"
	"github.com/JoseTobias/transactions-go/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) Create(
	ctx context.Context,
	transaction domain.Transaction,
) (*domain.Transaction, error) {
	model := models.Transaction{
		AccountID:       transaction.AccountID,
		OperationTypeID: int16(transaction.OperationTypeID),
		AmountCents:     int64(transaction.Amount),
		EventDate:       transaction.EventDate,
	}

	result := r.db.
		WithContext(ctx).
		Omit(clause.Associations).
		Create(&model)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrForeignKeyViolated) {
			return nil, domain.ErrAccountNotFound
		}

		return nil, fmt.Errorf("create transaction: %w", result.Error)
	}

	return toTransactionDomain(model), nil
}

func toTransactionDomain(model models.Transaction) *domain.Transaction {
	return &domain.Transaction{
		ID:              model.ID,
		AccountID:       model.AccountID,
		OperationTypeID: domain.OperationType(model.OperationTypeID),
		Amount:          domain.Money(model.AmountCents),
		EventDate:       model.EventDate,
	}
}

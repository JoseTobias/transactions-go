package database

import (
	"fmt"

	"github.com/JoseTobias/transactions-go/internal/models"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&models.Account{},
		&models.Transaction{},
	); err != nil {
		return fmt.Errorf("migrate database: %w", err)
	}

	return nil
}

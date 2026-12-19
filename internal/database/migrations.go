package database

import (
	"fmt"

	"github.com/JoseTobias/transactions-go/internal/models"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	err := db.AutoMigrate(&models.Account{})
	if err != nil {
		return fmt.Errorf("Error with migrations: %w", err)
	}
	return nil
}

package models

import "time"

type Account struct {
	ID             int64     `gorm:"primaryKey;autoIncrement"`
	DocumentNumber string    `gorm:"unique;not null"`
	CreatedAt      time.Time `gorm:"not null;autoCreateTime"`
}

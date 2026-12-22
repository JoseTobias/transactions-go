package models

import "time"

type Transaction struct {
	ID              int64     `gorm:"primaryKey;autoIncrement"`
	AccountID       int64     `gorm:"not null;index"`
	Account         Account   `gorm:"foreignKey:AccountID;constraint:OnUpdate:RESTRICT,OnDelete:RESTRICT"`
	OperationTypeID int16     `gorm:"type:smallint;not null;check:chk_operation_type,operation_type_id IN (1,2,3,4)"`
	AmountCents     int64     `gorm:"not null;check:chk_amount_sign,(operation_type_id IN (1,2,3) AND amount_cents < 0) OR (operation_type_id = 4 AND amount_cents > 0)"`
	EventDate       time.Time `gorm:"not null"`
}

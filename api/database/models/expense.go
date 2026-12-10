package models

import (
	"gorm.io/gorm"
)

type ExpenseType struct {
	gorm.Model
	// NOTE: GORM enables soft deletes, therefore, if an expense type is deleted, it cannot be recreated
	// This uniqueIndex makes it so that the unique constraint only applies to expense types that are not
	// deleted
	Name     string `gorm:"not null;uniqueIndex:idx_expense_types_name,where:deleted_at IS NULL"`
	Expenses []Expense
}

type Expense struct {
	gorm.Model
	Recipient     string `gorm:"not null;check:recipient_not_empty,trim(recipient) <> ''"`
	AmountPence   int64  `gorm:"not null;check:amount_pence > 0"`
	Description   string
	ExpenseTypeID uint `gorm:"not null"`
	ExpenseType   ExpenseType
}

package models

import (
	"gorm.io/gorm"
)

type IncomeType struct {
	gorm.Model
	// NOTE: GORM enables soft deletes, therefore, if an income type is deleted, it cannot be recreated
	// This uniqueIndex makes it so that the unique constraint only applies to income types that are not
	// deleted
	Name    string `gorm:"not null;uniqueIndex:idx_income_types_name,where:deleted_at IS NULL"`
	Incomes []Income
}

type Income struct {
	gorm.Model
	Source       string `gorm:"not null;check:source_not_empty,trim(source) <> ''"`
	AmountPence  int64  `gorm:"not null;check:amount_pence > 0"`
	Description  string
	IncomeTypeID uint `gorm:"not null"`
	IncomeType   IncomeType
}

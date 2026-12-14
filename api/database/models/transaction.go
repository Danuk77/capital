package models

import (
	"time"

	"gorm.io/gorm"
)

type Transaction struct {
	gorm.Model
	Kind         string `gorm:"type:text;not null;check:transaction_kind_valid,kind IN ('expense', 'income')"`
	AmountPence  int64  `gorm:"not null;check:amount_pence > 0"`
	Description  string
	CounterParty string    `gorm:"not null;check:counter_party_not_empty,trim(counter_party) <> ''"`
	Date         time.Time `gorm:"not null"`
	Tags         []*Tag `gorm:"many2many:transactions_tags;"`
}

type Tag struct {
	gorm.Model
	// NOTE: GORM enables soft deletes, therefore, if a tag is deleted, it cannot be recreated
	// This uniqueIndex makes it so that the unique constraint only applies to tags that are not
	// deleted
	Name         string `gorm:"not null;uniqueIndex:idx_tag_name,where:deleted_at IS NULL"`
	Transactions []*Transaction `gorm:"many2many:transactions_tags;"`
}

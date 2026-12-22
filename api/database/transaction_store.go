package database

import (
	"capital/database/models"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func GetTagsByIDs(tagIDs []uint, db *gorm.DB) ([]*models.Tag, error) {
	var tags []*models.Tag
	if len(tagIDs) == 0 {
		return tags, nil
	}

	err := db.Model(&models.Tag{}).Where("id IN ?", tagIDs).Find(&tags).Error
	return tags, err
}

func GetTransactions(db *gorm.DB, tagIDs []uint, startDate time.Time, endDate time.Time) ([]models.Transaction, error) {
	var transactions []models.Transaction
	query := db.Model(&models.Transaction{}).Preload("Tags")

	if len(tagIDs) > 0 {
		query = query.Where("id in (?)", db.Table("transactions_tags").Select("transaction_id").Where("tag_id in ?", tagIDs))
	}

	if !startDate.IsZero() {
		query = query.Where("date >= ?", startDate)
	}

	if !endDate.IsZero() {
		query = query.Where("date < ?", endDate.AddDate(0, 0, 1))
	}

	query = query.Order("date DESC")
	err := query.Find(&transactions).Error

	return transactions, err
}

func AddTransaction(transaction *models.Transaction, db *gorm.DB) error {
	return db.Omit("Tags.*").Create(transaction).Error
}

func GetTransactionByID(transactionID uint, db *gorm.DB) (models.Transaction, error) {
	var transaction models.Transaction
	err := db.Preload("Tags").First(&transaction, transactionID).Error

	return transaction, err
}

func AddTag(tag *models.Tag, db *gorm.DB) error {
	return db.Create(tag).Error
}

func GetTagByID(tagID uint, db *gorm.DB) (models.Tag, error) {
	var tag models.Tag
	err := db.First(&tag, tagID).Error
	return tag, err
}

func GetTags(db *gorm.DB) ([]models.Tag, error) {
	var tags []models.Tag
	err := db.Model(&models.Tag{}).Find(&tags).Error
	return tags, err
}

func RemoveTransaction(transactionID uint, db *gorm.DB) (int64, error) {
	// Selecting Tags also deletes the transaction's rows in the join table.
	result := db.Select("Tags").Delete(&models.Transaction{Model: gorm.Model{ID: transactionID}})

	err := result.Error
	rowsAffected := result.RowsAffected

	return rowsAffected, err
}

func UpdateTransaction(updatedTransactionValues *models.Transaction, db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		result := tx.Model(updatedTransactionValues).Select("*").Omit("ID", "CreatedAt", "DeletedAt", clause.Associations).Updates(updatedTransactionValues)
		if result.Error != nil {
			return result.Error
		}

		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}

		return tx.Model(updatedTransactionValues).Association("Tags").Replace(updatedTransactionValues.Tags)
	})
}

func UpdateTag(updatedTag *models.Tag, db *gorm.DB) error {
	result := db.Model(updatedTag).Updates(updatedTag)
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func DeleteTag(tag *models.Tag, db *gorm.DB) error {
	result := db.Select("Transactions").Delete(tag)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

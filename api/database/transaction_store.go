package database

import (
	"capital/database/models"
	"time"

	"gorm.io/gorm"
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

func AddTag(tag *models.Tag, db *gorm.DB) error {
	return db.Create(tag).Error
}

func GetTags(db *gorm.DB) ([]models.Tag, error) {
	var tags []models.Tag
	err := db.Model(&models.Tag{}).Find(&tags).Error
	return tags, err
}

func RemoveTransaction(transactionId uint, db *gorm.DB) (int64, error) {
	result := db.Delete(&models.Transaction{}, transactionId)

	err := result.Error
	rowsAffected := result.RowsAffected

	return rowsAffected, err
}

package handlers

import (
	"errors"
	"strings"
	"time"

	"capital/database/models"
)

type tagResponse struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

type transactionResponse struct {
	ID           uint          `json:"id"`
	Kind         string        `json:"kind"`
	CounterParty string        `json:"counter_party"`
	AmountPence  int64         `json:"amount_pence"`
	Description  string        `json:"description"`
	Date         time.Time     `json:"date"`
	Tags         []tagResponse `json:"tags"`
}

type createTransactionRequest struct {
	Kind         string    `json:"kind"          binding:"required,oneof=expense income"`
	CounterParty string    `json:"counter_party" binding:"required,max=200"`
	AmountPence  int64     `json:"amount_pence"  binding:"required,gt=0"`
	Description  string    `json:"description"   binding:"max=1000"`
	Date         time.Time `json:"date"          binding:"required"`
	TagIDs       []uint    `json:"tag_ids"       binding:"max=20,dive,gt=0"`
}

type listTransactionsRequestParams struct {
	TagIDs    []uint    `form:"tag_ids"    binding:"omitempty,max=20,dive,gt=0"`
	StartDate time.Time `form:"start_date" time_format:"2006-01-02" binding:"omitempty"`
	EndDate   time.Time `form:"end_date"   time_format:"2006-01-02" binding:"omitempty,gtefield=StartDate"`
}

type deleteTransactionsRequestParams struct {
	TransactionID uint `form:"transaction_id"`
}

type createTagRequest struct {
	Name string `json:"name" binding:"required,max=50"`
}

type listTagsResponse struct {
	Items []tagResponse `json:"items"`
}

func (r *createTransactionRequest) toTransaction(tags []*models.Tag) (models.Transaction, error) {
	counterParty := strings.TrimSpace(r.CounterParty)
	if counterParty == "" {
		return models.Transaction{}, errors.New("counter party cannot be empty")
	}

	return models.Transaction{
		Kind:         r.Kind,
		CounterParty: counterParty,
		AmountPence:  r.AmountPence,
		Description:  r.Description,
		Date:         r.Date,
		Tags:         tags,
	}, nil
}

func (r *createTagRequest) toTag() (*models.Tag, error) {
	name := strings.TrimSpace(r.Name)
	if name == "" {
		return nil, errors.New("tag name cannot be empty")
	}

	return &models.Tag{
		Name: name,
	}, nil
}

func toTransactionResponse(transaction *models.Transaction) transactionResponse {
	tags := make([]tagResponse, 0, len(transaction.Tags))
	for _, tag := range transaction.Tags {
		tags = append(tags, toTagResponse(tag))
	}

	return transactionResponse{
		ID:           transaction.ID,
		Kind:         transaction.Kind,
		CounterParty: transaction.CounterParty,
		AmountPence:  transaction.AmountPence,
		Description:  transaction.Description,
		Date:         transaction.Date,
		Tags:         tags,
	}
}

func toTagResponse(tag *models.Tag) tagResponse {
	return tagResponse{
		ID:   tag.ID,
		Name: tag.Name,
	}
}

func toListTagsResponse(tags []models.Tag) listTagsResponse {
	parsedTags := make([]tagResponse, 0, len(tags))
	for _, tagToParse := range tags {
		parsedTags = append(parsedTags, toTagResponse(&tagToParse))
	}

	return listTagsResponse{
		Items: parsedTags,
	}
}

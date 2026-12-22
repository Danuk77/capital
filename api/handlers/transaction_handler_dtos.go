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

type patchTransactionRequest struct {
	Kind         *string    `json:"kind"          binding:"omitnil,oneof=expense income"`
	CounterParty *string    `json:"counter_party" binding:"omitnil,max=200"`
	AmountPence  *int64     `json:"amount_pence"  binding:"omitnil,gt=0"`
	Description  *string    `json:"description"   binding:"omitnil,max=1000"`
	Date         *time.Time `json:"date"`
	TagIDs       *[]uint    `json:"tag_ids"       binding:"omitnil,max=20,dive,gt=0"`
}

type listTransactionsRequestParams struct {
	TagIDs    []uint    `form:"tag_ids"    binding:"omitempty,max=20,dive,gt=0"`
	StartDate time.Time `form:"start_date" time_format:"2006-01-02" binding:"omitempty"`
	EndDate   time.Time `form:"end_date"   time_format:"2006-01-02" binding:"omitempty,gtefield=StartDate"`
}

type transactionURIParams struct {
	ID uint `uri:"id" binding:"required,gt=0"`
}

type createTagRequest struct {
	Name string `json:"name" binding:"required,max=50"`
}

type patchTagURIParams struct {
	ID uint `uri:"id" binding:"required,gt=0"`
}

type patchTagRequest struct {
	Name string `json:"name" binding:"required,max=50"`
}

type deleteTagURIParams struct {
	ID uint `uri:"id" binding:"required,gt=0"`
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

func (r *patchTransactionRequest) applyTo(transaction *models.Transaction) error {
	if r.Kind == nil && r.CounterParty == nil && r.AmountPence == nil &&
		r.Description == nil && r.Date == nil && r.TagIDs == nil {
		return errors.New("no fields to update")
	}

	if r.Kind != nil {
		transaction.Kind = *r.Kind
	}
	if r.CounterParty != nil {
		counterParty := strings.TrimSpace(*r.CounterParty)
		if counterParty == "" {
			return errors.New("counter party cannot be empty")
		}
		transaction.CounterParty = counterParty
	}
	if r.AmountPence != nil {
		transaction.AmountPence = *r.AmountPence
	}
	if r.Description != nil {
		transaction.Description = *r.Description
	}
	if r.Date != nil {
		if r.Date.IsZero() {
			return errors.New("date cannot be empty")
		}
		transaction.Date = *r.Date
	}

	return nil
}

func (r *patchTagRequest) toTag(tagID uint) (*models.Tag, error) {
	name := strings.TrimSpace(r.Name)
	if name == "" {
		return nil, errors.New("tag name cannot be empty")
	}

	tag := &models.Tag{Name: name}
	tag.ID = tagID
	return tag, nil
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

func toTagResponses(tags []models.Tag) []tagResponse {
	responses := make([]tagResponse, 0, len(tags))
	for i := range tags {
		responses = append(responses, toTagResponse(&tags[i]))
	}

	return responses
}

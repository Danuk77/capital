package services

import (
	"errors"
	"net/http"
	"strings"

	"capital/database/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type expenseTypeResponse struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

type expenseResponse struct {
	ID          uint                `json:"id"`
	Recipient   string              `json:"recipient"`
	AmountPence int64               `json:"amount_pence"`
	Description string              `json:"description"`
	ExpenseType expenseTypeResponse `json:"expense_type"`
}

type createExpenseRequest struct {
	Recipient     string `json:"recipient"       binding:"required,max=200"`
	AmountPence   int64  `json:"amount_pence"    binding:"required,gt=0"`
	Description   string `json:"description"     binding:"max=1000"`
	ExpenseTypeID *uint  `json:"expense_type_id"`
}

func CreateTransactionServiceRoutes(router *gin.Engine, db *gorm.DB) {
	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "running",
		})
	})

	router.GET("/expenses", func(c *gin.Context) {
		var expenses []models.Expense
		err := db.Model(&models.Expense{}).Preload("ExpenseType").Find(&expenses).Error

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "internal server error",
			})
			return
		}

		expensesResponse := make([]expenseResponse, 0, len(expenses))
		for i := range expenses {
			expensesResponse = append(expensesResponse, toExpenseResponse(&expenses[i]))
		}

		c.JSON(http.StatusOK, gin.H{
			"expenses": expensesResponse,
		})
	})

	router.POST("/expense", func(c *gin.Context) {
		var request createExpenseRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}

		if strings.TrimSpace(request.Recipient) == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "recipient must not be empty",
			})
			return
		}

		var expenseType models.ExpenseType
		query := db.Model(&models.ExpenseType{})
		if request.ExpenseTypeID != nil {
			query = query.Where("id = ?", *request.ExpenseTypeID)
		}
		err := query.First(&expenseType).Error

		if errors.Is(err, gorm.ErrRecordNotFound) {
			if request.ExpenseTypeID != nil {
				c.JSON(http.StatusBadRequest, gin.H{
					"error": "expense type not found",
				})
			} else {
				c.JSON(http.StatusConflict, gin.H{
					"error": "expense type is not specified and there are no expense types to fall back to",
				})
			}
			return
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "internal server error",
			})
			return
		}

		expense := request.toExpense(expenseType.ID)
		if err := db.Create(&expense).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "could not create expense",
			})
			return
		}

		expense.ExpenseType = expenseType
		c.JSON(http.StatusCreated, toExpenseResponse(&expense))
	})
}

func (r *createExpenseRequest) toExpense(expenseTypeID uint) models.Expense {
	return models.Expense{
		Recipient:     r.Recipient,
		AmountPence:   r.AmountPence,
		Description:   r.Description,
		ExpenseTypeID: expenseTypeID,
	}
}

func toExpenseResponse(expense *models.Expense) expenseResponse {
	return expenseResponse{
		ID:          expense.ID,
		Recipient:   expense.Recipient,
		AmountPence: expense.AmountPence,
		Description: expense.Description,
		ExpenseType: toExpenseTypeResponse(&expense.ExpenseType),
	}
}

func toExpenseTypeResponse(expenseType *models.ExpenseType) expenseTypeResponse {
	return expenseTypeResponse{
		ID:   expenseType.ID,
		Name: expenseType.Name,
	}
}

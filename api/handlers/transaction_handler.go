package handlers

import (
	"errors"
	"net/http"
	"strings"

	"capital/database"
	"capital/database/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func CreateTransactionServiceRoutes(router *gin.Engine, db *gorm.DB) {
	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "running",
		})
	})

	router.GET("/transactions", func(c *gin.Context) {
		var params listTransactionsRequestParams
		if err := c.ShouldBindQuery(&params); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		transactions, err := database.GetTransactions(db, params.TagIDs, params.StartDate, params.EndDate)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "internal server error",
			})
			return
		}

		transactionsResponse := make([]transactionResponse, 0, len(transactions))
		for i := range transactions {
			transactionsResponse = append(transactionsResponse, toTransactionResponse(&transactions[i]))
		}

		c.JSON(http.StatusOK, gin.H{
			"transactions": transactionsResponse,
		})
	})

	router.POST("/transaction", func(c *gin.Context) {
		var request createTransactionRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}

		if strings.TrimSpace(request.CounterParty) == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "counter party must not be empty",
			})
			return
		}

		var tags []*models.Tag
		tags = make([]*models.Tag, 0, len(request.TagIDs))
		for i := range request.TagIDs {
			tag, err := database.GetTagByID(request.TagIDs[i], db)

			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{
					"error": "No tag exists with the specified tag id",
				})
				return
			}

			tags = append(tags, &tag)
		}

		transaction, err := request.toTransaction(tags)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
		}

		err = database.AddTransaction(&transaction, db)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "could not create transaction",
			})
			return
		}

		c.JSON(http.StatusCreated, toTransactionResponse(&transaction))
	})

	router.GET("/tags", func(c *gin.Context) {
		tags, err := database.GetTags(db)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "internal server error",
			})
			return
		}

		listTagsResponse := toListTagsResponse(tags)
		c.JSON(http.StatusOK, gin.H{
			"tags": listTagsResponse,
		})
	})

	router.POST("/tag", func(c *gin.Context) {
		var request createTagRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}

		tag, err := request.toTag()

		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}

		if err := database.AddTag(tag, db); err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				c.JSON(http.StatusConflict, gin.H{
					"error": "tag already exists",
				})
			}
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "could not create tag",
			})
			return
		}

		c.JSON(http.StatusCreated, toTagResponse(tag))
	})

	router.DELETE("/transaction", func(c *gin.Context) {
		var params deleteTransactionsRequestParams
		if err := c.ShouldBindQuery(&params); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		rowsAffected, err := database.RemoveTransaction(params.TransactionID, db)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Internal server error",
			})
		}

		if rowsAffected == 0 {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "No transaction with the specified id exists",
			})
		}

		c.Status(http.StatusNoContent)
	})
}

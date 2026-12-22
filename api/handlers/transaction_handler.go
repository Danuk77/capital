package handlers

import (
	"errors"
	"net/http"
	"slices"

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
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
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

	router.POST("/transactions", func(c *gin.Context) {
		var request createTransactionRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		tagIDs := slices.Compact(slices.Sorted(slices.Values(request.TagIDs)))

		tags, err := database.GetTagsByIDs(tagIDs, db)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}
		if len(tags) != len(tagIDs) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "one or more tags do not exist"})
			return
		}

		transaction, err := request.toTransaction(tags)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if err := database.AddTransaction(&transaction, db); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create transaction"})
			return
		}

		c.JSON(http.StatusCreated, toTransactionResponse(&transaction))
	})

	router.PATCH("/transactions/:id", func(c *gin.Context) {
		var params transactionURIParams
		if err := c.ShouldBindUri(&params); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid transaction id"})
			return
		}

		var request patchTransactionRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		transaction, err := database.GetTransactionByID(params.ID, db)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"error": "transaction not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}

		if err := request.applyTo(&transaction); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if request.TagIDs != nil {
			tagIDs := slices.Compact(slices.Sorted(slices.Values(*request.TagIDs)))

			tags, err := database.GetTagsByIDs(tagIDs, db)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
				return
			}
			if len(tags) != len(tagIDs) {
				c.JSON(http.StatusBadRequest, gin.H{"error": "one or more tags do not exist"})
				return
			}

			transaction.Tags = tags
		}

		if err := database.UpdateTransaction(&transaction, db); err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"error": "transaction not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not update transaction"})
			return
		}

		c.JSON(http.StatusOK, toTransactionResponse(&transaction))
	})

	router.DELETE("/transactions/:id", func(c *gin.Context) {
		var params transactionURIParams
		if err := c.ShouldBindUri(&params); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid transaction id"})
			return
		}

		rowsAffected, err := database.RemoveTransaction(params.ID, db)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}
		if rowsAffected == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "transaction not found"})
			return
		}

		c.Status(http.StatusNoContent)
	})

	router.GET("/tags", func(c *gin.Context) {
		tags, err := database.GetTags(db)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"tags": toTagResponses(tags),
		})
	})

	router.POST("/tags", func(c *gin.Context) {
		var request createTagRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		tag, err := request.toTag()
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if err := database.AddTag(tag, db); err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				c.JSON(http.StatusConflict, gin.H{"error": "tag already exists"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create tag"})
			return
		}

		c.JSON(http.StatusCreated, toTagResponse(tag))
	})

	router.PATCH("/tags/:id", func(c *gin.Context) {
		var params patchTagURIParams
		if err := c.ShouldBindUri(&params); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid tag id"})
			return
		}
		var request patchTagRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		tag, err := request.toTag(params.ID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if err := database.UpdateTag(tag, db); err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"error": "tag not found"})
				return
			}
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				c.JSON(http.StatusConflict, gin.H{"error": "tag already exists"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}

		c.JSON(http.StatusOK, toTagResponse(tag))
	})

	router.DELETE("/tags/:id", func(c *gin.Context) {
		var params deleteTagURIParams
		if err := c.ShouldBindUri(&params); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid tag id"})
			return
		}

		err := database.DeleteTag(&models.Tag{Model: gorm.Model{ID: params.ID}}, db)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"error": "tag not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}

		c.Status(http.StatusNoContent)
	})
}

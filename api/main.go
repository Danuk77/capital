package main

import (
	"fmt"
	"log"
	"net/http"

	"capital/config"
	"capital/database"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load("../.env")

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatal(err)
	}

	_ = db

	router := gin.Default()
	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Hello",
		})
	})
	err = router.Run(fmt.Sprintf(":%d", cfg.APIPort))

	if err != nil {
		log.Fatal(err)
	}
}

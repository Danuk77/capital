package main

import (
	"fmt"
	"log"

	"capital/config"
	"capital/database"
	"capital/services"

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

	router := gin.Default()
	services.CreateTransactionServiceRoutes(router, db)

	err = router.Run(fmt.Sprintf(":%d", cfg.APIPort))

	if err != nil {
		log.Fatal(err)
	}
}

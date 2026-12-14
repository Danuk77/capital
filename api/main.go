package main

import (
	"fmt"
	"log"

	"capital/config"
	"capital/database"
	"capital/handlers"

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
	handlers.CreateTransactionServiceRoutes(router, db)

	err = router.Run(fmt.Sprintf(":%d", cfg.APIPort))

	if err != nil {
		log.Fatal(err)
	}
}

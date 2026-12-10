// Command migrate creates or updates the database tables from the GORM models.
//
// Run from the api/ directory:
//
//	go run ./cmd/migrate
package main

import (
	"log"

	"capital/config"
	"capital/database"
	"capital/database/models"

	"github.com/joho/godotenv"
)

func main() {
	// Relative to the working directory, i.e. api/ when run as shown above.
	_ = godotenv.Load("../.env")

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatal(err)
	}

	err = db.AutoMigrate(
		&models.ExpenseType{},
		&models.Expense{},
		&models.IncomeType{},
		&models.Income{},
	)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("migrations applied")
}

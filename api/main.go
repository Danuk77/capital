package main

import "github.com/joho/godotenv"
import "fmt"
import "log"

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	_ = godotenv.Load("../.env")
	config, err := Load()

	if err != nil {
		log.Fatal(err)
	}

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%d sslmode=disable TimeZone=Europe/London",
		config.DBHost,
		config.DBUser,
		config.DBPassword,
		config.DBName,
		config.DBPort)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	_ = db

	if err != nil {
		log.Fatal(err)
	}
}

package database

import (
	"log"
	"os"

	"weather-api/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	dsn := os.Getenv("DATABASE_URL")

	if dsn == "" {
		log.Fatal("DATABASE_URL is empty")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	DB = db

	// Auto create table
	err = DB.AutoMigrate(&models.Weather{}, &models.User{})
	if err != nil {
		log.Fatal("Migration failed")
	}

	log.Println("Connected & Migrated Successfully 🚀")
}

package database

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"agnos-backend/models"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {

	err := godotenv.Load(".env")

	if err != nil {
		err = godotenv.Load(filepath.Join("..", ".env"))
	}

	if err != nil {
		log.Fatal("Error loading .env file")
	}

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_PORT"),
	)

	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Cannot connect database")
	}

	fmt.Println("Connected PostgreSQL")

	err = DB.AutoMigrate(
		&models.Staff{},
		&models.Patient{},
	)

	if err != nil {
		log.Fatal("Migration Failed")
	}

	fmt.Println("Migration Success")
}
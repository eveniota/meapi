package database

import (
	"log"
	"meapi/server/models"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL environment variable is not set")
	}

	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to PostgreSQL: %v", err)
	}

	log.Println("[database] PostgreSQL connected successfully")

	err = DB.AutoMigrate(
		&models.WellbeingLog{},
		&models.Todo{},
		&models.Habitlog{},
	)

	if err != nil {
		log.Fatalf("Failed to migrate database tables: %v, err")
	}

	log.Println("[database] Tables migrated successfully")
}

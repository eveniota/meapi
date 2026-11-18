package database

import (
	"log"

	"meapi/server/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
	var err error

	dsn := "meapi.db?_journal_mode=WAL&_busy_timeout=5000"
	DB, err = gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to SQLite: %v", err)
	}

	log.Println("[database] SQLite connected successfully")

	err = DB.AutoMigrate(
		&models.WellbeingLog{},
		&models.Todo{},
		&models.HabitLog{},
	)
	if err != nil {
		log.Fatalf("Failed to migrate database tables: %v", err)
	}

	log.Println("[database] Tables migrated successfully")
}

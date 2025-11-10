package database

import (
	"log"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

// Initialize sets up the database connection and runs migrations
func Initialize(dbPath string) error {
	var err error

	// Open SQLite database
	DB, err = gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return err
	}

	log.Println("Database connected successfully")

	// Auto-migrate models
	if err := AutoMigrate(); err != nil {
		return err
	}

	return nil
}

// AutoMigrate runs database migrations for all models
func AutoMigrate() error {
	log.Println("Running database migrations...")

	// Add your models here for auto-migration
	err := DB.AutoMigrate(
		&User{},
		// Add more models here as you create them
	)

	if err != nil {
		return err
	}

	log.Println("Database migrations completed")
	return nil
}

// GetDB returns the database instance
func GetDB() *gorm.DB {
	return DB
}

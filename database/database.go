package database

import (
	"log"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

// Initialize sets up the database connection
// NOTE: Migrations are now managed via the golang-migrate CLI
// Run migrations before starting the app: migrate -path database/migrations -database "sqlite3://torcava.db" up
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

	return nil
}

// AutoMigrate runs database migrations for all models
// NOTE: This is now deprecated in favor of versioned SQL migrations in database/migrations/
// Keeping this for reference only - do not use in production
func AutoMigrate() error {
	log.Println("Running database migrations...")

	// Add your models here for auto-migration
	err := DB.AutoMigrate(
		&User{},
		&Event{},
		&Order{},
		&OrderItem{},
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

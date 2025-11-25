package database

import (
	"crypto/rand"
	"errors"
	"log"
	"math/big"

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

// GenerateUniqueTicketNumber generates a unique 4-digit ticket number
// Checks database for collisions and retries if needed
func GenerateUniqueTicketNumber() (int, error) {
	const maxAttempts = 100 // Prevent infinite loops

	for attempt := 0; attempt < maxAttempts; attempt++ {
		// Generate random number between 1000 and 9999
		n, err := rand.Int(rand.Reader, big.NewInt(9000))
		if err != nil {
			return 0, err
		}
		ticketNum := int(n.Int64()) + 1000

		// Check if this number already exists
		var count int64
		err = DB.Model(&Ticket{}).Where("ticket_number = ?", ticketNum).Count(&count).Error
		if err != nil {
			return 0, err
		}

		if count == 0 {
			return ticketNum, nil
		}
	}

	return 0, errors.New("failed to generate unique ticket number after maximum attempts")
}

// CreateTicketsForOrder creates individual tickets for an order
func CreateTicketsForOrder(orderID uint, eventID uint, customerEmail string, quantity int) ([]Ticket, error) {
	tickets := make([]Ticket, 0, quantity)

	for i := 0; i < quantity; i++ {
		ticketNum, err := GenerateUniqueTicketNumber()
		if err != nil {
			return nil, err
		}

		ticket := Ticket{
			TicketNumber:  ticketNum,
			OrderID:       orderID,
			EventID:       eventID,
			CustomerEmail: customerEmail,
			Status:        "unused",
		}

		if err := DB.Create(&ticket).Error; err != nil {
			return nil, err
		}

		tickets = append(tickets, ticket)
	}

	return tickets, nil
}

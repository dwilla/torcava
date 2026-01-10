package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/dwilla/torcava/database"
	"github.com/dwilla/torcava/email"
	"github.com/joho/godotenv"
)

func main() {
	// Define CLI flags
	name := flag.String("name", "", "Customer name (required)")
	emailFlag := flag.String("email", "", "Customer email (optional - leave empty to skip email confirmation)")
	quantity := flag.Int("quantity", 0, "Number of tickets (1-10)")
	eventID := flag.Uint("event-id", 1, "Event ID (default: 1)")
	dbPath := flag.String("db-path", "", "Database path (default: torcava.db)")
	envFile := flag.String("env-file", "", "Path to .env file (default: .env in current directory)")

	flag.Parse()

	// Load environment variables
	if err := loadEnv(*envFile); err != nil {
		log.Printf("Warning: %v\n", err)
	}

	// Initialize database
	dbPathFinal := *dbPath
	if dbPathFinal == "" {
		dbPathFinal = os.Getenv("DB_PATH")
		if dbPathFinal == "" {
			dbPathFinal = "torcava.db"
		}
	}

	if err := database.Initialize(dbPathFinal); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Interactive mode if no name provided
	var customerName, customerEmail string
	var ticketQuantity int
	var eventIDFinal uint

	if *name == "" {
		// Interactive mode
		reader := bufio.NewReader(os.Stdin)

		fmt.Println("=== TorCava Cash Ticket System ===")
		fmt.Println()

		// Get customer name
		for {
			fmt.Print("Enter customer name: ")
			input, _ := reader.ReadString('\n')
			customerName = strings.TrimSpace(input)
			if customerName != "" {
				break
			}
			fmt.Println("Error: Customer name is required")
		}

		// Get customer email (optional)
		fmt.Print("Enter customer email (press Enter to skip): ")
		input, _ := reader.ReadString('\n')
		customerEmail = strings.TrimSpace(input)

		// Get quantity
		for {
			fmt.Print("Enter number of tickets (1-10): ")
			input, _ := reader.ReadString('\n')
			input = strings.TrimSpace(input)
			q, err := strconv.Atoi(input)
			if err == nil && q >= 1 && q <= 10 {
				ticketQuantity = q
				break
			}
			fmt.Println("Error: Please enter a number between 1 and 10")
		}

		// Get event ID
		fmt.Printf("Event ID (default: 1): ")
		input, _ = reader.ReadString('\n')
		input = strings.TrimSpace(input)
		if input == "" {
			eventIDFinal = 1
		} else {
			eid, err := strconv.ParseUint(input, 10, 32)
			if err != nil {
				fmt.Println("Invalid event ID, using default: 1")
				eventIDFinal = 1
			} else {
				eventIDFinal = uint(eid)
			}
		}
	} else {
		// Flag mode
		customerName = *name
		customerEmail = *emailFlag
		ticketQuantity = *quantity
		eventIDFinal = uint(*eventID)

		// Validate quantity in flag mode
		if ticketQuantity < 1 || ticketQuantity > 10 {
			log.Fatalf("Error: Quantity must be between 1 and 10 (got: %d)", ticketQuantity)
		}
	}

	// Validate event exists and get price
	event, advancePrice, err := getEventAndPrice(eventIDFinal)
	if err != nil {
		log.Fatalf("Error: %v", err)
	}

	// Calculate total
	totalAmount := advancePrice * int64(ticketQuantity)

	// Show confirmation
	fmt.Println()
	fmt.Println("=================================")
	fmt.Println("Confirm Order Details:")
	fmt.Println("=================================")
	fmt.Printf("  Customer Name: %s\n", customerName)
	if customerEmail != "" {
		fmt.Printf("  Customer Email: %s\n", customerEmail)
	} else {
		fmt.Printf("  Customer Email: (none - no email will be sent)\n")
	}
	fmt.Printf("  Event: %s\n", event.Name)
	fmt.Printf("  Quantity: %d ticket(s)\n", ticketQuantity)
	fmt.Printf("  Price per ticket: $%.2f\n", float64(advancePrice)/100)
	fmt.Printf("  Total Amount: $%.2f\n", float64(totalAmount)/100)
	fmt.Println("=================================")
	fmt.Print("Proceed with order creation? (y/n): ")

	reader := bufio.NewReader(os.Stdin)
	confirmation, _ := reader.ReadString('\n')
	confirmation = strings.ToLower(strings.TrimSpace(confirmation))

	if confirmation != "y" && confirmation != "yes" {
		fmt.Println("Order cancelled.")
		os.Exit(0)
	}

	// Create the order and tickets
	fmt.Println()
	fmt.Println("Creating order...")

	order, tickets, err := createCashOrder(customerName, customerEmail, eventIDFinal, ticketQuantity, totalAmount)
	if err != nil {
		log.Fatalf("Failed to create order: %v", err)
	}

	// Send email if email provided
	emailSent := false
	if customerEmail != "" {
		if err := sendConfirmationEmail(customerEmail, customerName, event.Name, tickets, totalAmount); err != nil {
			fmt.Printf("Warning: Failed to send email confirmation: %v\n", err)
		} else {
			emailSent = true
		}
	}

	// Display success message
	fmt.Println()
	fmt.Println("=================================")
	fmt.Println("✓ Cash Ticket Order Created Successfully!")
	fmt.Println("=================================")
	fmt.Println()
	fmt.Println("Order Details:")
	fmt.Printf("  Order ID: %d\n", order.ID)
	fmt.Printf("  Customer: %s\n", customerName)
	if customerEmail != "" {
		fmt.Printf("  Email: %s\n", customerEmail)
	}
	fmt.Printf("  Event: %s\n", event.Name)
	fmt.Printf("  Quantity: %d ticket(s)\n", ticketQuantity)
	fmt.Printf("  Total: $%.2f\n", float64(totalAmount)/100)
	fmt.Println()
	fmt.Println("Your Ticket Numbers:")

	// Display ticket numbers in boxes
	for _, ticket := range tickets {
		fmt.Println("┌────────────┐")
		fmt.Printf("│    %04d    │\n", ticket.TicketNumber)
		fmt.Println("└────────────┘")
	}

	fmt.Println()
	if emailSent {
		fmt.Printf("✉  Email confirmation sent to %s\n", customerEmail)
	}
	fmt.Println()
	fmt.Println("Write these numbers on the physical tickets.")
	fmt.Println()
}

// loadEnv loads environment variables from .env file
func loadEnv(envFile string) error {
	if envFile != "" {
		// Load from specified file
		return godotenv.Load(envFile)
	}

	// Try to load from default .env file
	if err := godotenv.Load(); err != nil {
		return fmt.Errorf("no .env file found or error loading it, using system environment variables")
	}

	return nil
}

// getEventAndPrice retrieves event details and advance price
func getEventAndPrice(eventID uint) (*database.Event, int64, error) {
	var event database.Event
	if err := database.DB.First(&event, eventID).Error; err != nil {
		return nil, 0, fmt.Errorf("event not found (ID: %d)", eventID)
	}

	if event.PriceAdvance == 0 {
		return nil, 0, fmt.Errorf("event has no advance price set")
	}

	return &event, int64(event.PriceAdvance), nil
}

// createCashOrder creates an order and tickets in a database transaction
func createCashOrder(customerName, customerEmail string, eventID uint, quantity int, totalAmount int64) (*database.Order, []database.Ticket, error) {
	// Use placeholder email if none provided
	emailForDB := customerEmail
	if emailForDB == "" {
		emailForDB = "cash@torcava.local"
	}

	// Start transaction
	tx := database.DB.Begin()
	if tx.Error != nil {
		return nil, nil, fmt.Errorf("failed to start transaction: %w", tx.Error)
	}

	// Create order
	// Note: Omit StripeSessionID and StripePaymentID to insert NULL
	order := database.Order{
		CustomerEmail: emailForDB,
		CustomerName:  customerName,
		TotalAmount:   totalAmount,
		Status:        "cash_paid",
	}

	if err := tx.Omit("StripeSessionID", "StripePaymentID").Create(&order).Error; err != nil {
		tx.Rollback()
		return nil, nil, fmt.Errorf("failed to create order: %w", err)
	}

	// Get event price for order item
	var event database.Event
	if err := tx.First(&event, eventID).Error; err != nil {
		tx.Rollback()
		return nil, nil, fmt.Errorf("failed to fetch event: %w", err)
	}

	// Create order item
	orderItem := database.OrderItem{
		OrderID:   order.ID,
		EventID:   eventID,
		Quantity:  quantity,
		UnitPrice: int64(event.PriceAdvance),
	}

	if err := tx.Create(&orderItem).Error; err != nil {
		tx.Rollback()
		return nil, nil, fmt.Errorf("failed to create order item: %w", err)
	}

	// Create tickets
	tickets := make([]database.Ticket, 0, quantity)
	for i := 0; i < quantity; i++ {
		ticketNum, err := database.GenerateUniqueTicketNumber()
		if err != nil {
			tx.Rollback()
			return nil, nil, fmt.Errorf("failed to generate ticket number: %w", err)
		}

		ticket := database.Ticket{
			TicketNumber:  ticketNum,
			OrderID:       order.ID,
			EventID:       eventID,
			CustomerEmail: emailForDB,
			Status:        "unused",
		}

		if err := tx.Create(&ticket).Error; err != nil {
			tx.Rollback()
			return nil, nil, fmt.Errorf("failed to create ticket: %w", err)
		}

		tickets = append(tickets, ticket)
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return nil, nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return &order, tickets, nil
}

// sendConfirmationEmail sends ticket confirmation email
func sendConfirmationEmail(customerEmail, customerName, eventName string, tickets []database.Ticket, totalAmount int64) error {
	// Check if Brevo is configured
	apiKey := os.Getenv("BREVO_KEY")
	if apiKey == "" {
		return fmt.Errorf("BREVO_KEY not set - email disabled")
	}

	// Create Brevo client
	brevoClient, err := email.NewBrevoClient()
	if err != nil {
		return err
	}

	// Extract ticket numbers
	ticketNumbers := make([]int, len(tickets))
	for i, ticket := range tickets {
		ticketNumbers[i] = ticket.TicketNumber
	}

	// Send email
	return brevoClient.SendTicketConfirmation(customerEmail, customerName, eventName, ticketNumbers, totalAmount)
}

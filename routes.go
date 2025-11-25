package main

import (
	"log"
	"net/http"
	"os"

	"github.com/a-h/templ"
	"github.com/dwilla/torcava/calendar"
	"github.com/dwilla/torcava/database"
	"github.com/dwilla/torcava/email"
	"github.com/dwilla/torcava/handlers"
	"github.com/dwilla/torcava/templates"
)

func render(component templ.Component, r *http.Request, w http.ResponseWriter) {
	templates.Base(component).Render(r.Context(), w)
}

func routes() {
	// Serve static files (CSS)
	http.Handle("/theme.css", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css")
		http.ServeFile(w, r, "theme.css")
	}))

	// Serve SVG logo
	http.Handle("/torcava_sil.svg", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/svg+xml")
		http.ServeFile(w, r, "torcava_sil.svg")
	}))

	// Routes
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		render(templates.Home(), r, w)
	})

	http.HandleFunc("/torchestra", func(w http.ResponseWriter, r *http.Request) {
		render(templates.Torchestra(), r, w)
	})

	http.HandleFunc("/events", handleEvents)

	// Checkout routes
	http.HandleFunc("/checkout", handlers.HandleCheckout)
	http.HandleFunc("/checkout/success", handleCheckoutSuccess)
	http.HandleFunc("/checkout/cancel", handleCheckoutCancel)
}

// handleEvents fetches and displays events from Google Calendar
func handleEvents(w http.ResponseWriter, r *http.Request) {
	// Get calendar credentials from environment variables
	calendarID := os.Getenv("GOOGLE_CALENDAR_ID")
	apiKey := os.Getenv("GOOGLE_API_KEY")

	// If credentials are not set, show a helpful message
	if calendarID == "" || apiKey == "" {
		log.Println("Warning: GOOGLE_CALENDAR_ID or GOOGLE_API_KEY not set")
		// Show empty events page with message
		render(templates.Events([]calendar.Event{}), r, w)
		return
	}

	// Create calendar service
	calService, err := calendar.NewService(calendarID, apiKey)
	if err != nil {
		log.Printf("Error creating calendar service: %v", err)
		http.Error(w, "Unable to load events", http.StatusInternalServerError)
		return
	}

	// Fetch upcoming events (next 50)
	events, err := calService.GetUpcomingEvents(50)
	if err != nil {
		log.Printf("Error fetching events: %v", err)
		http.Error(w, "Unable to load events", http.StatusInternalServerError)
		return
	}

	// Render the events page
	render(templates.Events(events), r, w)
}

// handleCheckoutSuccess displays the success page after payment
func handleCheckoutSuccess(w http.ResponseWriter, r *http.Request) {
	sessionID := r.URL.Query().Get("session_id")

	if sessionID == "" {
		http.Error(w, "Missing session ID", http.StatusBadRequest)
		return
	}

	// Find order in database
	var order database.Order
	if err := database.DB.Where("stripe_session_id = ?", sessionID).First(&order).Error; err != nil {
		log.Printf("Error finding order: %v", err)
		http.Error(w, "Order not found", http.StatusNotFound)
		return
	}

	// Load order items
	var orderItems []database.OrderItem
	if err := database.DB.Where("order_id = ?", order.ID).Find(&orderItems).Error; err != nil {
		log.Printf("Error loading order items: %v", err)
	}

	// Get quantity and event ID from first order item
	quantity := 0
	var eventID uint = 1 // Default to first event for now
	if len(orderItems) > 0 {
		quantity = orderItems[0].Quantity
		eventID = orderItems[0].EventID
	}

	// Generate tickets for this order
	tickets, err := database.CreateTicketsForOrder(order.ID, eventID, order.CustomerEmail, quantity)
	if err != nil {
		log.Printf("Error generating tickets: %v", err)
		http.Error(w, "Failed to generate tickets", http.StatusInternalServerError)
		return
	}

	// Extract ticket numbers for email
	ticketNumbers := make([]int, len(tickets))
	for i, ticket := range tickets {
		ticketNumbers[i] = ticket.TicketNumber
	}

	log.Printf("Generated %d tickets for order %d: %v", len(tickets), order.ID, ticketNumbers)

	// Send confirmation email
	emailClient, err := email.NewBrevoClient()
	if err != nil {
		log.Printf("Warning: Failed to initialize email client: %v", err)
	} else {
		// For now, hardcode event name - will be improved when events are in database
		eventName := "TorChestra"
		customerName := order.CustomerName
		if customerName == "" {
			customerName = order.CustomerEmail
		}

		err = emailClient.SendTicketConfirmation(
			order.CustomerEmail,
			customerName,
			eventName,
			ticketNumbers,
			order.TotalAmount,
		)
		if err != nil {
			log.Printf("Warning: Failed to send confirmation email: %v", err)
		} else {
			log.Printf("Confirmation email sent to %s with tickets: %v", order.CustomerEmail, ticketNumbers)
		}
	}

	// Render success template
	data := templates.SuccessData{
		OrderID:     order.ID,
		Email:       order.CustomerEmail,
		Quantity:    quantity,
		TotalAmount: order.TotalAmount,
	}

	render(templates.Success(data), r, w)
}

// handleCheckoutCancel displays the cancellation page
func handleCheckoutCancel(w http.ResponseWriter, r *http.Request) {
	render(templates.Cancel(), r, w)
}

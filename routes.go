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

func logRequest(handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Printf("📥 %s %s", r.Method, r.URL.Path)
		handler(w, r)
	}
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
		// Check for success or error query parameters
		subscribed := r.URL.Query().Get("subscribed") == "true"
		errorMsg := r.URL.Query().Get("error")
		render(templates.Home(subscribed, errorMsg), r, w)
	})

	http.HandleFunc("/torchestra", func(w http.ResponseWriter, r *http.Request) {
		render(templates.Torchestra(), r, w)
	})

	http.HandleFunc("/events", handleEvents)

	// Checkout routes
	http.HandleFunc("/checkout", logRequest(handlers.HandleCheckout))
	http.HandleFunc("/checkout/success", logRequest(handleCheckoutSuccess))
	http.HandleFunc("/checkout/cancel", logRequest(handleCheckoutCancel))

	// Newsletter signup
	http.HandleFunc("/newsletter/signup", logRequest(handlers.HandleNewsletterSignup))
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

	log.Printf("🎉 Success page accessed with session_id: %s", sessionID)

	if sessionID == "" {
		log.Printf("❌ No session_id provided in URL")
		http.Error(w, "Missing session ID", http.StatusBadRequest)
		return
	}

	// Find order in database
	var order database.Order
	if err := database.DB.Where("stripe_session_id = ?", sessionID).First(&order).Error; err != nil {
		log.Printf("❌ Error finding order for session %s: %v", sessionID, err)
		log.Printf("   This could mean:")
		log.Printf("   1. Checkout form wasn't submitted (order never created)")
		log.Printf("   2. Using an old test session from before recent fixes")
		log.Printf("   3. Database issue preventing order creation")
		http.Error(w, "Order not found", http.StatusNotFound)
		return
	}

	log.Printf("✅ Found order: ID=%d, Email=%s, Status=%s", order.ID, order.CustomerEmail, order.Status)

	// Update order status to paid
	order.Status = "paid"
	if err := database.DB.Save(&order).Error; err != nil {
		log.Printf("Error updating order status: %v", err)
		// Continue anyway - order was found and payment succeeded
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

	// Check if tickets already exist for this order
	var existingTickets []database.Ticket
	if err := database.DB.Where("order_id = ?", order.ID).Find(&existingTickets).Error; err != nil {
		log.Printf("Error checking for existing tickets: %v", err)
		http.Error(w, "Failed to check tickets", http.StatusInternalServerError)
		return
	}

	var tickets []database.Ticket
	var ticketNumbers []int

	if len(existingTickets) > 0 {
		// Use existing tickets
		log.Printf("Using %d existing tickets for order %d", len(existingTickets), order.ID)
		tickets = existingTickets
		ticketNumbers = make([]int, len(tickets))
		for i, ticket := range tickets {
			ticketNumbers[i] = ticket.TicketNumber
		}
	} else {
		// Generate new tickets
		var err error
		tickets, err = database.CreateTicketsForOrder(order.ID, eventID, order.CustomerEmail, quantity)
		if err != nil {
			log.Printf("Error generating tickets: %v", err)
			http.Error(w, "Failed to generate tickets", http.StatusInternalServerError)
			return
		}
		ticketNumbers = make([]int, len(tickets))
		for i, ticket := range tickets {
			ticketNumbers[i] = ticket.TicketNumber
		}
		log.Printf("Generated %d new tickets for order %d: %v", len(tickets), order.ID, ticketNumbers)
	}

	// Send confirmation email
	emailClient, err := email.NewBrevoClient()
	if err != nil {
		log.Printf("⚠️  FAILED to initialize email client: %v", err)
		log.Printf("   Check BREVO_KEY environment variable is set correctly")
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
			log.Printf("⚠️  FAILED to send confirmation email: %v", err)
			log.Printf("   Recipient: %s, Tickets: %v", order.CustomerEmail, ticketNumbers)
			log.Printf("   Check Brevo sender email is verified at https://app.brevo.com/settings/senders")
		} else {
			log.Printf("✅ Confirmation email sent to %s with tickets: %v", order.CustomerEmail, ticketNumbers)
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

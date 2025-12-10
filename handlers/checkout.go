package handlers

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/dwilla/torcava/database"
	"github.com/dwilla/torcava/templates"
	"github.com/stripe/stripe-go/v81"
	"github.com/stripe/stripe-go/v81/checkout/session"
)

// HandleCheckout processes the ticket purchase form and creates a Stripe Checkout Session
func HandleCheckout(w http.ResponseWriter, r *http.Request) {
	log.Printf("🎫 Checkout request received from %s", r.RemoteAddr)

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse form data
	if err := r.ParseForm(); err != nil {
		log.Printf("❌ Error parsing form: %v", err)
		http.Error(w, "Invalid form data", http.StatusBadRequest)
		return
	}

	// Extract form values
	email := r.FormValue("email")
	quantityStr := r.FormValue("quantity")
	eventSlug := r.FormValue("event_slug")

	log.Printf("📝 Form data: email=%s, quantity=%s, event_slug=%s", email, quantityStr, eventSlug)

	// Validate inputs
	if email == "" || quantityStr == "" || eventSlug == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	quantity, err := strconv.Atoi(quantityStr)
	if err != nil || quantity < 1 || quantity > 10 {
		http.Error(w, "Invalid quantity (must be 1-10)", http.StatusBadRequest)
		return
	}

	// For now, hardcode TorChestra event details
	// This will be moved to event config in Phase 3
	eventName := "TorChestra"
	pricePerTicket := int64(1000) // $10.00 in cents

	if eventSlug != "torchestra" {
		http.Error(w, "Event not found", http.StatusNotFound)
		return
	}

	totalAmount := pricePerTicket * int64(quantity)

	// Create Stripe Checkout Session FIRST (before database records)
	// This way we don't create orphaned orders if Stripe fails
	domain := os.Getenv("DOMAIN")
	if domain == "" {
		domain = "https://localhost:8080"
	}

	params := &stripe.CheckoutSessionParams{
		UIMode: stripe.String("embedded"),
		PaymentMethodTypes: stripe.StringSlice([]string{
			"card", // Credit/debit cards (includes Apple Pay & Google Pay automatically)
			"link", // Link (Stripe's one-click checkout)
		}),
		LineItems: []*stripe.CheckoutSessionLineItemParams{
			{
				PriceData: &stripe.CheckoutSessionLineItemPriceDataParams{
					Currency: stripe.String("usd"),
					ProductData: &stripe.CheckoutSessionLineItemPriceDataProductDataParams{
						Name:        stripe.String(fmt.Sprintf("%s - Ticket", eventName)),
						Description: stripe.String("Advance ticket purchase"),
					},
					UnitAmount: stripe.Int64(pricePerTicket),
				},
				Quantity: stripe.Int64(int64(quantity)),
			},
		},
		Mode:          stripe.String(string(stripe.CheckoutSessionModePayment)),
		ReturnURL:     stripe.String(fmt.Sprintf("%s/checkout/success?session_id={CHECKOUT_SESSION_ID}", domain)),
		CustomerEmail: stripe.String(email),
		Metadata: map[string]string{
			"event_slug": eventSlug,
			"quantity":   fmt.Sprintf("%d", quantity),
		},
	}

	sess, err := session.New(params)
	if err != nil {
		log.Printf("❌ Error creating Stripe session: %v", err)
		http.Error(w, "Unable to create checkout session. Please check your payment configuration.", http.StatusInternalServerError)
		return
	}

	log.Printf("✅ Stripe session created: %s", sess.ID)

	// Now create Order in database with the Stripe Session ID
	order := database.Order{
		CustomerEmail:   email,
		TotalAmount:     totalAmount,
		Status:          "pending",
		StripeSessionID: sess.ID,
	}

	if err := database.DB.Create(&order).Error; err != nil {
		log.Printf("❌ Error creating order in database: %v", err)
		http.Error(w, "Unable to process order", http.StatusInternalServerError)
		return
	}

	log.Printf("✅ Order created in database: ID=%d, Email=%s, StripeSessionID=%s", order.ID, order.CustomerEmail, order.StripeSessionID)

	// Create OrderItem
	orderItem := database.OrderItem{
		OrderID:   order.ID,
		EventID:   1, // TorChestra event (from seed migration 000002)
		Quantity:  quantity,
		UnitPrice: pricePerTicket,
	}

	if err := database.DB.Create(&orderItem).Error; err != nil {
		log.Printf("❌ Error creating order item: %v", err)
		http.Error(w, "Unable to process order", http.StatusInternalServerError)
		return
	}

	log.Printf("✅ OrderItem created: OrderID=%d, EventID=%d, Quantity=%d", orderItem.OrderID, orderItem.EventID, orderItem.Quantity)

	// Get Stripe public key
	stripePublicKey := os.Getenv("STRIPE_PUBLIC_KEY")
	if stripePublicKey == "" {
		log.Printf("Error: STRIPE_PUBLIC_KEY not set")
		http.Error(w, "Payment configuration error", http.StatusInternalServerError)
		return
	}

	// Prepare order details for display
	orderDetails := templates.OrderDetails{
		EventName:   eventName,
		Email:       email,
		QuantityStr: fmt.Sprintf("%d", quantity),
		TotalStr:    fmt.Sprintf("$%.2f", float64(totalAmount)/100),
	}

	// Render the checkout page with embedded Stripe checkout
	templates.Base(templates.Checkout(stripePublicKey, sess.ClientSecret, orderDetails)).Render(r.Context(), w)
}

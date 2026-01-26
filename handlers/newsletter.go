package handlers

import (
	"log"
	"net/http"
	"net/mail"
	"strings"

	"github.com/dwilla/torcava/database"
	"github.com/dwilla/torcava/email"
)

// HandleNewsletterSignup processes the newsletter signup form
func HandleNewsletterSignup(w http.ResponseWriter, r *http.Request) {
	log.Printf("📧 Newsletter signup request received from %s", r.RemoteAddr)

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse form data
	if err := r.ParseForm(); err != nil {
		log.Printf("❌ Error parsing form: %v", err)
		http.Redirect(w, r, "/?error=invalid_form", http.StatusSeeOther)
		return
	}

	// Extract form values
	emailAddr := strings.TrimSpace(r.FormValue("email"))
	name := strings.TrimSpace(r.FormValue("name"))

	log.Printf("📝 Form data: email=%s, name=%s", emailAddr, name)

	// Validate email
	if emailAddr == "" {
		log.Printf("❌ Email is required")
		http.Redirect(w, r, "/?error=missing_email", http.StatusSeeOther)
		return
	}

	// Validate email format
	_, err := mail.ParseAddress(emailAddr)
	if err != nil {
		log.Printf("❌ Invalid email format: %s", emailAddr)
		http.Redirect(w, r, "/?error=invalid_email", http.StatusSeeOther)
		return
	}

	// Check if email already exists
	var existingSubscriber database.NewsletterSubscriber
	err = database.DB.Where("email = ?", emailAddr).First(&existingSubscriber).Error
	if err == nil {
		// Email already exists - return success anyway to prevent email harvesting
		log.Printf("✅ Email already subscribed: %s (returning success anyway)", emailAddr)
		http.Redirect(w, r, "/?subscribed=true", http.StatusSeeOther)
		return
	}

	// Create new subscriber
	subscriber := database.NewsletterSubscriber{
		Name:       name,
		Email:      emailAddr,
		Subscribed: true,
	}

	if err := database.DB.Create(&subscriber).Error; err != nil {
		log.Printf("❌ Error creating subscriber: %v", err)
		http.Redirect(w, r, "/?error=database_error", http.StatusSeeOther)
		return
	}

	log.Printf("✅ Subscriber created: ID=%d, Email=%s, Name=%s", subscriber.ID, subscriber.Email, subscriber.Name)

	// Send welcome email
	emailClient, err := email.NewBrevoClient()
	if err != nil {
		log.Printf("⚠️  FAILED to initialize email client: %v", err)
		log.Printf("   Check BREVO_KEY environment variable is set correctly")
		// Continue anyway - subscriber was saved to database
	} else {
		err = emailClient.SendNewsletterWelcome(emailAddr, name)
		if err != nil {
			log.Printf("⚠️  FAILED to send welcome email: %v", err)
			log.Printf("   Recipient: %s", emailAddr)
			log.Printf("   Check Brevo sender email is verified at https://app.brevo.com/settings/senders")
			// Continue anyway - subscriber was saved to database
		} else {
			log.Printf("✅ Welcome email sent to %s", emailAddr)
		}
	}

	// Redirect to home page with success message
	http.Redirect(w, r, "/?subscribed=true", http.StatusSeeOther)
}

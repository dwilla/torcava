package email

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

// BrevoSender represents the sender information
type BrevoSender struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// BrevoRecipient represents a recipient
type BrevoRecipient struct {
	Email string `json:"email"`
	Name  string `json:"name,omitempty"`
}

// BrevoEmailRequest represents the full email request to Brevo API
type BrevoEmailRequest struct {
	Sender      BrevoSender      `json:"sender"`
	To          []BrevoRecipient `json:"to"`
	Subject     string           `json:"subject"`
	HTMLContent string           `json:"htmlContent"`
}

// BrevoClient handles sending emails via Brevo API
type BrevoClient struct {
	apiKey  string
	baseURL string
	client  *http.Client
}

// NewBrevoClient creates a new Brevo email client
func NewBrevoClient() (*BrevoClient, error) {
	apiKey := os.Getenv("BREVO_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("BREVO_KEY environment variable not set")
	}

	return &BrevoClient{
		apiKey:  apiKey,
		baseURL: "https://api.brevo.com/v3/smtp/email",
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}, nil
}

// SendEmail sends an email via Brevo API
func (c *BrevoClient) SendEmail(to BrevoRecipient, subject, htmlContent string) error {
	// Get sender info from environment variables
	senderName := os.Getenv("BREVO_SENDER_NAME")
	if senderName == "" {
		senderName = "TorCava"
	}

	senderEmail := os.Getenv("BREVO_SENDER_EMAIL")
	if senderEmail == "" {
		return fmt.Errorf("BREVO_SENDER_EMAIL environment variable not set")
	}

	emailReq := BrevoEmailRequest{
		Sender: BrevoSender{
			Name:  senderName,
			Email: senderEmail,
		},
		To:          []BrevoRecipient{to},
		Subject:     subject,
		HTMLContent: htmlContent,
	}

	jsonData, err := json.Marshal(emailReq)
	if err != nil {
		return fmt.Errorf("failed to marshal email request: %w", err)
	}

	req, err := http.NewRequest("POST", c.baseURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("accept", "application/json")
	req.Header.Set("api-key", c.apiKey)
	req.Header.Set("content-type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var errResp map[string]interface{}
		if err := json.NewDecoder(resp.Body).Decode(&errResp); err == nil {
			return fmt.Errorf("brevo API error (status %d): %v", resp.StatusCode, errResp)
		}
		return fmt.Errorf("brevo API error with status: %d", resp.StatusCode)
	}

	return nil
}

// SendTicketConfirmation sends a ticket confirmation email with ticket numbers
func (c *BrevoClient) SendTicketConfirmation(customerEmail, customerName, eventName string, ticketNumbers []int, totalAmount int64) error {
	recipient := BrevoRecipient{
		Email: customerEmail,
		Name:  customerName,
	}

	subject := fmt.Sprintf("Your %s Tickets - Order Confirmation", eventName)

	// Build ticket boxes HTML
	ticketsHTML := ""
	for _, ticketNum := range ticketNumbers {
		ticketsHTML += fmt.Sprintf(`
        <div style="background-color: #ffffff; border: 2px solid #3498db; border-radius: 8px; padding: 20px; margin: 10px 0; text-align: center;">
            <div style="font-size: 14px; color: #7f8c8d; margin-bottom: 5px;">TICKET</div>
            <div style="font-size: 32px; font-weight: bold; color: #2c3e50; letter-spacing: 3px;">%04d</div>
        </div>
`, ticketNum)
	}

	htmlContent := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
</head>
<body style="font-family: Arial, sans-serif; line-height: 1.6; color: #333; max-width: 600px; margin: 0 auto; padding: 20px;">
    <h1 style="color: #2c3e50;">Thank You for Your Purchase!</h1>
    
    <p>Hi %s,</p>
    
    <p>Your ticket order has been confirmed. We're excited to see you at %s!</p>
    
    <div style="background-color: #f4f4f4; padding: 20px; border-radius: 5px; margin: 20px 0;">
        <h2 style="margin-top: 0; color: #2c3e50;">Order Details</h2>
        <p><strong>Event:</strong> %s</p>
        <p><strong>Tickets:</strong> %d</p>
        <p><strong>Total:</strong> $%.2f</p>
    </div>
    
    <div style="background-color: #fff3cd; border-left: 4px solid #ffc107; padding: 15px; margin: 20px 0;">
        <p style="margin: 0; color: #856404;"><strong>⚠️ IMPORTANT:</strong> Please bring this email with you on the night of the event. These ticket numbers will be used for entry at the door.</p>
    </div>
    
    <h2 style="color: #2c3e50;">Your Tickets</h2>
    %s
    
    <p style="margin-top: 30px;">If you have any questions, please don't hesitate to contact us.</p>
    
    <p>See you soon!</p>
    
    <p style="color: #7f8c8d; font-size: 0.9em; margin-top: 40px;">
        This is an automated email. Please do not reply directly to this message.
    </p>
</body>
</html>
`, customerName, eventName, eventName, len(ticketNumbers), float64(totalAmount)/100, ticketsHTML)

	return c.SendEmail(recipient, subject, htmlContent)
}

// SendNewsletterWelcome sends a welcome email to a new newsletter subscriber
func (c *BrevoClient) SendNewsletterWelcome(email, name string) error {
	recipient := BrevoRecipient{
		Email: email,
		Name:  name,
	}

	subject := "Welcome to the TorCava Newsletter!"

	// Use name if provided, otherwise use email
	greeting := name
	if greeting == "" {
		greeting = "there"
	}

	htmlContent := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
</head>
<body style="font-family: Arial, sans-serif; line-height: 1.6; color: #333; max-width: 600px; margin: 0 auto; padding: 20px;">
    <h1 style="color: #2c3e50;">Welcome to TorCava!</h1>
    
    <p>Hi %s,</p>
    
    <p>Thanks for subscribing to our newsletter! We're excited to keep you updated on upcoming events, performances, and everything happening at the Truth or Consequences Audio Visual Alliance.</p>
    
    <div style="background-color: #f4f4f4; padding: 20px; border-radius: 5px; margin: 20px 0;">
        <h2 style="margin-top: 0; color: #2c3e50;">What to Expect</h2>
        <p>You'll hear from us about:</p>
        <ul>
            <li>Upcoming Exit 79 showcases</li>
            <li>Glow Fest family-friendly events</li>
            <li>420 Broadway Event Space parties</li>
            <li>Special announcements and exclusive offers</li>
        </ul>
    </div>
    
    <p>Stay tuned for our next event announcement!</p>
    
    <p>See you soon,<br>
    The TorCava Team</p>
    
    <p style="color: #7f8c8d; font-size: 0.9em; margin-top: 40px;">
        This is an automated welcome email. If you have any questions, feel free to reach out to us.
    </p>
</body>
</html>
`, greeting)

	return c.SendEmail(recipient, subject, htmlContent)
}

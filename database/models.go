package database

import (
	"time"

	"gorm.io/gorm"
)

// User represents a user in the system
type User struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	Name  string `gorm:"type:varchar(100);not null" json:"name"`
	Email string `gorm:"type:varchar(100);uniqueIndex;not null" json:"email"`
}

// TableName overrides the table name used by User to `users`
func (User) TableName() string {
	return "users"
}

// Event represents a ticketed event
type Event struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	Name         string    `gorm:"type:varchar(200);not null" json:"name"`
	Description  string    `gorm:"type:text" json:"description"`
	Venue        string    `gorm:"type:varchar(200)" json:"venue"`
	EventDate    time.Time `json:"event_date"`
	DoorsOpen    time.Time `json:"doors_open"`
	PriceAdvance int64     `json:"price_advance"` // Price in cents
	PriceDoor    int64     `json:"price_door"`    // Price in cents
	Active       bool      `gorm:"default:true" json:"active"`
}

// TableName overrides the table name used by Event to `events`
func (Event) TableName() string {
	return "events"
}

// Order represents a customer order
type Order struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	CustomerEmail   string `gorm:"type:varchar(255);not null" json:"customer_email"`
	CustomerName    string `gorm:"type:varchar(255)" json:"customer_name"`
	StripeSessionID string `gorm:"type:varchar(255);uniqueIndex" json:"stripe_session_id"`
	StripePaymentID string `gorm:"type:varchar(255)" json:"stripe_payment_id"`
	TotalAmount     int64  `json:"total_amount"`                                     // Total in cents
	Status          string `gorm:"type:varchar(50);default:'pending'" json:"status"` // pending, paid, cancelled

	OrderItems []OrderItem `gorm:"foreignKey:OrderID" json:"order_items"`
}

// TableName overrides the table name used by Order to `orders`
func (Order) TableName() string {
	return "orders"
}

// OrderItem represents tickets within an order
type OrderItem struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	OrderID   uint  `gorm:"not null" json:"order_id"`
	EventID   uint  `gorm:"not null" json:"event_id"`
	Quantity  int   `gorm:"not null" json:"quantity"`
	UnitPrice int64 `json:"unit_price"` // Price per ticket in cents

	Event Event `gorm:"foreignKey:EventID" json:"event"`
}

// TableName overrides the table name used by OrderItem to `order_items`
func (OrderItem) TableName() string {
	return "order_items"
}

// Ticket represents an individual ticket for entry
type Ticket struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	TicketNumber  int    `gorm:"uniqueIndex;not null" json:"ticket_number"` // 4-digit unique number
	OrderID       uint   `gorm:"not null" json:"order_id"`
	EventID       uint   `gorm:"not null" json:"event_id"`
	CustomerEmail string `gorm:"type:varchar(255);not null" json:"customer_email"`
	Status        string `gorm:"type:varchar(50);default:'unused'" json:"status"` // unused, used

	Order Order `gorm:"foreignKey:OrderID" json:"order"`
	Event Event `gorm:"foreignKey:EventID" json:"event"`
}

// TableName overrides the table name used by Ticket to `tickets`
func (Ticket) TableName() string {
	return "tickets"
}

// NewsletterSubscriber represents a newsletter subscriber
type NewsletterSubscriber struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	Name       string `gorm:"type:varchar(100)" json:"name"`
	Email      string `gorm:"type:varchar(100);uniqueIndex;not null" json:"email"`
	Subscribed bool   `gorm:"default:true" json:"subscribed"`
}

// TableName overrides the table name used by NewsletterSubscriber to `newsletter_subscribers`
func (NewsletterSubscriber) TableName() string {
	return "newsletter_subscribers"
}

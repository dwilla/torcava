package main

import (
	"crypto/tls"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/dwilla/torcava/database"
	"github.com/joho/godotenv"
	"github.com/stripe/stripe-go/v81"
)

func main() {
	// Load environment variables from .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found or error loading it, using system environment variables")
	}

	// Initialize Stripe
	stripeKey := os.Getenv("STRIPE_SECRET_KEY")
	if stripeKey == "" {
		log.Println("Warning: STRIPE_SECRET_KEY not set. Stripe functionality will not work.")
	} else {
		stripe.Key = stripeKey
	}

	// Initialize database
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "torcava.db"
	}

	if err := database.Initialize(dbPath); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// NOTE: Database seeding is now handled by migrations (see database/migrations/000002_seed_default_event.up.sql)
	// Run migrations before starting the app: migrate -path database/migrations -database "sqlite3://torcava.db" up

	routes()

	// Configuration
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	useSSL := os.Getenv("USE_SSL")
	if useSSL == "" {
		useSSL = "true" // Default to SSL
	}

	sslCertPath := os.Getenv("SSL_CERT_PATH")
	if sslCertPath == "" {
		sslCertPath = "certs/localhost+2.pem"
	}

	sslKeyPath := os.Getenv("SSL_KEY_PATH")
	if sslKeyPath == "" {
		sslKeyPath = "certs/localhost+2-key.pem"
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           http.DefaultServeMux,
		ReadHeaderTimeout: 10 * time.Second,
		TLSConfig: &tls.Config{
			MinVersion: tls.VersionTLS12,
		},
	}

	if useSSL == "true" {
		fmt.Printf("Server starting on https://localhost:%s\n", port)
		if err := server.ListenAndServeTLS(sslCertPath, sslKeyPath); err != nil {
			log.Fatal(err)
		}
	} else {
		fmt.Printf("Server starting on http://localhost:%s\n", port)
		if err := server.ListenAndServe(); err != nil {
			log.Fatal(err)
		}
	}
}

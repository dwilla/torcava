package main

import (
	"crypto/tls"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/dwilla/torcava/database"
	"github.com/dwilla/torcava/templates"
)

func main() {
	// Initialize database
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "torcava.db"
	}

	if err := database.Initialize(dbPath); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Serve static files (CSS)
	http.Handle("/output.css", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css")
		http.ServeFile(w, r, "output.css")
	}))

	// Serve SVG logo
	http.Handle("/torcava_sil.svg", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/svg+xml")
		http.ServeFile(w, r, "torcava_sil.svg")
	}))

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		templates.Home().Render(r.Context(), w)
	})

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

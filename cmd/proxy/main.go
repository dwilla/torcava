package main

import (
	"crypto/tls"
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

func main() {
	log.Print("Starting proxy...")

	// Give a moment for main app to start if needed
	time.Sleep(1 * time.Second)

	// Configuration
	proxyPort := getEnv("PROXY_PORT", "3000")
	targetPort := getEnv("PORT", "8080")
	useSSL := getEnv("USE_SSL", "true") == "true"

	// SSL configuration
	var certFile, keyFile string
	if useSSL {
		certFile = getEnv("SSL_CERT_PATH", "certs/localhost+2.pem")
		keyFile = getEnv("SSL_KEY_PATH", "certs/localhost+2-key.pem")
	}

	// Target server URL - use HTTPS if SSL is enabled
	scheme := "http"
	if useSSL {
		scheme = "https"
	}
	targetURL, err := url.Parse(fmt.Sprintf("%s://localhost:%s", scheme, targetPort))
	if err != nil {
		log.Fatal("Invalid target URL:", err)
	}

	// Create reverse proxy
	proxy := httputil.NewSingleHostReverseProxy(targetURL)

	// Configure proxy to skip TLS verification for localhost development
	if useSSL {
		proxy.Transport = &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true, // #nosec G402 -- Development proxy for localhost only
			},
		}
	}

	// Custom director to handle requests
	originalDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		originalDirector(req)
		req.Header.Set("X-Forwarded-Proto", scheme)
		req.Header.Set("X-Forwarded-Host", req.Host)
	}

	// Start file watcher for instant reloads
	go watchForChanges()

	// Create mux for proxy and live reload
	mux := http.NewServeMux()

	// Live reload endpoint
	mux.HandleFunc("/live-reload", handleLiveReload)

	// Proxy all other requests
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Only inject live reload script for GET requests to HTML pages
		// Skip for API endpoints and POST requests (which often redirect)
		if r.Method == http.MethodGet &&
			!strings.HasPrefix(r.URL.Path, "/api/") &&
			(strings.Contains(r.Header.Get("Accept"), "text/html") ||
				strings.HasSuffix(r.URL.Path, ".html") ||
				r.URL.Path == "/" ||
				r.URL.Path == "/cart" ||
				r.URL.Path == "/success") {
			rw := &responseWriter{
				ResponseWriter: w,
				isHTML:         true,
			}
			proxy.ServeHTTP(rw, r)
			// If this was a redirect, the response was already sent
			if !rw.redirectHandled {
				rw.flush()
			}
			return
		}
		proxy.ServeHTTP(w, r)
	})

	server := &http.Server{
		Addr:              ":" + proxyPort,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		TLSConfig: &tls.Config{
			MinVersion: tls.VersionTLS12,
		},
	}

	if useSSL {
		log.Printf("Started proxy on https://localhost:%v", proxyPort)
		log.Fatal(server.ListenAndServeTLS(certFile, keyFile))
	} else {
		log.Printf("Started proxy on http://localhost:%v", proxyPort)
		log.Fatal(server.ListenAndServe())
	}
}

var (
	reloadClients = make(map[chan string]bool)
	clientsMutex  sync.RWMutex
)

// Live reload Server-Sent Events handler
func handleLiveReload(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	// Create a channel for this client
	clientChan := make(chan string, 10)

	// Register client
	clientsMutex.Lock()
	reloadClients[clientChan] = true
	clientsMutex.Unlock()

	// Clean up when client disconnects
	defer func() {
		clientsMutex.Lock()
		delete(reloadClients, clientChan)
		clientsMutex.Unlock()
		close(clientChan)
	}()

	// Send initial connection message
	if _, err := fmt.Fprintf(w, "data: connected\n\n"); err != nil {
		log.Print("error connecting")
	}
	w.(http.Flusher).Flush()

	// Keep connection alive and listen for reload events
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case msg := <-clientChan:
			if _, err := fmt.Fprintf(w, "data: %s\n\n", msg); err != nil {
				log.Print("error in client channel")
			}
			w.(http.Flusher).Flush()
			if msg == "reload" {
				return // Close connection after reload
			}
		case <-ticker.C:
			if _, err := fmt.Fprintf(w, "data: ping\n\n"); err != nil {
				log.Print("error in ticker channel")
			}
			w.(http.Flusher).Flush()
		case <-r.Context().Done():
			return
		}
	}
}

// Check if main app is responding
func isMainAppReady(targetURL *url.URL) bool {
	client := &http.Client{
		Timeout: 1 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true, // #nosec G402 -- Development proxy for localhost only
			},
		},
	}

	resp, err := client.Get(targetURL.String())
	if err != nil {
		return false
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			log.Printf("Error closing response body: %v", err)
		}
	}()

	return resp.StatusCode < 500 // Accept any non-server-error response
}

// Watch for binary changes and trigger reload
func watchForChanges() {
	mainAppPath := getEnv("MAIN_APP_PATH", "./tmp/main")
	targetPort := getEnv("PORT", "8080")
	useSSL := getEnv("USE_SSL", "true") == "true"

	scheme := "http"
	if useSSL {
		scheme = "https"
	}
	targetURL, _ := url.Parse(fmt.Sprintf("%s://localhost:%s", scheme, targetPort))

	var lastModTime time.Time

	// Get initial mod time
	if stat, err := os.Stat(mainAppPath); err == nil {
		lastModTime = stat.ModTime()
	} else {
		log.Printf("⚠️ Could not stat main app: %v", err)
	}

	ticker := time.NewTicker(200 * time.Millisecond) // Check every 200ms
	defer ticker.Stop()

	for range ticker.C {
		if stat, err := os.Stat(mainAppPath); err == nil {
			if stat.ModTime().After(lastModTime) {
				lastModTime = stat.ModTime()

				// Wait for the main app to be ready before triggering reload
				maxWait := 10 * time.Second
				waitStart := time.Now()

				for time.Since(waitStart) < maxWait {
					if isMainAppReady(targetURL) {
						// Trigger reload for all connected clients
						clientsMutex.RLock()
						clientCount := len(reloadClients)
						for clientChan := range reloadClients {
							select {
							case clientChan <- "reload":
							default: // Don't block if channel is full
							}
						}
						clientsMutex.RUnlock()

						log.Printf("Reload(s) triggered: %d", clientCount)
						break
					}
					time.Sleep(100 * time.Millisecond)
				}

				if time.Since(waitStart) >= maxWait {
					log.Printf("⚠️ Timeout waiting for main app to be ready")
				}
			}
		} else {
			log.Printf("⚠️ Error checking main app: %v", err)
		}
	}
}

// Custom response writer to inject live reload script
type responseWriter struct {
	http.ResponseWriter
	isHTML          bool
	buffer          []byte
	statusCode      int
	redirectHandled bool
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	if rw.isHTML {
		// Buffer the response to inject script before sending
		rw.buffer = append(rw.buffer, b...)
		return len(b), nil
	}
	return rw.ResponseWriter.Write(b)
}

func (rw *responseWriter) WriteHeader(statusCode int) {
	rw.statusCode = statusCode
	// For redirects, pass through immediately without buffering
	if statusCode >= 300 && statusCode < 400 {
		rw.ResponseWriter.WriteHeader(statusCode)
		rw.redirectHandled = true
		return
	}
	if rw.isHTML {
		// Don't write header yet, we need to modify content first
		return
	}
	rw.ResponseWriter.WriteHeader(statusCode)
}

func (rw *responseWriter) Header() http.Header {
	return rw.ResponseWriter.Header()
}

// Flush sends the buffered content with live reload script injected
func (rw *responseWriter) flush() {
	if rw.isHTML && len(rw.buffer) > 0 {
		if rw.statusCode >= 300 && rw.statusCode < 400 {
			rw.ResponseWriter.WriteHeader(rw.statusCode)
			if _, err := rw.ResponseWriter.Write(rw.buffer); err != nil {
				log.Printf("Error writing response: %v", err)
			}
			return
		}

		content := string(rw.buffer)

		// Inject live reload script before closing body tag
		liveReloadScript := `
<script>
(function() {
	let eventSource;
	let reconnectAttempts = 0;
	const maxReconnectAttempts = 5;
	let isReloading = false;
	
	function connect() {
		if (isReloading) return;
		
		eventSource = new EventSource('/live-reload');
		
		eventSource.onopen = function() {
			console.log('🔄 Live reload connected');
			reconnectAttempts = 0;
		};
		
		eventSource.onmessage = function(event) {
			if (event.data === 'reload' && !isReloading) {
				console.log('🔄 Server updated, reloading page...');
				isReloading = true;
				eventSource.close();
				
				// Add a small delay to ensure server is ready
				setTimeout(function() {
					window.location.reload();
				}, 200);
			}
		};
		
		eventSource.onerror = function() {
			eventSource.close();
			
			if (!isReloading && reconnectAttempts < maxReconnectAttempts) {
				reconnectAttempts++;
				console.log('🔄 Reconnecting... (' + reconnectAttempts + '/' + maxReconnectAttempts + ')');
				setTimeout(connect, 1000 * reconnectAttempts); // Exponential backoff for reconnection
			}
		};
	}
	
	connect();
})();
</script>`

		if strings.Contains(content, "</body>") {
			content = strings.Replace(content, "</body>", liveReloadScript+"</body>", 1)
		} else if strings.Contains(content, "</html>") {
			content = strings.Replace(content, "</html>", liveReloadScript+"</html>", 1)
		} else {
			content += liveReloadScript
		}

		if rw.statusCode != 0 {
			rw.ResponseWriter.WriteHeader(rw.statusCode)
		}
		if _, err := rw.ResponseWriter.Write([]byte(content)); err != nil {
			log.Printf("Error writing response: %v", err)
		}
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

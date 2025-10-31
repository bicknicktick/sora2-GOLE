package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"sora2api-go/internal/server"
	"sora2api-go/internal/sora"
	"sora2api-go/internal/storage"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Get configuration
	port := os.Getenv("PORT")
	if port == "" {
		port = "8090"
	}

	// Initialize components
	var soraClient sora.SoraClient
	
	// Check if mock mode is enabled (for testing)
	useMock := os.Getenv("USE_MOCK") == "true"
	useReplicate := os.Getenv("USE_REPLICATE") == "true"
	
	if useMock {
		log.Println("Using MOCK mode for testing")
		soraClient = sora.NewMockClient()
	} else if useReplicate {
		// Use Replicate API for real Sora 2
		replicateToken := os.Getenv("REPLICATE_API_TOKEN")
		if replicateToken == "" || replicateToken == "r8_YOUR_REPLICATE_TOKEN_HERE" {
			log.Fatal("REPLICATE_API_TOKEN is required. Get your token at: https://replicate.com/account/api-tokens")
		}
		
		useSoraPro := os.Getenv("USE_SORA_PRO") == "true"
		if useSoraPro {
			log.Println("Using Replicate Sora 2 PRO (higher quality)")
		} else {
			log.Println("Using Replicate Sora 2 (standard quality)")
		}
		
		soraClient = sora.NewReplicateClient(replicateToken, useSoraPro)
	} else {
		// Fallback to OpenAI direct (not available yet)
		apiKey := os.Getenv("OPENAI_API_KEY")
		if apiKey == "" {
			log.Fatal("OPENAI_API_KEY is required")
		}
		
		// Check if proxy is enabled
		useProxy := os.Getenv("USE_PROXY") == "true"
		proxyURL := os.Getenv("PROXY_URL")
		
		if useProxy && proxyURL != "" {
			log.Printf("Using proxy: %s", proxyURL)
			soraClient = sora.NewClientWithProxy(apiKey, &sora.ProxyConfig{
				UseProxy: true,
				ProxyURL: proxyURL,
			})
		} else {
			soraClient = sora.NewClient(apiKey)
		}
	}
	
	store, err := storage.NewStorage("./data")
	if err != nil {
		log.Fatalf("Failed to initialize storage: %v", err)
	}

	handler := server.NewHandler(soraClient, store)

	// Setup routes
	r := mux.NewRouter()

	// API routes
	api := r.PathPrefix("/api").Subrouter()
	api.HandleFunc("/health", handler.HandleHealth).Methods("GET")
	api.HandleFunc("/videos", handler.HandleCreateVideo).Methods("POST")
	api.HandleFunc("/videos", handler.HandleListVideos).Methods("GET")
	api.HandleFunc("/videos/{id}", handler.HandleGetVideo).Methods("GET")
	api.HandleFunc("/videos/{id}/cancel", handler.HandleCancelVideo).Methods("POST")
	api.HandleFunc("/ws", handler.HandleWebSocket)

	// Serve static files
	r.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("./web/static/"))))
	
	// Serve index.html for all other routes (SPA)
	r.PathPrefix("/").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./web/index.html")
	})

	// Create HTTP server
	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      corsMiddleware(loggingMiddleware(r)),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Server starting on port %s", port)
		log.Printf("Visit http://localhost:%s to access the application", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Give outstanding requests 10 seconds to complete
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server shutdown complete")
}

// Middleware for CORS
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// Middleware for logging
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		
		// Create a response writer wrapper to capture status code
		wrapped := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}
		
		next.ServeHTTP(wrapped, r)
		
		duration := time.Since(start)
		log.Printf("%s %s %d %v", r.Method, r.URL.Path, wrapped.statusCode, duration)
	})
}

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

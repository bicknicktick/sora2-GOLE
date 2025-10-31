package main

import (
	"io"
	"log"
	"net/http"
	"os"
	"strings"
)

// Simple HTTP proxy server that forwards requests to OpenAI/Sora API
// Deploy this on your VPS to bypass regional restrictions

func main() {
	port := os.Getenv("PROXY_PORT")
	if port == "" {
		port = "8888"
	}

	// API key for authentication (optional)
	apiKey := os.Getenv("PROXY_API_KEY")

	log.Printf("Starting Sora API proxy server on port %s", port)
	
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Optional: Check for authentication
		if apiKey != "" {
			providedKey := r.Header.Get("X-Proxy-Auth")
			if providedKey != apiKey {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
		}

		// Determine target URL
		targetURL := "https://api.openai.com" + r.URL.Path
		if r.URL.RawQuery != "" {
			targetURL += "?" + r.URL.RawQuery
		}

		// Create new request
		proxyReq, err := http.NewRequest(r.Method, targetURL, r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Copy headers
		for header, values := range r.Header {
			// Skip certain headers
			if header == "X-Proxy-Auth" || 
			   strings.HasPrefix(header, "X-Forwarded-") ||
			   header == "Host" {
				continue
			}
			for _, value := range values {
				proxyReq.Header.Add(header, value)
			}
		}

		// Make the request
		client := &http.Client{}
		resp, err := client.Do(proxyReq)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()

		// Copy response headers
		for header, values := range resp.Header {
			for _, value := range values {
				w.Header().Add(header, value)
			}
		}

		// Set status code
		w.WriteHeader(resp.StatusCode)

		// Copy response body
		io.Copy(w, resp.Body)

		log.Printf("%s %s -> %d", r.Method, r.URL.Path, resp.StatusCode)
	})

	log.Fatal(http.ListenAndServe(":"+port, nil))
}

package server

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"sora2api-go/internal/sora"
	"sora2api-go/internal/storage"

	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
)

type Handler struct {
	soraClient sora.SoraClient
	storage    *storage.Storage
	upgrader   websocket.Upgrader
}

func NewHandler(soraClient sora.SoraClient, storage *storage.Storage) *Handler {
	return &Handler{
		soraClient: soraClient,
		storage:    storage,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true // Allow all origins in development
			},
		},
	}
}

// CreateVideoRequest represents the API request for video creation
type CreateVideoRequest struct {
	Prompt      string `json:"prompt"`
	Duration    int    `json:"duration"`
	Resolution  string `json:"resolution"`
	AspectRatio string `json:"aspect_ratio"`
	FPS         int    `json:"fps"`
	Style       string `json:"style"`
	ImageURL    string `json:"image_url,omitempty"`
}

// APIResponse represents a standard API response
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// HandleCreateVideo handles video generation requests
func (h *Handler) HandleCreateVideo(w http.ResponseWriter, r *http.Request) {
	var req CreateVideoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate request
	if req.Prompt == "" {
		h.sendError(w, "Prompt is required", http.StatusBadRequest)
		return
	}

	// Create Sora request
	soraReq := &sora.VideoRequest{
		Prompt:      req.Prompt,
		Duration:    req.Duration,
		Resolution:  req.Resolution,
		AspectRatio: req.AspectRatio,
		FPS:         req.FPS,
		Style:       req.Style,
		ImageURL:    req.ImageURL,
	}

	// Generate video
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	video, err := h.soraClient.CreateVideo(ctx, soraReq)
	if err != nil {
		log.Printf("Failed to create video: %v", err)
		h.sendError(w, fmt.Sprintf("Failed to generate video: %v", err), http.StatusInternalServerError)
		return
	}

	// Store video in database
	if err := h.storage.SaveVideo(video); err != nil {
		log.Printf("Failed to save video: %v", err)
	}

	h.sendSuccess(w, video)
}

// HandleGetVideo retrieves video status
func (h *Handler) HandleGetVideo(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	videoID := vars["id"]

	if videoID == "" {
		h.sendError(w, "Video ID is required", http.StatusBadRequest)
		return
	}

	// Get video from storage first
	video, err := h.storage.GetVideo(videoID)
	if err == nil && video != nil {
		h.sendSuccess(w, video)
		return
	}

	// If not in storage, fetch from API
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	video, err = h.soraClient.GetVideoStatus(ctx, videoID)
	if err != nil {
		h.sendError(w, fmt.Sprintf("Failed to get video: %v", err), http.StatusInternalServerError)
		return
	}

	// Update storage
	if err := h.storage.SaveVideo(video); err != nil {
		log.Printf("Failed to update video in storage: %v", err)
	}

	h.sendSuccess(w, video)
}

// HandleListVideos lists all videos
func (h *Handler) HandleListVideos(w http.ResponseWriter, r *http.Request) {
	// Get videos from storage
	videos, err := h.storage.ListVideos(50)
	if err != nil {
		h.sendError(w, "Failed to list videos", http.StatusInternalServerError)
		return
	}

	h.sendSuccess(w, videos)
}

// HandleCancelVideo cancels a video generation
func (h *Handler) HandleCancelVideo(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	videoID := vars["id"]

	if videoID == "" {
		h.sendError(w, "Video ID is required", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := h.soraClient.CancelVideo(ctx, videoID); err != nil {
		h.sendError(w, fmt.Sprintf("Failed to cancel video: %v", err), http.StatusInternalServerError)
		return
	}

	// Update status in storage
	if err := h.storage.UpdateVideoStatus(videoID, "cancelled"); err != nil {
		log.Printf("Failed to update video status: %v", err)
	}

	h.sendSuccess(w, map[string]string{"message": "Video cancelled successfully"})
}

// HandleWebSocket handles WebSocket connections for real-time updates
func (h *Handler) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("Failed to upgrade connection: %v", err)
		return
	}
	defer conn.Close()

	// Send initial connection success
	conn.WriteJSON(map[string]string{"type": "connected", "message": "WebSocket connected"})

	// Handle messages
	for {
		var msg map[string]interface{}
		if err := conn.ReadJSON(&msg); err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		// Handle different message types
		msgType, ok := msg["type"].(string)
		if !ok {
			continue
		}

		switch msgType {
		case "ping":
			conn.WriteJSON(map[string]string{"type": "pong"})
		case "status":
			videoID, ok := msg["video_id"].(string)
			if ok {
				video, err := h.storage.GetVideo(videoID)
				if err == nil {
					conn.WriteJSON(map[string]interface{}{
						"type":  "status_update",
						"video": video,
					})
				}
			}
		}
	}
}

// HandleHealth returns the health status
func (h *Handler) HandleHealth(w http.ResponseWriter, r *http.Request) {
	h.sendSuccess(w, map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now().Unix(),
		"version":   "1.0.0",
	})
}

// Helper functions
func (h *Handler) sendSuccess(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(APIResponse{
		Success: true,
		Data:    data,
	})
}

func (h *Handler) sendError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(APIResponse{
		Success: false,
		Error:   message,
	})
}

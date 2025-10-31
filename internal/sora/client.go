package sora

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// SoraClient defines the interface for interacting with Sora API
type SoraClient interface {
	CreateVideo(ctx context.Context, req *VideoRequest) (*VideoResponse, error)
	GetVideoStatus(ctx context.Context, videoID string) (*VideoResponse, error)
	ListVideos(ctx context.Context, limit int) ([]*VideoResponse, error)
	CancelVideo(ctx context.Context, videoID string) error
}

type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

// VideoRequest represents a request to generate a video
type VideoRequest struct {
	Model       string  `json:"model"`
	Prompt      string  `json:"prompt"`
	Duration    int     `json:"duration,omitempty"`    // Duration in seconds
	Resolution  string  `json:"resolution,omitempty"`  // e.g., "1920x1080", "1280x720"
	AspectRatio string  `json:"aspect_ratio,omitempty"` // e.g., "16:9", "1:1", "9:16"
	FPS         int     `json:"fps,omitempty"`          // Frames per second
	Style       string  `json:"style,omitempty"`        // e.g., "realistic", "animated", "artistic"
	ImageURL    string  `json:"image_url,omitempty"`    // For image-to-video generation
}

// VideoResponse represents the response from video generation
type VideoResponse struct {
	ID          string    `json:"id"`
	Object      string    `json:"object,omitempty"` // "video"
	Created     int64     `json:"created,omitempty"`
	Model       string    `json:"model,omitempty"`
	Status      string    `json:"status"` // "pending", "processing", "completed", "failed"
	VideoURL    string    `json:"video_url,omitempty"`
	URL         string    `json:"url,omitempty"` // OpenAI uses "url" field
	ThumbnailURL string   `json:"thumbnail_url,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Error       string    `json:"error,omitempty"`
	Progress    int       `json:"progress,omitempty"` // 0-100
	Duration    int       `json:"duration,omitempty"`
	Resolution  string    `json:"resolution,omitempty"`
}

// NewClient creates a new Sora API client
func NewClient(apiKey string) *Client {
	return &Client{
		apiKey:  apiKey,
		baseURL: "https://api.openai.com/v1",
		httpClient: &http.Client{
			Timeout: 120 * time.Second, // Longer timeout for video generation
		},
	}
}

// CreateVideo generates a new video based on the request
func (c *Client) CreateVideo(ctx context.Context, req *VideoRequest) (*VideoResponse, error) {
	// Set default values if not provided
	if req.Model == "" {
		req.Model = "sora-2" // Use "sora-2" as the model name per OpenAI docs
	}
	
	// Create request body - using the correct structure per OpenAI API
	requestBody := map[string]interface{}{
		"model":  req.Model,
		"prompt": req.Prompt,
	}
	
	// Add optional parameters (only those supported by OpenAI Sora API)
	// Note: The actual Sora API may not support all these parameters yet
	// Only add parameters that are known to work
	if req.ImageURL != "" {
		requestBody["image"] = req.ImageURL
	}

	// Create request body
	body, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request - using the correct endpoint per OpenAI docs
	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/videos", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	httpReq.Header.Set("Content-Type", "application/json")

	// Send request
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// Read response
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// Handle errors
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		var errorResp struct {
			Error struct {
				Message string `json:"message"`
				Type    string `json:"type"`
			} `json:"error"`
		}
		if err := json.Unmarshal(respBody, &errorResp); err == nil && errorResp.Error.Message != "" {
			return nil, fmt.Errorf("API error: %s", errorResp.Error.Message)
		}
		return nil, fmt.Errorf("API error: status code %d", resp.StatusCode)
	}

	// Parse response
	var videoResp VideoResponse
	if err := json.Unmarshal(respBody, &videoResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}
	
	// Map URL field to VideoURL for consistency
	if videoResp.URL != "" && videoResp.VideoURL == "" {
		videoResp.VideoURL = videoResp.URL
	}
	
	// Set timestamps if not provided
	if videoResp.Created > 0 && videoResp.CreatedAt.IsZero() {
		videoResp.CreatedAt = time.Unix(videoResp.Created, 0)
		videoResp.UpdatedAt = videoResp.CreatedAt
	}

	return &videoResp, nil
}

// GetVideoStatus checks the status of a video generation
func (c *Client) GetVideoStatus(ctx context.Context, videoID string) (*VideoResponse, error) {
	// Create HTTP request - using the correct endpoint per OpenAI docs
	httpReq, err := http.NewRequestWithContext(ctx, "GET", c.baseURL+"/videos/"+videoID, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	httpReq.Header.Set("Content-Type", "application/json")

	// Send request
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// Read response
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// Handle errors
	if resp.StatusCode != http.StatusOK {
		var errorResp struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal(respBody, &errorResp); err == nil && errorResp.Error.Message != "" {
			return nil, fmt.Errorf("API error: %s", errorResp.Error.Message)
		}
		return nil, fmt.Errorf("API error: status code %d", resp.StatusCode)
	}

	// Parse response
	var videoResp VideoResponse
	if err := json.Unmarshal(respBody, &videoResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}
	
	// Map URL field to VideoURL for consistency
	if videoResp.URL != "" && videoResp.VideoURL == "" {
		videoResp.VideoURL = videoResp.URL
	}
	
	// Set timestamps if not provided
	if videoResp.Created > 0 && videoResp.CreatedAt.IsZero() {
		videoResp.CreatedAt = time.Unix(videoResp.Created, 0)
		videoResp.UpdatedAt = videoResp.CreatedAt
	}

	return &videoResp, nil
}

// ListVideos lists all generated videos
func (c *Client) ListVideos(ctx context.Context, limit int) ([]*VideoResponse, error) {
	// Create HTTP request - using the correct endpoint per OpenAI docs
	url := fmt.Sprintf("%s/videos?limit=%d", c.baseURL, limit)
	httpReq, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	httpReq.Header.Set("Content-Type", "application/json")

	// Send request
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// Read response
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// Handle errors
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error: status code %d", resp.StatusCode)
	}

	// Parse response
	var listResp struct {
		Data []*VideoResponse `json:"data"`
	}
	if err := json.Unmarshal(respBody, &listResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return listResp.Data, nil
}

// CancelVideo cancels a video generation
func (c *Client) CancelVideo(ctx context.Context, videoID string) error {
	// Create HTTP request - using the correct endpoint per OpenAI docs
	httpReq, err := http.NewRequestWithContext(ctx, "DELETE", c.baseURL+"/videos/"+videoID, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)

	// Send request
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// Check status
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("failed to cancel video: status code %d", resp.StatusCode)
	}

	return nil
}

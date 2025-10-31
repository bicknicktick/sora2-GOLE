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

const (
	replicateAPIURL = "https://api.replicate.com/v1"
	soraModelID     = "openai/sora-2"
	soraProModelID  = "openai/sora-2-pro"
)

// ReplicateClient implements the SoraClient interface using Replicate API
type ReplicateClient struct {
	apiToken   string
	baseURL    string
	httpClient *http.Client
	usePro     bool
}

// NewReplicateClient creates a new Replicate API client for Sora 2
func NewReplicateClient(apiToken string, usePro bool) *ReplicateClient {
	return &ReplicateClient{
		apiToken: apiToken,
		baseURL:  replicateAPIURL,
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
		usePro: usePro,
	}
}

// ReplicatePredictionRequest for creating a prediction
type ReplicatePredictionRequest struct {
	Version string                 `json:"version,omitempty"`
	Input   map[string]interface{} `json:"input"`
	Webhook string                 `json:"webhook,omitempty"`
}

// ReplicatePredictionResponse from Replicate API
type ReplicatePredictionResponse struct {
	ID          string                 `json:"id"`
	Version     string                 `json:"version"`
	URLs        ReplicateURLs          `json:"urls"`
	CreatedAt   string                 `json:"created_at"`
	StartedAt   *string                `json:"started_at"`
	CompletedAt *string                `json:"completed_at"`
	Status      string                 `json:"status"` // starting, processing, succeeded, failed, canceled
	Input       map[string]interface{} `json:"input"`
	Output      interface{}            `json:"output"`
	Error       interface{}            `json:"error"`
	Logs        string                 `json:"logs"`
	Metrics     map[string]interface{} `json:"metrics"`
}

// ReplicateURLs contains URLs for the prediction
type ReplicateURLs struct {
	Get    string `json:"get"`
	Cancel string `json:"cancel"`
}

// CreateVideo generates a new video using Replicate's Sora 2 API
func (c *ReplicateClient) CreateVideo(ctx context.Context, req *VideoRequest) (*VideoResponse, error) {
	// Prepare the input for Replicate
	input := map[string]interface{}{
		"prompt": req.Prompt,
	}
	
	// Add optional parameters if provided
	if req.Duration > 0 {
		input["duration"] = req.Duration
	}
	if req.AspectRatio != "" {
		input["aspect_ratio"] = req.AspectRatio
	}
	if req.Resolution != "" {
		input["resolution"] = req.Resolution
	}
	if req.FPS > 0 {
		input["fps"] = req.FPS
	}
	if req.Style != "" {
		input["style"] = req.Style
	}
	if req.ImageURL != "" {
		input["image"] = req.ImageURL
	}

	// Choose model based on quality preference
	modelID := soraModelID
	if c.usePro {
		modelID = soraProModelID
	}

	// Create prediction request
	predReq := ReplicatePredictionRequest{
		Version: modelID,
		Input:   input,
	}

	// Send request to Replicate
	body, err := json.Marshal(predReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/predictions", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Authorization", "Token "+c.apiToken)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(respBody))
	}

	var prediction ReplicatePredictionResponse
	if err := json.Unmarshal(respBody, &prediction); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	// Convert to our VideoResponse format
	return c.convertToVideoResponse(&prediction), nil
}

// GetVideoStatus checks the status of a video generation
func (c *ReplicateClient) GetVideoStatus(ctx context.Context, videoID string) (*VideoResponse, error) {
	httpReq, err := http.NewRequestWithContext(ctx, "GET", c.baseURL+"/predictions/"+videoID, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Authorization", "Token "+c.apiToken)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(respBody))
	}

	var prediction ReplicatePredictionResponse
	if err := json.Unmarshal(respBody, &prediction); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return c.convertToVideoResponse(&prediction), nil
}

// ListVideos is not directly supported by Replicate API
// You would need to implement your own tracking
func (c *ReplicateClient) ListVideos(ctx context.Context, limit int) ([]*VideoResponse, error) {
	// Replicate doesn't provide a list endpoint for predictions
	// You would need to track video IDs in your own storage
	return []*VideoResponse{}, nil
}

// CancelVideo cancels a video generation
func (c *ReplicateClient) CancelVideo(ctx context.Context, videoID string) error {
	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/predictions/"+videoID+"/cancel", nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Authorization", "Token "+c.apiToken)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to cancel video (status %d): %s", resp.StatusCode, string(body))
	}

	return nil
}

// convertToVideoResponse converts Replicate prediction to our VideoResponse format
func (c *ReplicateClient) convertToVideoResponse(pred *ReplicatePredictionResponse) *VideoResponse {
	resp := &VideoResponse{
		ID:        pred.ID,
		CreatedAt: parseTime(pred.CreatedAt),
		UpdatedAt: time.Now(),
	}

	// Map Replicate status to our status
	switch pred.Status {
	case "starting", "processing":
		resp.Status = "processing"
		// Estimate progress based on started time
		if pred.StartedAt != nil {
			startTime := parseTime(*pred.StartedAt)
			elapsed := time.Since(startTime).Seconds()
			// Rough estimate: assume 30 seconds for a typical video
			progress := int(elapsed / 30 * 100)
			if progress > 95 {
				progress = 95
			}
			resp.Progress = progress
		}
	case "succeeded":
		resp.Status = "completed"
		resp.Progress = 100
		// Extract video URL from output
		if output, ok := pred.Output.(string); ok {
			resp.VideoURL = output
		} else if output, ok := pred.Output.(map[string]interface{}); ok {
			if videoURL, ok := output["video_url"].(string); ok {
				resp.VideoURL = videoURL
			}
			if thumbnailURL, ok := output["thumbnail_url"].(string); ok {
				resp.ThumbnailURL = thumbnailURL
			}
		}
	case "failed":
		resp.Status = "failed"
		if pred.Error != nil {
			resp.Error = fmt.Sprintf("%v", pred.Error)
		}
	case "canceled":
		resp.Status = "cancelled"
	default:
		resp.Status = pred.Status
	}

	// Extract input parameters (pred.Input is already map[string]interface{})
	if pred.Input != nil {
		if duration, ok := pred.Input["duration"].(float64); ok {
			resp.Duration = int(duration)
		}
		if resolution, ok := pred.Input["resolution"].(string); ok {
			resp.Resolution = resolution
		}
	}

	return resp
}

func parseTime(timeStr string) time.Time {
	t, err := time.Parse(time.RFC3339, timeStr)
	if err != nil {
		return time.Now()
	}
	return t
}

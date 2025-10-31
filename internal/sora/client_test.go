package sora

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewClient(t *testing.T) {
	apiKey := "test-api-key"
	client := NewClient(apiKey)
	
	assert.NotNil(t, client)
	assert.Equal(t, apiKey, client.apiKey)
	assert.Equal(t, "https://api.openai.com/v1", client.baseURL)
	assert.NotNil(t, client.httpClient)
}

func TestCreateVideo_Success(t *testing.T) {
	// Create test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		assert.Equal(t, "POST", r.Method)
		assert.Equal(t, "/v1/video/generations", r.URL.Path)
		assert.Equal(t, "Bearer test-key", r.Header.Get("Authorization"))
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
		
		// Decode request body
		var req VideoRequest
		err := json.NewDecoder(r.Body).Decode(&req)
		require.NoError(t, err)
		
		assert.Equal(t, "sora-1.0-preview", req.Model)
		assert.Equal(t, "A beautiful sunset over mountains", req.Prompt)
		assert.Equal(t, 10, req.Duration)
		assert.Equal(t, "1920x1080", req.Resolution)
		
		// Send response
		resp := VideoResponse{
			ID:         "video-123",
			Status:     "processing",
			CreatedAt:  time.Now(),
			UpdatedAt:  time.Now(),
			Duration:   10,
			Resolution: "1920x1080",
		}
		
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()
	
	// Create client with test server
	client := NewClient("test-key")
	client.baseURL = server.URL + "/v1"
	
	// Test video creation
	ctx := context.Background()
	req := &VideoRequest{
		Prompt:     "A beautiful sunset over mountains",
		Duration:   10,
		Resolution: "1920x1080",
	}
	
	resp, err := client.CreateVideo(ctx, req)
	
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, "video-123", resp.ID)
	assert.Equal(t, "processing", resp.Status)
	assert.Equal(t, 10, resp.Duration)
	assert.Equal(t, "1920x1080", resp.Resolution)
}

func TestCreateVideo_DefaultValues(t *testing.T) {
	// Create test server that captures the request
	var capturedReq VideoRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewDecoder(r.Body).Decode(&capturedReq)
		
		resp := VideoResponse{
			ID:     "video-456",
			Status: "processing",
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()
	
	client := NewClient("test-key")
	client.baseURL = server.URL + "/v1"
	
	// Test with minimal request
	ctx := context.Background()
	req := &VideoRequest{
		Prompt: "Test prompt",
	}
	
	resp, err := client.CreateVideo(ctx, req)
	
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	
	// Check default values were set
	assert.Equal(t, "sora-1.0-preview", capturedReq.Model)
	assert.Equal(t, 5, capturedReq.Duration)
	assert.Equal(t, "1920x1080", capturedReq.Resolution)
	assert.Equal(t, "16:9", capturedReq.AspectRatio)
	assert.Equal(t, 30, capturedReq.FPS)
}

func TestCreateVideo_APIError(t *testing.T) {
	// Create test server that returns an error
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		errorResp := map[string]interface{}{
			"error": map[string]string{
				"message": "Invalid API key",
				"type":    "invalid_request_error",
			},
		}
		
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(errorResp)
	}))
	defer server.Close()
	
	client := NewClient("invalid-key")
	client.baseURL = server.URL + "/v1"
	
	ctx := context.Background()
	req := &VideoRequest{
		Prompt: "Test",
	}
	
	resp, err := client.CreateVideo(ctx, req)
	
	assert.Error(t, err)
	assert.Nil(t, resp)
	assert.Contains(t, err.Error(), "Invalid API key")
}

func TestGetVideoStatus_Success(t *testing.T) {
	// Create test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "GET", r.Method)
		assert.Equal(t, "/v1/video/generations/video-789", r.URL.Path)
		
		resp := VideoResponse{
			ID:          "video-789",
			Status:      "completed",
			VideoURL:    "https://example.com/video.mp4",
			ThumbnailURL: "https://example.com/thumb.jpg",
			Progress:    100,
		}
		
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()
	
	client := NewClient("test-key")
	client.baseURL = server.URL + "/v1"
	
	ctx := context.Background()
	resp, err := client.GetVideoStatus(ctx, "video-789")
	
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, "video-789", resp.ID)
	assert.Equal(t, "completed", resp.Status)
	assert.Equal(t, "https://example.com/video.mp4", resp.VideoURL)
	assert.Equal(t, 100, resp.Progress)
}

func TestListVideos_Success(t *testing.T) {
	// Create test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "GET", r.Method)
		assert.Contains(t, r.URL.Path, "/video/generations")
		assert.Equal(t, "10", r.URL.Query().Get("limit"))
		
		resp := map[string]interface{}{
			"data": []VideoResponse{
				{
					ID:     "video-1",
					Status: "completed",
				},
				{
					ID:     "video-2",
					Status: "processing",
				},
			},
		}
		
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()
	
	client := NewClient("test-key")
	client.baseURL = server.URL + "/v1"
	
	ctx := context.Background()
	videos, err := client.ListVideos(ctx, 10)
	
	assert.NoError(t, err)
	assert.NotNil(t, videos)
	assert.Len(t, videos, 2)
	assert.Equal(t, "video-1", videos[0].ID)
	assert.Equal(t, "completed", videos[0].Status)
	assert.Equal(t, "video-2", videos[1].ID)
	assert.Equal(t, "processing", videos[1].Status)
}

func TestCancelVideo_Success(t *testing.T) {
	// Create test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "DELETE", r.Method)
		assert.Equal(t, "/v1/video/generations/video-cancel", r.URL.Path)
		
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	
	client := NewClient("test-key")
	client.baseURL = server.URL + "/v1"
	
	ctx := context.Background()
	err := client.CancelVideo(ctx, "video-cancel")
	
	assert.NoError(t, err)
}

func TestCancelVideo_Error(t *testing.T) {
	// Create test server that returns an error
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()
	
	client := NewClient("test-key")
	client.baseURL = server.URL + "/v1"
	
	ctx := context.Background()
	err := client.CancelVideo(ctx, "nonexistent")
	
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to cancel video")
}

func TestContextTimeout(t *testing.T) {
	// Create a server that delays response
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	
	client := NewClient("test-key")
	client.baseURL = server.URL + "/v1"
	
	// Create context with short timeout
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	
	req := &VideoRequest{
		Prompt: "Test",
	}
	
	resp, err := client.CreateVideo(ctx, req)
	
	assert.Error(t, err)
	assert.Nil(t, resp)
	assert.Contains(t, err.Error(), "context deadline exceeded")
}

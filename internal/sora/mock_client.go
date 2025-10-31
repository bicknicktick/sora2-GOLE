package sora

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// MockClient implements the SoraClient interface with simulated responses
type MockClient struct {
	videos map[string]*VideoResponse
	mu     sync.RWMutex
}

// NewMockClient creates a new mock Sora API client for testing
func NewMockClient() *MockClient {
	return &MockClient{
		videos: make(map[string]*VideoResponse),
	}
}

// CreateVideo simulates video generation
func (c *MockClient) CreateVideo(ctx context.Context, req *VideoRequest) (*VideoResponse, error) {
	// Validate request
	if req.Prompt == "" {
		return nil, fmt.Errorf("prompt is required")
	}

	// Generate a unique ID
	videoID := fmt.Sprintf("mock-%d-%d", time.Now().Unix(), rand.Intn(10000))

	// Create mock response
	video := &VideoResponse{
		ID:         videoID,
		Status:     "processing",
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
		Duration:   req.Duration,
		Resolution: req.Resolution,
		Progress:   0,
	}

	// Store the video
	c.mu.Lock()
	c.videos[videoID] = video
	c.mu.Unlock()

	// Simulate processing in background
	go c.simulateProcessing(videoID)

	return video, nil
}

// GetVideoStatus returns the status of a mock video
func (c *MockClient) GetVideoStatus(ctx context.Context, videoID string) (*VideoResponse, error) {
	c.mu.RLock()
	video, exists := c.videos[videoID]
	c.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("video not found")
	}

	return video, nil
}

// ListVideos returns all mock videos
func (c *MockClient) ListVideos(ctx context.Context, limit int) ([]*VideoResponse, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	videos := make([]*VideoResponse, 0, len(c.videos))
	for _, video := range c.videos {
		videos = append(videos, video)
		if len(videos) >= limit {
			break
		}
	}

	// Sort by creation date (newest first)
	for i := 0; i < len(videos)-1; i++ {
		for j := i + 1; j < len(videos); j++ {
			if videos[i].CreatedAt.Before(videos[j].CreatedAt) {
				videos[i], videos[j] = videos[j], videos[i]
			}
		}
	}

	return videos, nil
}

// CancelVideo cancels a mock video generation
func (c *MockClient) CancelVideo(ctx context.Context, videoID string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	video, exists := c.videos[videoID]
	if !exists {
		return fmt.Errorf("video not found")
	}

	video.Status = "cancelled"
	video.UpdatedAt = time.Now()
	
	return nil
}

// simulateProcessing simulates the video generation process
func (c *MockClient) simulateProcessing(videoID string) {
	// Simulate processing stages
	stages := []struct {
		progress int
		delay    time.Duration
	}{
		{10, 1 * time.Second},
		{25, 2 * time.Second},
		{40, 2 * time.Second},
		{60, 3 * time.Second},
		{80, 2 * time.Second},
		{95, 1 * time.Second},
		{100, 1 * time.Second},
	}

	for _, stage := range stages {
		time.Sleep(stage.delay)

		c.mu.Lock()
		video, exists := c.videos[videoID]
		if !exists || video.Status == "cancelled" {
			c.mu.Unlock()
			return
		}

		video.Progress = stage.progress
		video.UpdatedAt = time.Now()

		// Mark as completed when reaching 100%
		if stage.progress == 100 {
			video.Status = "completed"
			video.VideoURL = fmt.Sprintf("https://mock-cdn.example.com/videos/%s.mp4", videoID)
			video.ThumbnailURL = fmt.Sprintf("https://mock-cdn.example.com/thumbnails/%s.jpg", videoID)
		}

		c.mu.Unlock()
	}
}

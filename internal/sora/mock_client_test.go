package sora

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMockClient_CreateVideo_TextToVideo(t *testing.T) {
	// Setup
	client := NewMockClient()
	ctx := context.Background()

	// Test cases for text-to-video
	testCases := []struct {
		name        string
		request     *VideoRequest
		expectError bool
		errorMsg    string
	}{
		{
			name: "Valid text-to-video request",
			request: &VideoRequest{
				Prompt:      "A beautiful sunset over mountains",
				Duration:    10,
				Resolution:  "1920x1080",
				AspectRatio: "16:9",
				FPS:         30,
				Style:       "realistic",
			},
			expectError: false,
		},
		{
			name: "Minimal text-to-video request",
			request: &VideoRequest{
				Prompt: "Ocean waves",
			},
			expectError: false,
		},
		{
			name: "Artistic style video",
			request: &VideoRequest{
				Prompt:      "Abstract art in motion",
				Duration:    5,
				Resolution:  "1280x720",
				AspectRatio: "1:1",
				FPS:         24,
				Style:       "artistic",
			},
			expectError: false,
		},
		{
			name: "Documentary style video",
			request: &VideoRequest{
				Prompt:      "Wildlife in the Amazon rainforest",
				Duration:    30,
				Resolution:  "3840x2160",
				AspectRatio: "16:9",
				FPS:         60,
				Style:       "documentary",
			},
			expectError: false,
		},
		{
			name: "Vertical video for mobile",
			request: &VideoRequest{
				Prompt:      "City lights at night",
				Duration:    15,
				Resolution:  "1080x1920",
				AspectRatio: "9:16",
				FPS:         30,
				Style:       "cinematic",
			},
			expectError: false,
		},
		{
			name: "Empty prompt (should fail)",
			request: &VideoRequest{
				Duration:   10,
				Resolution: "1920x1080",
			},
			expectError: true,
			errorMsg:    "prompt is required",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Execute
			response, err := client.CreateVideo(ctx, tc.request)

			// Assert
			if tc.expectError {
				assert.Error(t, err)
				assert.Nil(t, response)
				if tc.errorMsg != "" {
					assert.Contains(t, err.Error(), tc.errorMsg)
				}
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, response)
				assert.NotEmpty(t, response.ID)
				assert.Equal(t, "processing", response.Status)
				assert.NotZero(t, response.CreatedAt)
				assert.NotZero(t, response.UpdatedAt)
				
				if tc.request.Duration != 0 {
					assert.Equal(t, tc.request.Duration, response.Duration)
				}
				if tc.request.Resolution != "" {
					assert.Equal(t, tc.request.Resolution, response.Resolution)
				}
			}
		})
	}
}

func TestMockClient_ProcessingSimulation(t *testing.T) {
	// Setup
	client := NewMockClient()
	ctx := context.Background()

	// Create a video
	req := &VideoRequest{
		Prompt:     "Test video for processing simulation",
		Duration:   5,
		Resolution: "1920x1080",
	}

	response, err := client.CreateVideo(ctx, req)
	require.NoError(t, err)
	require.NotNil(t, response)

	videoID := response.ID
	originalTime := response.CreatedAt
	
	// Check initial status
	assert.Equal(t, "processing", response.Status)
	assert.Equal(t, 0, response.Progress)

	// Wait and check progress updates
	time.Sleep(3 * time.Second)
	
	status, err := client.GetVideoStatus(ctx, videoID)
	assert.NoError(t, err)
	assert.NotNil(t, status)
	assert.True(t, status.Progress > 0, "Progress should have increased")
	assert.True(t, status.UpdatedAt.After(originalTime) || status.UpdatedAt.Equal(originalTime), 
		"UpdatedAt should be after or equal to creation time")

	// Wait for completion
	time.Sleep(10 * time.Second)
	
	finalStatus, err := client.GetVideoStatus(ctx, videoID)
	assert.NoError(t, err)
	assert.NotNil(t, finalStatus)
	assert.Equal(t, "completed", finalStatus.Status)
	assert.Equal(t, 100, finalStatus.Progress)
	assert.NotEmpty(t, finalStatus.VideoURL)
	assert.NotEmpty(t, finalStatus.ThumbnailURL)
}

func TestMockClient_CancelVideo(t *testing.T) {
	// Setup
	client := NewMockClient()
	ctx := context.Background()

	// Create a video
	req := &VideoRequest{
		Prompt:     "Video to be cancelled",
		Duration:   10,
		Resolution: "1920x1080",
	}

	response, err := client.CreateVideo(ctx, req)
	require.NoError(t, err)
	require.NotNil(t, response)

	videoID := response.ID

	// Cancel the video
	err = client.CancelVideo(ctx, videoID)
	assert.NoError(t, err)

	// Check status after cancellation
	status, err := client.GetVideoStatus(ctx, videoID)
	assert.NoError(t, err)
	assert.NotNil(t, status)
	assert.Equal(t, "cancelled", status.Status)
}

func TestMockClient_ListVideos(t *testing.T) {
	// Setup
	client := NewMockClient()
	ctx := context.Background()

	// Create multiple videos
	prompts := []string{
		"First video",
		"Second video",
		"Third video",
		"Fourth video",
		"Fifth video",
	}

	videoIDs := make([]string, 0, len(prompts))
	for _, prompt := range prompts {
		req := &VideoRequest{
			Prompt: prompt,
		}
		response, err := client.CreateVideo(ctx, req)
		require.NoError(t, err)
		videoIDs = append(videoIDs, response.ID)
		time.Sleep(100 * time.Millisecond) // Small delay to ensure different timestamps
	}

	// List all videos
	videos, err := client.ListVideos(ctx, 10)
	assert.NoError(t, err)
	assert.Len(t, videos, 5)

	// Check ordering (newest first)
	for i := 0; i < len(videos)-1; i++ {
		assert.True(t, videos[i].CreatedAt.After(videos[i+1].CreatedAt) || 
			videos[i].CreatedAt.Equal(videos[i+1].CreatedAt),
			"Videos should be ordered newest first")
	}

	// List with limit
	limitedVideos, err := client.ListVideos(ctx, 3)
	assert.NoError(t, err)
	assert.Len(t, limitedVideos, 3)
}

func TestMockClient_ConcurrentOperations(t *testing.T) {
	// Setup
	client := NewMockClient()
	ctx := context.Background()

	// Create multiple videos concurrently
	numVideos := 10
	done := make(chan string, numVideos)
	errors := make(chan error, numVideos)

	for i := 0; i < numVideos; i++ {
		go func(index int) {
			req := &VideoRequest{
				Prompt:     fmt.Sprintf("Concurrent video %d", index),
				Duration:   5,
				Resolution: "1920x1080",
			}
			
			response, err := client.CreateVideo(ctx, req)
			if err != nil {
				errors <- err
			} else {
				done <- response.ID
			}
		}(i)
	}

	// Collect results
	videoIDs := make([]string, 0, numVideos)
	for i := 0; i < numVideos; i++ {
		select {
		case videoID := <-done:
			videoIDs = append(videoIDs, videoID)
		case err := <-errors:
			t.Fatalf("Concurrent creation failed: %v", err)
		case <-time.After(5 * time.Second):
			t.Fatal("Timeout waiting for concurrent operations")
		}
	}

	assert.Len(t, videoIDs, numVideos, "All videos should be created")

	// Verify all videos exist
	for _, videoID := range videoIDs {
		status, err := client.GetVideoStatus(ctx, videoID)
		assert.NoError(t, err)
		assert.NotNil(t, status)
		assert.NotEmpty(t, status.ID)
	}
}

func TestMockClient_NonExistentVideo(t *testing.T) {
	// Setup
	client := NewMockClient()
	ctx := context.Background()

	// Try to get status of non-existent video
	status, err := client.GetVideoStatus(ctx, "non-existent-id")
	assert.Error(t, err)
	assert.Nil(t, status)
	assert.Contains(t, err.Error(), "video not found")

	// Try to cancel non-existent video
	err = client.CancelVideo(ctx, "non-existent-id")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "video not found")
}

package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"sora2api-go/internal/sora"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewStorage(t *testing.T) {
	// Create temporary directory
	tempDir := t.TempDir()
	
	storage, err := NewStorage(tempDir)
	
	assert.NoError(t, err)
	assert.NotNil(t, storage)
	assert.Equal(t, tempDir, storage.dataDir)
	assert.NotNil(t, storage.videos)
}

func TestSaveAndGetVideo(t *testing.T) {
	tempDir := t.TempDir()
	storage, err := NewStorage(tempDir)
	require.NoError(t, err)
	
	// Create test video
	video := &sora.VideoResponse{
		ID:          "test-video-1",
		Status:      "processing",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		Duration:    10,
		Resolution:  "1920x1080",
		Progress:    50,
	}
	
	// Save video
	err = storage.SaveVideo(video)
	assert.NoError(t, err)
	
	// Verify file was created
	filename := filepath.Join(tempDir, "test-video-1.json")
	assert.FileExists(t, filename)
	
	// Get video
	retrieved, err := storage.GetVideo("test-video-1")
	assert.NoError(t, err)
	assert.NotNil(t, retrieved)
	assert.Equal(t, video.ID, retrieved.ID)
	assert.Equal(t, video.Status, retrieved.Status)
	assert.Equal(t, video.Duration, retrieved.Duration)
	assert.Equal(t, video.Progress, retrieved.Progress)
}

func TestGetVideo_NotFound(t *testing.T) {
	tempDir := t.TempDir()
	storage, err := NewStorage(tempDir)
	require.NoError(t, err)
	
	video, err := storage.GetVideo("nonexistent")
	
	assert.Error(t, err)
	assert.Nil(t, video)
	assert.Contains(t, err.Error(), "video not found")
}

func TestListVideos(t *testing.T) {
	tempDir := t.TempDir()
	storage, err := NewStorage(tempDir)
	require.NoError(t, err)
	
	// Save multiple videos with different timestamps
	videos := []*sora.VideoResponse{
		{
			ID:        "video-1",
			Status:    "completed",
			CreatedAt: time.Now().Add(-2 * time.Hour),
		},
		{
			ID:        "video-2",
			Status:    "processing",
			CreatedAt: time.Now().Add(-1 * time.Hour),
		},
		{
			ID:        "video-3",
			Status:    "completed",
			CreatedAt: time.Now(),
		},
	}
	
	for _, v := range videos {
		err := storage.SaveVideo(v)
		require.NoError(t, err)
	}
	
	// List videos
	list, err := storage.ListVideos(10)
	assert.NoError(t, err)
	assert.Len(t, list, 3)
	
	// Verify ordering (newest first)
	assert.Equal(t, "video-3", list[0].ID)
	assert.Equal(t, "video-2", list[1].ID)
	assert.Equal(t, "video-1", list[2].ID)
}

func TestListVideos_Limit(t *testing.T) {
	tempDir := t.TempDir()
	storage, err := NewStorage(tempDir)
	require.NoError(t, err)
	
	// Save 5 videos
	for i := 1; i <= 5; i++ {
		video := &sora.VideoResponse{
			ID:        fmt.Sprintf("video-%d", i),
			Status:    "completed",
			CreatedAt: time.Now().Add(time.Duration(i) * time.Hour),
		}
		err := storage.SaveVideo(video)
		require.NoError(t, err)
	}
	
	// List with limit
	list, err := storage.ListVideos(3)
	assert.NoError(t, err)
	assert.Len(t, list, 3)
}

func TestUpdateVideoStatus(t *testing.T) {
	tempDir := t.TempDir()
	storage, err := NewStorage(tempDir)
	require.NoError(t, err)
	
	// Save initial video
	originalTime := time.Now()
	video := &sora.VideoResponse{
		ID:        "test-update",
		Status:    "processing",
		CreatedAt: originalTime,
		UpdatedAt: originalTime,
	}
	err = storage.SaveVideo(video)
	require.NoError(t, err)
	
	// Small delay to ensure UpdatedAt time difference
	time.Sleep(50 * time.Millisecond)
	
	// Update status
	err = storage.UpdateVideoStatus("test-update", "completed")
	assert.NoError(t, err)
	
	// Verify status was updated
	updated, err := storage.GetVideo("test-update")
	assert.NoError(t, err)
	assert.Equal(t, "completed", updated.Status)
	// Compare with the original time, not the potentially modified video object
	assert.True(t, updated.UpdatedAt.After(originalTime))
}

func TestUpdateVideoStatus_NotFound(t *testing.T) {
	tempDir := t.TempDir()
	storage, err := NewStorage(tempDir)
	require.NoError(t, err)
	
	err = storage.UpdateVideoStatus("nonexistent", "completed")
	
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "video not found")
}

func TestDeleteVideo(t *testing.T) {
	tempDir := t.TempDir()
	storage, err := NewStorage(tempDir)
	require.NoError(t, err)
	
	// Save video
	video := &sora.VideoResponse{
		ID:     "to-delete",
		Status: "completed",
	}
	err = storage.SaveVideo(video)
	require.NoError(t, err)
	
	// Verify file exists
	filename := filepath.Join(tempDir, "to-delete.json")
	assert.FileExists(t, filename)
	
	// Delete video
	err = storage.DeleteVideo("to-delete")
	assert.NoError(t, err)
	
	// Verify video is removed from memory
	_, err = storage.GetVideo("to-delete")
	assert.Error(t, err)
	
	// Verify file is deleted
	assert.NoFileExists(t, filename)
}

func TestGetStats(t *testing.T) {
	tempDir := t.TempDir()
	storage, err := NewStorage(tempDir)
	require.NoError(t, err)
	
	// Save videos with different statuses
	videos := []*sora.VideoResponse{
		{ID: "1", Status: "completed"},
		{ID: "2", Status: "completed"},
		{ID: "3", Status: "processing"},
		{ID: "4", Status: "failed"},
		{ID: "5", Status: "completed"},
	}
	
	for _, v := range videos {
		err := storage.SaveVideo(v)
		require.NoError(t, err)
	}
	
	// Get stats
	stats := storage.GetStats()
	
	assert.Equal(t, 5, stats["total_videos"])
	
	statuses := stats["statuses"].(map[string]int)
	assert.Equal(t, 3, statuses["completed"])
	assert.Equal(t, 1, statuses["processing"])
	assert.Equal(t, 1, statuses["failed"])
}

func TestLoadVideos(t *testing.T) {
	tempDir := t.TempDir()
	
	// Create some JSON files directly
	videos := []struct {
		id      string
		content string
	}{
		{
			id: "video-1",
			content: `{
				"id": "video-1",
				"status": "completed",
				"video_url": "https://example.com/video1.mp4"
			}`,
		},
		{
			id: "video-2",
			content: `{
				"id": "video-2",
				"status": "processing",
				"progress": 75
			}`,
		},
	}
	
	for _, v := range videos {
		filename := filepath.Join(tempDir, v.id+".json")
		err := os.WriteFile(filename, []byte(v.content), 0644)
		require.NoError(t, err)
	}
	
	// Create storage (should load existing files)
	storage, err := NewStorage(tempDir)
	assert.NoError(t, err)
	
	// Verify videos were loaded
	video1, err := storage.GetVideo("video-1")
	assert.NoError(t, err)
	assert.Equal(t, "completed", video1.Status)
	assert.Equal(t, "https://example.com/video1.mp4", video1.VideoURL)
	
	video2, err := storage.GetVideo("video-2")
	assert.NoError(t, err)
	assert.Equal(t, "processing", video2.Status)
	assert.Equal(t, 75, video2.Progress)
}

func TestLoadVideos_InvalidJSON(t *testing.T) {
	tempDir := t.TempDir()
	
	// Create invalid JSON file
	invalidFile := filepath.Join(tempDir, "invalid.json")
	err := os.WriteFile(invalidFile, []byte("not valid json"), 0644)
	require.NoError(t, err)
	
	// Create valid JSON file
	validFile := filepath.Join(tempDir, "valid.json")
	err = os.WriteFile(validFile, []byte(`{"id": "valid", "status": "completed"}`), 0644)
	require.NoError(t, err)
	
	// Storage should skip invalid files
	storage, err := NewStorage(tempDir)
	assert.NoError(t, err)
	
	// Should load valid file
	video, err := storage.GetVideo("valid")
	assert.NoError(t, err)
	assert.Equal(t, "completed", video.Status)
	
	// Should not have loaded invalid file
	_, err = storage.GetVideo("invalid")
	assert.Error(t, err)
}

func TestConcurrentAccess(t *testing.T) {
	tempDir := t.TempDir()
	storage, err := NewStorage(tempDir)
	require.NoError(t, err)
	
	// Concurrent writes
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func(id int) {
			video := &sora.VideoResponse{
				ID:     fmt.Sprintf("concurrent-%d", id),
				Status: "processing",
			}
			err := storage.SaveVideo(video)
			assert.NoError(t, err)
			done <- true
		}(i)
	}
	
	// Wait for all writes
	for i := 0; i < 10; i++ {
		<-done
	}
	
	// Verify all videos were saved
	list, err := storage.ListVideos(20)
	assert.NoError(t, err)
	assert.Len(t, list, 10)
	
	// Concurrent reads
	for i := 0; i < 10; i++ {
		go func(id int) {
			video, err := storage.GetVideo(fmt.Sprintf("concurrent-%d", id))
			assert.NoError(t, err)
			assert.NotNil(t, video)
			done <- true
		}(i)
	}
	
	// Wait for all reads
	for i := 0; i < 10; i++ {
		<-done
	}
}

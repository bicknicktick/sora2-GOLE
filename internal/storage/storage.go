package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"sora2api-go/internal/sora"
)

type Storage struct {
	dataDir string
	mu      sync.RWMutex
	videos  map[string]*sora.VideoResponse
}

func NewStorage(dataDir string) (*Storage, error) {
	// Create data directory if it doesn't exist
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create data directory: %w", err)
	}

	s := &Storage{
		dataDir: dataDir,
		videos:  make(map[string]*sora.VideoResponse),
	}

	// Load existing videos
	if err := s.loadVideos(); err != nil {
		return nil, fmt.Errorf("failed to load videos: %w", err)
	}

	return s, nil
}

// SaveVideo saves a video to storage
func (s *Storage) SaveVideo(video *sora.VideoResponse) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.videos[video.ID] = video

	// Save to file
	return s.saveToFile(video)
}

// GetVideo retrieves a video by ID
func (s *Storage) GetVideo(id string) (*sora.VideoResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	video, ok := s.videos[id]
	if !ok {
		return nil, fmt.Errorf("video not found")
	}

	return video, nil
}

// ListVideos returns all videos
func (s *Storage) ListVideos(limit int) ([]*sora.VideoResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	videos := make([]*sora.VideoResponse, 0, len(s.videos))
	for _, video := range s.videos {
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

// UpdateVideoStatus updates the status of a video
func (s *Storage) UpdateVideoStatus(id, status string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	video, ok := s.videos[id]
	if !ok {
		return fmt.Errorf("video not found")
	}

	video.Status = status
	video.UpdatedAt = time.Now()

	return s.saveToFile(video)
}

// DeleteVideo removes a video from storage
func (s *Storage) DeleteVideo(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.videos, id)

	// Remove file
	filename := filepath.Join(s.dataDir, id+".json")
	return os.Remove(filename)
}

// saveToFile saves a video to a JSON file
func (s *Storage) saveToFile(video *sora.VideoResponse) error {
	filename := filepath.Join(s.dataDir, video.ID+".json")
	data, err := json.MarshalIndent(video, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal video: %w", err)
	}

	return os.WriteFile(filename, data, 0644)
}

// loadVideos loads all videos from disk
func (s *Storage) loadVideos() error {
	files, err := os.ReadDir(s.dataDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // No data directory yet
		}
		return fmt.Errorf("failed to read data directory: %w", err)
	}

	for _, file := range files {
		if file.IsDir() || filepath.Ext(file.Name()) != ".json" {
			continue
		}

		filename := filepath.Join(s.dataDir, file.Name())
		data, err := os.ReadFile(filename)
		if err != nil {
			continue // Skip files that can't be read
		}

		var video sora.VideoResponse
		if err := json.Unmarshal(data, &video); err != nil {
			continue // Skip invalid JSON files
		}

		s.videos[video.ID] = &video
	}

	return nil
}

// GetStats returns storage statistics
func (s *Storage) GetStats() map[string]interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()

	stats := map[string]interface{}{
		"total_videos": len(s.videos),
		"statuses":     make(map[string]int),
	}

	statusCount := stats["statuses"].(map[string]int)
	for _, video := range s.videos {
		statusCount[video.Status]++
	}

	return stats
}

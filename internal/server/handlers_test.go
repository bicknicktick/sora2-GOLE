package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"sora2api-go/internal/sora"
	"sora2api-go/internal/storage"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Mock Sora Client
type mockSoraClient struct {
	createVideoFunc  func(ctx context.Context, req *sora.VideoRequest) (*sora.VideoResponse, error)
	getStatusFunc    func(ctx context.Context, id string) (*sora.VideoResponse, error)
	listVideosFunc   func(ctx context.Context, limit int) ([]*sora.VideoResponse, error)
	cancelVideoFunc  func(ctx context.Context, id string) error
}

func (m *mockSoraClient) CreateVideo(ctx context.Context, req *sora.VideoRequest) (*sora.VideoResponse, error) {
	if m.createVideoFunc != nil {
		return m.createVideoFunc(ctx, req)
	}
	return &sora.VideoResponse{
		ID:        "test-video-123",
		Status:    "processing",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}, nil
}

func (m *mockSoraClient) GetVideoStatus(ctx context.Context, id string) (*sora.VideoResponse, error) {
	if m.getStatusFunc != nil {
		return m.getStatusFunc(ctx, id)
	}
	return &sora.VideoResponse{
		ID:     id,
		Status: "completed",
	}, nil
}

func (m *mockSoraClient) ListVideos(ctx context.Context, limit int) ([]*sora.VideoResponse, error) {
	if m.listVideosFunc != nil {
		return m.listVideosFunc(ctx, limit)
	}
	return []*sora.VideoResponse{}, nil
}

func (m *mockSoraClient) CancelVideo(ctx context.Context, id string) error {
	if m.cancelVideoFunc != nil {
		return m.cancelVideoFunc(ctx, id)
	}
	return nil
}

func TestHandleCreateVideo_Success(t *testing.T) {
	// Setup
	tempDir := t.TempDir()
	store, err := storage.NewStorage(tempDir)
	require.NoError(t, err)
	
	mockClient := &mockSoraClient{}
	handler := NewHandler(mockClient, store)
	
	// Create request
	reqBody := CreateVideoRequest{
		Prompt:      "A beautiful sunset",
		Duration:    10,
		Resolution:  "1920x1080",
		AspectRatio: "16:9",
		FPS:         30,
		Style:       "realistic",
	}
	
	body, err := json.Marshal(reqBody)
	require.NoError(t, err)
	
	req := httptest.NewRequest("POST", "/api/videos", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	
	// Execute
	handler.HandleCreateVideo(rec, req)
	
	// Assert
	assert.Equal(t, http.StatusOK, rec.Code)
	
	var resp APIResponse
	err = json.NewDecoder(rec.Body).Decode(&resp)
	require.NoError(t, err)
	
	assert.True(t, resp.Success)
	assert.NotNil(t, resp.Data)
	
	// Check that video was stored
	videoData := resp.Data.(map[string]interface{})
	videoID := videoData["id"].(string)
	storedVideo, err := store.GetVideo(videoID)
	assert.NoError(t, err)
	assert.NotNil(t, storedVideo)
}

func TestHandleCreateVideo_InvalidRequest(t *testing.T) {
	// Setup
	tempDir := t.TempDir()
	store, err := storage.NewStorage(tempDir)
	require.NoError(t, err)
	
	mockClient := &mockSoraClient{}
	handler := NewHandler(mockClient, store)
	
	// Create invalid request (missing prompt)
	reqBody := CreateVideoRequest{
		Duration: 10,
	}
	
	body, err := json.Marshal(reqBody)
	require.NoError(t, err)
	
	req := httptest.NewRequest("POST", "/api/videos", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	
	// Execute
	handler.HandleCreateVideo(rec, req)
	
	// Assert
	assert.Equal(t, http.StatusBadRequest, rec.Code)
	
	var resp APIResponse
	err = json.NewDecoder(rec.Body).Decode(&resp)
	require.NoError(t, err)
	
	assert.False(t, resp.Success)
	assert.Contains(t, resp.Error, "Prompt is required")
}

func TestHandleGetVideo_Success(t *testing.T) {
	// Setup
	tempDir := t.TempDir()
	store, err := storage.NewStorage(tempDir)
	require.NoError(t, err)
	
	// Pre-save a video
	video := &sora.VideoResponse{
		ID:         "test-get-video",
		Status:     "completed",
		VideoURL:   "https://example.com/video.mp4",
		Duration:   15,
		Resolution: "1920x1080",
	}
	err = store.SaveVideo(video)
	require.NoError(t, err)
	
	mockClient := &mockSoraClient{}
	handler := NewHandler(mockClient, store)
	
	// Create request with route vars
	req := httptest.NewRequest("GET", "/api/videos/test-get-video", nil)
	rec := httptest.NewRecorder()
	
	// Set up route vars
	req = mux.SetURLVars(req, map[string]string{"id": "test-get-video"})
	
	// Execute
	handler.HandleGetVideo(rec, req)
	
	// Assert
	assert.Equal(t, http.StatusOK, rec.Code)
	
	var resp APIResponse
	err = json.NewDecoder(rec.Body).Decode(&resp)
	require.NoError(t, err)
	
	assert.True(t, resp.Success)
	assert.NotNil(t, resp.Data)
	
	videoData := resp.Data.(map[string]interface{})
	assert.Equal(t, "test-get-video", videoData["id"])
	assert.Equal(t, "completed", videoData["status"])
}

func TestHandleGetVideo_NotInStorage_FetchFromAPI(t *testing.T) {
	// Setup
	tempDir := t.TempDir()
	store, err := storage.NewStorage(tempDir)
	require.NoError(t, err)
	
	mockClient := &mockSoraClient{
		getStatusFunc: func(ctx context.Context, id string) (*sora.VideoResponse, error) {
			return &sora.VideoResponse{
				ID:       id,
				Status:   "processing",
				Progress: 75,
			}, nil
		},
	}
	
	handler := NewHandler(mockClient, store)
	
	// Create request
	req := httptest.NewRequest("GET", "/api/videos/api-video", nil)
	rec := httptest.NewRecorder()
	
	// Set up route vars
	req = mux.SetURLVars(req, map[string]string{"id": "api-video"})
	
	// Execute
	handler.HandleGetVideo(rec, req)
	
	// Assert
	assert.Equal(t, http.StatusOK, rec.Code)
	
	var resp APIResponse
	err = json.NewDecoder(rec.Body).Decode(&resp)
	require.NoError(t, err)
	
	assert.True(t, resp.Success)
	
	videoData := resp.Data.(map[string]interface{})
	assert.Equal(t, "api-video", videoData["id"])
	assert.Equal(t, "processing", videoData["status"])
	assert.Equal(t, float64(75), videoData["progress"])
	
	// Check that it was saved to storage
	storedVideo, err := store.GetVideo("api-video")
	assert.NoError(t, err)
	assert.NotNil(t, storedVideo)
	assert.Equal(t, 75, storedVideo.Progress)
}

func TestHandleListVideos_Success(t *testing.T) {
	// Setup
	tempDir := t.TempDir()
	store, err := storage.NewStorage(tempDir)
	require.NoError(t, err)
	
	// Save some videos
	videos := []*sora.VideoResponse{
		{ID: "video-1", Status: "completed"},
		{ID: "video-2", Status: "processing"},
		{ID: "video-3", Status: "failed"},
	}
	
	for _, v := range videos {
		err := store.SaveVideo(v)
		require.NoError(t, err)
	}
	
	mockClient := &mockSoraClient{}
	handler := NewHandler(mockClient, store)
	
	// Create request
	req := httptest.NewRequest("GET", "/api/videos", nil)
	rec := httptest.NewRecorder()
	
	// Execute
	handler.HandleListVideos(rec, req)
	
	// Assert
	assert.Equal(t, http.StatusOK, rec.Code)
	
	var resp APIResponse
	err = json.NewDecoder(rec.Body).Decode(&resp)
	require.NoError(t, err)
	
	assert.True(t, resp.Success)
	
	videoList := resp.Data.([]interface{})
	assert.Len(t, videoList, 3)
}

func TestHandleCancelVideo_Success(t *testing.T) {
	// Setup
	tempDir := t.TempDir()
	store, err := storage.NewStorage(tempDir)
	require.NoError(t, err)
	
	// Pre-save a processing video
	video := &sora.VideoResponse{
		ID:     "video-to-cancel",
		Status: "processing",
	}
	err = store.SaveVideo(video)
	require.NoError(t, err)
	
	cancelCalled := false
	mockClient := &mockSoraClient{
		cancelVideoFunc: func(ctx context.Context, id string) error {
			cancelCalled = true
			assert.Equal(t, "video-to-cancel", id)
			return nil
		},
	}
	
	handler := NewHandler(mockClient, store)
	
	// Create request
	req := httptest.NewRequest("POST", "/api/videos/video-to-cancel/cancel", nil)
	rec := httptest.NewRecorder()
	
	// Set up route vars
	req = mux.SetURLVars(req, map[string]string{"id": "video-to-cancel"})
	
	// Execute
	handler.HandleCancelVideo(rec, req)
	
	// Assert
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.True(t, cancelCalled)
	
	var resp APIResponse
	err = json.NewDecoder(rec.Body).Decode(&resp)
	require.NoError(t, err)
	
	assert.True(t, resp.Success)
	
	// Check that status was updated in storage
	updatedVideo, err := store.GetVideo("video-to-cancel")
	assert.NoError(t, err)
	assert.Equal(t, "cancelled", updatedVideo.Status)
}

func TestHandleHealth(t *testing.T) {
	// Setup
	tempDir := t.TempDir()
	store, err := storage.NewStorage(tempDir)
	require.NoError(t, err)
	
	mockClient := &mockSoraClient{}
	handler := NewHandler(mockClient, store)
	
	// Create request
	req := httptest.NewRequest("GET", "/api/health", nil)
	rec := httptest.NewRecorder()
	
	// Execute
	handler.HandleHealth(rec, req)
	
	// Assert
	assert.Equal(t, http.StatusOK, rec.Code)
	
	var resp APIResponse
	err = json.NewDecoder(rec.Body).Decode(&resp)
	require.NoError(t, err)
	
	assert.True(t, resp.Success)
	
	healthData := resp.Data.(map[string]interface{})
	assert.Equal(t, "healthy", healthData["status"])
	assert.Equal(t, "1.0.0", healthData["version"])
	assert.NotNil(t, healthData["timestamp"])
}

func TestHandleWebSocket(t *testing.T) {
	// This is a basic test for WebSocket handler initialization
	// Full WebSocket testing would require more complex setup
	
	tempDir := t.TempDir()
	store, err := storage.NewStorage(tempDir)
	require.NoError(t, err)
	
	mockClient := &mockSoraClient{}
	handler := NewHandler(mockClient, store)
	
	assert.NotNil(t, handler.HandleWebSocket)
	assert.NotNil(t, handler.upgrader)
}

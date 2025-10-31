// App State
const state = {
    videos: [],
    currentMode: 'text',
    ws: null,
    processingVideos: new Set()
};

// API Configuration
const API_BASE = '/api';

// DOM Elements
const elements = {
    // Form elements
    form: document.getElementById('videoForm'),
    prompt: document.getElementById('prompt'),
    charCount: document.getElementById('charCount'),
    imageUrl: document.getElementById('imageUrl'),
    imageFile: document.getElementById('imageFile'),
    imagePreview: document.getElementById('imagePreview'),
    uploadArea: document.getElementById('uploadArea'),
    generateBtn: document.getElementById('generateBtn'),
    
    // Mode toggle
    modeBtns: document.querySelectorAll('.mode-btn'),
    textInput: document.getElementById('textInput'),
    imageInput: document.getElementById('imageInput'),
    
    // Gallery
    videoGrid: document.getElementById('videoGrid'),
    emptyState: document.getElementById('emptyState'),
    refreshBtn: document.getElementById('refreshBtn'),
    
    // Stats
    totalVideos: document.getElementById('totalVideos'),
    processingVideos: document.getElementById('processingVideos'),
    
    // Modal
    modal: document.getElementById('videoModal'),
    modalClose: document.getElementById('modalClose'),
    modalVideo: document.getElementById('modalVideo'),
    modalTitle: document.getElementById('modalTitle'),
    modalPrompt: document.getElementById('modalPrompt'),
    modalDuration: document.getElementById('modalDuration'),
    modalResolution: document.getElementById('modalResolution'),
    modalStatus: document.getElementById('modalStatus'),
    downloadBtn: document.getElementById('downloadBtn'),
    cancelBtn: document.getElementById('cancelBtn'),
    
    // Toast
    toast: document.getElementById('toast'),
    toastMessage: document.getElementById('toastMessage')
};

// Initialize app
document.addEventListener('DOMContentLoaded', () => {
    initEventListeners();
    initWebSocket();
    loadVideos();
    
    // Add click handler to dismiss toast
    elements.toast.addEventListener('click', () => {
        if (toastTimeout) {
            clearTimeout(toastTimeout);
            toastTimeout = null;
        }
        elements.toast.classList.remove('show');
    });
});

// Event Listeners
function initEventListeners() {
    // Mode toggle
    elements.modeBtns.forEach(btn => {
        btn.addEventListener('click', () => handleModeToggle(btn.dataset.mode));
    });
    
    // Character count
    elements.prompt.addEventListener('input', updateCharCount);
    
    // Form submission
    elements.form.addEventListener('submit', handleFormSubmit);
    
    // Image upload
    elements.uploadArea.addEventListener('click', () => elements.imageFile.click());
    elements.imageFile.addEventListener('change', handleImageSelect);
    elements.uploadArea.addEventListener('dragover', handleDragOver);
    elements.uploadArea.addEventListener('dragleave', handleDragLeave);
    elements.uploadArea.addEventListener('drop', handleDrop);
    
    // Refresh button
    elements.refreshBtn.addEventListener('click', loadVideos);
    
    // Modal
    elements.modalClose.addEventListener('click', closeModal);
    elements.modal.addEventListener('click', (e) => {
        if (e.target === elements.modal) closeModal();
    });
    
    // Download button
    elements.downloadBtn.addEventListener('click', handleDownload);
    
    // Cancel button
    elements.cancelBtn.addEventListener('click', handleCancel);
}

// WebSocket Connection
function initWebSocket() {
    const wsProtocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    const wsUrl = `${wsProtocol}//${window.location.host}/api/ws`;
    
    state.ws = new WebSocket(wsUrl);
    
    state.ws.onopen = () => {
        console.log('WebSocket connected');
    };
    
    state.ws.onmessage = (event) => {
        const data = JSON.parse(event.data);
        handleWebSocketMessage(data);
    };
    
    state.ws.onerror = (error) => {
        console.error('WebSocket error:', error);
    };
    
    state.ws.onclose = () => {
        console.log('WebSocket disconnected');
        // Reconnect after 5 seconds
        setTimeout(initWebSocket, 5000);
    };
}

// Handle WebSocket messages
function handleWebSocketMessage(data) {
    switch (data.type) {
        case 'status_update':
            updateVideoStatus(data.video);
            break;
        case 'connected':
            console.log('WebSocket:', data.message);
            break;
        case 'pong':
            // Keep-alive response
            break;
    }
}

// Mode Toggle
function handleModeToggle(mode) {
    state.currentMode = mode;
    
    elements.modeBtns.forEach(btn => {
        btn.classList.toggle('active', btn.dataset.mode === mode);
    });
    
    if (mode === 'text') {
        elements.textInput.classList.remove('hidden');
        elements.imageInput.classList.add('hidden');
        elements.prompt.required = true;
    } else {
        elements.textInput.classList.add('hidden');
        elements.imageInput.classList.remove('hidden');
        elements.prompt.required = false;
    }
}

// Character Count
function updateCharCount() {
    const count = elements.prompt.value.length;
    elements.charCount.textContent = count;
    
    if (count > 1000) {
        elements.charCount.style.color = 'var(--status-error)';
    } else if (count > 800) {
        elements.charCount.style.color = 'var(--status-warning)';
    } else {
        elements.charCount.style.color = 'var(--text-muted)';
    }
}

// Form Submission
async function handleFormSubmit(event) {
    event.preventDefault();
    
    const btn = elements.generateBtn;
    const btnText = btn.querySelector('.btn-text');
    const btnLoader = btn.querySelector('.btn-loader');
    
    // Disable button and show loader
    btn.disabled = true;
    btnText.classList.add('hidden');
    btnLoader.classList.remove('hidden');
    
    try {
        // Prepare request data
        const formData = new FormData(elements.form);
        const requestData = {
            prompt: state.currentMode === 'text' ? formData.get('prompt') : `Generate video from image`,
            duration: parseInt(formData.get('duration')),
            resolution: formData.get('resolution'),
            aspect_ratio: formData.get('aspectRatio'),
            fps: parseInt(formData.get('fps')),
            style: formData.get('style')
        };
        
        if (state.currentMode === 'image') {
            const imageUrl = formData.get('imageUrl');
            if (imageUrl) {
                requestData.image_url = imageUrl;
            }
        }
        
        // Send request
        const response = await fetch(`${API_BASE}/videos`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(requestData)
        });
        
        const result = await response.json();
        
        if (result.success) {
            showToast('Video generation started successfully!');
            state.processingVideos.add(result.data.id);
            updateStats();
            addVideoToGrid(result.data);
            
            // Clear form
            elements.form.reset();
            updateCharCount();
            
            // Start polling for status
            pollVideoStatus(result.data.id);
        } else {
            showToast(result.error || 'Failed to generate video', 'error');
        }
    } catch (error) {
        console.error('Error generating video:', error);
        showToast('Failed to generate video', 'error');
    } finally {
        // Re-enable button
        btn.disabled = false;
        btnText.classList.remove('hidden');
        btnLoader.classList.add('hidden');
    }
}

// Image Handling
function handleImageSelect(event) {
    const file = event.target.files[0];
    if (file) {
        displayImagePreview(file);
    }
}

function handleDragOver(event) {
    event.preventDefault();
    elements.uploadArea.classList.add('dragover');
}

function handleDragLeave(event) {
    event.preventDefault();
    elements.uploadArea.classList.remove('dragover');
}

function handleDrop(event) {
    event.preventDefault();
    elements.uploadArea.classList.remove('dragover');
    
    const files = event.dataTransfer.files;
    if (files.length > 0 && files[0].type.startsWith('image/')) {
        elements.imageFile.files = files;
        displayImagePreview(files[0]);
    }
}

function displayImagePreview(file) {
    const reader = new FileReader();
    reader.onload = (e) => {
        elements.imagePreview.src = e.target.result;
        elements.imagePreview.classList.remove('hidden');
        
        // Upload to temporary storage and get URL
        uploadImageAndGetUrl(file);
    };
    reader.readAsDataURL(file);
}

async function uploadImageAndGetUrl(file) {
    // In a real implementation, upload to cloud storage and get URL
    // For now, we'll use a data URL
    const reader = new FileReader();
    reader.onload = (e) => {
        elements.imageUrl.value = e.target.result;
    };
    reader.readAsDataURL(file);
}

// Load Videos
async function loadVideos() {
    try {
        const response = await fetch(`${API_BASE}/videos`);
        const result = await response.json();
        
        if (result.success) {
            state.videos = result.data || [];
            renderVideoGrid();
            updateStats();
        }
    } catch (error) {
        console.error('Error loading videos:', error);
        showToast('Failed to load videos', 'error');
    }
}

// Render Video Grid
function renderVideoGrid() {
    const grid = elements.videoGrid;
    const hasVideos = state.videos.length > 0;
    
    // Show/hide empty state
    elements.emptyState.classList.toggle('visible', !hasVideos);
    
    if (!hasVideos) {
        grid.innerHTML = '';
        return;
    }
    
    // Clear existing cards
    grid.innerHTML = '';
    
    // Add video cards
    state.videos.forEach(video => {
        addVideoToGrid(video);
    });
}

// Add Video to Grid
function addVideoToGrid(video) {
    const existingCard = document.querySelector(`[data-video-id="${video.id}"]`);
    if (existingCard) {
        updateVideoCard(existingCard, video);
        return;
    }
    
    const card = document.createElement('div');
    card.className = 'video-card';
    card.dataset.videoId = video.id;
    card.onclick = () => openVideoModal(video);
    
    const statusClass = video.status === 'completed' ? 'completed' : 
                       video.status === 'failed' ? 'failed' : 'processing';
    
    card.innerHTML = `
        <div class="video-thumbnail">
            ${video.thumbnail_url ? 
                `<img src="${video.thumbnail_url}" alt="Video thumbnail">` :
                '<div style="display: flex; align-items: center; justify-content: center; height: 100%; font-size: 48px; opacity: 0.2;">🎬</div>'
            }
            <div class="video-status ${statusClass}">${video.status}</div>
            ${video.status === 'processing' ? `
                <div class="video-progress">
                    <div class="video-progress-bar" style="width: ${video.progress || 0}%"></div>
                </div>
            ` : ''}
        </div>
        <div class="video-info">
            <div class="video-prompt">${video.prompt || 'Untitled Video'}</div>
            <div class="video-meta">
                <span>${video.duration || 0}s</span>
                <span>${video.resolution || 'HD'}</span>
            </div>
        </div>
    `;
    
    // Insert at the beginning for newest first
    elements.videoGrid.insertBefore(card, elements.videoGrid.firstChild);
    
    // Hide empty state
    elements.emptyState.classList.remove('visible');
}

// Update Video Card
function updateVideoCard(card, video) {
    const statusEl = card.querySelector('.video-status');
    const progressEl = card.querySelector('.video-progress');
    const progressBar = card.querySelector('.video-progress-bar');
    
    // Update status
    statusEl.className = `video-status ${video.status}`;
    statusEl.textContent = video.status;
    
    // Update progress
    if (video.status === 'processing') {
        if (!progressEl) {
            const thumbnail = card.querySelector('.video-thumbnail');
            const progress = document.createElement('div');
            progress.className = 'video-progress';
            progress.innerHTML = `<div class="video-progress-bar" style="width: ${video.progress || 0}%"></div>`;
            thumbnail.appendChild(progress);
        } else if (progressBar) {
            progressBar.style.width = `${video.progress || 0}%`;
        }
    } else if (progressEl) {
        progressEl.remove();
    }
    
    // Update thumbnail if completed
    if (video.status === 'completed' && video.thumbnail_url) {
        const thumbnail = card.querySelector('.video-thumbnail img');
        if (!thumbnail) {
            const thumbnailContainer = card.querySelector('.video-thumbnail');
            const placeholder = thumbnailContainer.querySelector('div');
            if (placeholder) placeholder.remove();
            
            const img = document.createElement('img');
            img.src = video.thumbnail_url;
            img.alt = 'Video thumbnail';
            thumbnailContainer.insertBefore(img, thumbnailContainer.firstChild);
        }
    }
}

// Update Video Status
function updateVideoStatus(video) {
    // Update in state
    const index = state.videos.findIndex(v => v.id === video.id);
    if (index !== -1) {
        state.videos[index] = video;
    } else {
        state.videos.unshift(video);
    }
    
    // Update UI
    const card = document.querySelector(`[data-video-id="${video.id}"]`);
    if (card) {
        updateVideoCard(card, video);
    } else {
        addVideoToGrid(video);
    }
    
    // Update processing count
    if (video.status === 'completed' || video.status === 'failed') {
        state.processingVideos.delete(video.id);
    }
    
    updateStats();
    
    // Show notification if completed
    if (video.status === 'completed') {
        showToast('Video generation completed!', 'success');
    } else if (video.status === 'failed') {
        showToast('Video generation failed', 'error');
    }
}

// Poll Video Status
async function pollVideoStatus(videoId) {
    const maxAttempts = 60; // 5 minutes max
    let attempts = 0;
    
    const poll = async () => {
        if (attempts >= maxAttempts) {
            state.processingVideos.delete(videoId);
            updateStats();
            return;
        }
        
        try {
            const response = await fetch(`${API_BASE}/videos/${videoId}`);
            const result = await response.json();
            
            if (result.success) {
                updateVideoStatus(result.data);
                
                if (result.data.status === 'processing') {
                    attempts++;
                    setTimeout(poll, 5000); // Poll every 5 seconds
                }
            }
        } catch (error) {
            console.error('Error polling video status:', error);
            attempts++;
            setTimeout(poll, 5000);
        }
    };
    
    // Start polling after 2 seconds
    setTimeout(poll, 2000);
}

// Update Stats
function updateStats() {
    elements.totalVideos.textContent = state.videos.length;
    elements.processingVideos.textContent = state.processingVideos.size;
}

// Video Modal
function openVideoModal(video) {
    elements.modal.classList.add('active');
    
    // Set video details
    elements.modalTitle.textContent = `Video #${video.id.substring(0, 8)}`;
    elements.modalPrompt.textContent = video.prompt || 'Generated Video';
    elements.modalDuration.textContent = `${video.duration || 0}s`;
    elements.modalResolution.textContent = video.resolution || 'HD';
    elements.modalStatus.textContent = video.status.toUpperCase();
    
    // Set video source if completed
    if (video.status === 'completed' && video.video_url) {
        elements.modalVideo.src = video.video_url;
        elements.downloadBtn.classList.remove('hidden');
        elements.downloadBtn.dataset.videoUrl = video.video_url;
        elements.downloadBtn.dataset.videoId = video.id;
        elements.cancelBtn.classList.add('hidden');
    } else {
        elements.modalVideo.src = '';
        elements.downloadBtn.classList.add('hidden');
        
        if (video.status === 'processing') {
            elements.cancelBtn.classList.remove('hidden');
            elements.cancelBtn.dataset.videoId = video.id;
        } else {
            elements.cancelBtn.classList.add('hidden');
        }
    }
}

function closeModal() {
    elements.modal.classList.remove('active');
    elements.modalVideo.pause();
    elements.modalVideo.src = '';
}

// Download Video
function handleDownload() {
    const url = elements.downloadBtn.dataset.videoUrl;
    const id = elements.downloadBtn.dataset.videoId;
    
    if (url) {
        const a = document.createElement('a');
        a.href = url;
        a.download = `sora-video-${id.substring(0, 8)}.mp4`;
        document.body.appendChild(a);
        a.click();
        document.body.removeChild(a);
        
        showToast('Download started', 'success');
    }
}

// Cancel Video
async function handleCancel() {
    const videoId = elements.cancelBtn.dataset.videoId;
    
    if (!videoId) return;
    
    try {
        const response = await fetch(`${API_BASE}/videos/${videoId}/cancel`, {
            method: 'POST'
        });
        
        const result = await response.json();
        
        if (result.success) {
            showToast('Video generation cancelled', 'success');
            state.processingVideos.delete(videoId);
            updateStats();
            closeModal();
            loadVideos();
        } else {
            showToast(result.error || 'Failed to cancel video', 'error');
        }
    } catch (error) {
        console.error('Error cancelling video:', error);
        showToast('Failed to cancel video', 'error');
    }
}

// Toast Notifications
let toastTimeout = null;

function showToast(message, type = 'info') {
    // Clear any existing timeout
    if (toastTimeout) {
        clearTimeout(toastTimeout);
        toastTimeout = null;
    }
    
    elements.toastMessage.textContent = message;
    elements.toast.className = `toast ${type}`;
    
    // Set background color based on type
    if (type === 'error') {
        elements.toast.style.borderColor = 'var(--status-error)';
    } else if (type === 'success') {
        elements.toast.style.borderColor = 'var(--status-success)';
    } else {
        elements.toast.style.borderColor = 'var(--accent-gold)';
    }
    
    // Force reflow to ensure animation works
    void elements.toast.offsetWidth;
    
    // Show the toast
    elements.toast.classList.add('show');
    
    // Hide after 4 seconds for errors, 3 seconds for others
    const duration = type === 'error' ? 4000 : 3000;
    toastTimeout = setTimeout(() => {
        elements.toast.classList.remove('show');
        toastTimeout = null;
    }, duration);
}

// Keep WebSocket alive
setInterval(() => {
    if (state.ws && state.ws.readyState === WebSocket.OPEN) {
        state.ws.send(JSON.stringify({ type: 'ping' }));
    }
}, 30000);

// Auto-refresh videos every 30 seconds
setInterval(() => {
    if (state.processingVideos.size > 0) {
        loadVideos();
    }
}, 30000);

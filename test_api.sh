#!/bin/bash

# Test script for Sora API
# This script tests all API endpoints

BASE_URL="http://localhost:8090/api"
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo "=================================="
echo "   SORA API INTEGRATION TEST"
echo "=================================="
echo ""

# Function to print test results
print_result() {
    if [ $1 -eq 0 ]; then
        echo -e "${GREEN}✓${NC} $2"
    else
        echo -e "${RED}✗${NC} $2"
    fi
}

# Test 1: Health Check
echo -e "${YELLOW}Test 1: Health Check${NC}"
response=$(curl -s -w "\n%{http_code}" $BASE_URL/health)
http_code=$(echo "$response" | tail -n 1)
body=$(echo "$response" | head -n -1)

if [ "$http_code" = "200" ]; then
    print_result 0 "Health check passed"
    echo "  Response: $body"
else
    print_result 1 "Health check failed (HTTP $http_code)"
fi
echo ""

# Test 2: Create Video (Text to Video)
echo -e "${YELLOW}Test 2: Create Video (Text to Video)${NC}"
create_response=$(curl -s -X POST $BASE_URL/videos \
  -H "Content-Type: application/json" \
  -d '{
    "prompt": "A serene lake at sunset with mountains in the background",
    "duration": 10,
    "resolution": "1920x1080",
    "aspect_ratio": "16:9",
    "fps": 30,
    "style": "realistic"
  }' \
  -w "\n%{http_code}")

http_code=$(echo "$create_response" | tail -n 1)
body=$(echo "$create_response" | head -n -1)

if [ "$http_code" = "200" ]; then
    print_result 0 "Video creation initiated"
    video_id=$(echo $body | grep -o '"id":"[^"]*' | cut -d'"' -f4)
    echo "  Video ID: $video_id"
else
    print_result 1 "Video creation failed (HTTP $http_code)"
    video_id=""
fi
echo ""

# Test 3: Get Video Status
if [ ! -z "$video_id" ]; then
    echo -e "${YELLOW}Test 3: Get Video Status${NC}"
    sleep 1
    status_response=$(curl -s -w "\n%{http_code}" $BASE_URL/videos/$video_id)
    http_code=$(echo "$status_response" | tail -n 1)
    body=$(echo "$status_response" | head -n -1)
    
    if [ "$http_code" = "200" ]; then
        print_result 0 "Video status retrieved"
        status=$(echo $body | grep -o '"status":"[^"]*' | cut -d'"' -f4)
        echo "  Status: $status"
    else
        print_result 1 "Failed to get video status (HTTP $http_code)"
    fi
    echo ""
fi

# Test 4: List Videos
echo -e "${YELLOW}Test 4: List Videos${NC}"
list_response=$(curl -s -w "\n%{http_code}" $BASE_URL/videos)
http_code=$(echo "$list_response" | tail -n 1)
body=$(echo "$list_response" | head -n -1)

if [ "$http_code" = "200" ]; then
    print_result 0 "Videos list retrieved"
    # Count videos in response
    video_count=$(echo $body | grep -o '"id"' | wc -l)
    echo "  Total videos: $video_count"
else
    print_result 1 "Failed to list videos (HTTP $http_code)"
fi
echo ""

# Test 5: Create Video with Image
echo -e "${YELLOW}Test 5: Create Video (Image to Video)${NC}"
image_response=$(curl -s -X POST $BASE_URL/videos \
  -H "Content-Type: application/json" \
  -d '{
    "prompt": "Animate this image with subtle movements",
    "image_url": "https://example.com/sample-image.jpg",
    "duration": 5,
    "resolution": "1280x720",
    "aspect_ratio": "16:9",
    "fps": 24,
    "style": "animated"
  }' \
  -w "\n%{http_code}")

http_code=$(echo "$image_response" | tail -n 1)
body=$(echo "$image_response" | head -n -1)

if [ "$http_code" = "200" ]; then
    print_result 0 "Image-to-video creation initiated"
    image_video_id=$(echo $body | grep -o '"id":"[^"]*' | cut -d'"' -f4)
    echo "  Video ID: $image_video_id"
else
    print_result 1 "Image-to-video creation failed (HTTP $http_code)"
    image_video_id=""
fi
echo ""

# Test 6: Cancel Video
if [ ! -z "$image_video_id" ]; then
    echo -e "${YELLOW}Test 6: Cancel Video Generation${NC}"
    cancel_response=$(curl -s -X POST $BASE_URL/videos/$image_video_id/cancel \
      -w "\n%{http_code}")
    http_code=$(echo "$cancel_response" | tail -n 1)
    
    if [ "$http_code" = "200" ]; then
        print_result 0 "Video generation cancelled"
    else
        print_result 1 "Failed to cancel video (HTTP $http_code)"
    fi
    echo ""
fi

# Test 7: WebSocket Connection
echo -e "${YELLOW}Test 7: WebSocket Connection${NC}"
# Use timeout to limit the WebSocket test
ws_test=$(timeout 2 curl -s -o /dev/null -w "%{http_code}" \
  -H "Connection: Upgrade" \
  -H "Upgrade: websocket" \
  -H "Sec-WebSocket-Version: 13" \
  -H "Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==" \
  $BASE_URL/ws 2>/dev/null)

if [ "$ws_test" = "101" ] || [ "$ws_test" = "" ]; then
    print_result 0 "WebSocket endpoint available"
else
    print_result 1 "WebSocket endpoint not responding correctly"
fi
echo ""

# Test 8: Invalid Request
echo -e "${YELLOW}Test 8: Invalid Request Handling${NC}"
invalid_response=$(curl -s -X POST $BASE_URL/videos \
  -H "Content-Type: application/json" \
  -d '{"invalid": "data"}' \
  -w "\n%{http_code}")

http_code=$(echo "$invalid_response" | tail -n 1)
body=$(echo "$invalid_response" | head -n -1)

if [ "$http_code" = "400" ]; then
    print_result 0 "Invalid request properly rejected"
    error_msg=$(echo $body | grep -o '"error":"[^"]*' | cut -d'"' -f4)
    echo "  Error: $error_msg"
else
    print_result 1 "Invalid request not handled correctly (HTTP $http_code)"
fi
echo ""

echo "=================================="
echo "   TEST SUITE COMPLETED"
echo "=================================="
echo ""
echo "Note: Make sure the server is running on port 8090"
echo "Run with: make run"

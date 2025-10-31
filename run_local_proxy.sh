#!/bin/bash

# Run a local proxy to test the proxy functionality
# This simulates what would run on your VPS

echo "================================"
echo "  LOCAL SORA API PROXY"
echo "================================"
echo ""

# Set environment variables
export PROXY_PORT=8888
export PROXY_API_KEY="" # Leave empty for no auth

echo "Starting proxy on port ${PROXY_PORT}..."
echo ""

# Build and run the proxy
cd "$(dirname "$0")"
go run cmd/proxy/main.go &
PROXY_PID=$!

echo "Proxy started with PID: ${PROXY_PID}"
echo "Proxy URL: http://localhost:${PROXY_PORT}"
echo ""
echo "To test the proxy:"
echo "  curl http://localhost:${PROXY_PORT}/api/health"
echo ""
echo "Press Ctrl+C to stop the proxy..."

# Wait for interrupt
trap "kill ${PROXY_PID}; echo 'Proxy stopped'; exit" INT TERM
wait ${PROXY_PID}

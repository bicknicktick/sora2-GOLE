#!/bin/bash

# Deploy Sora API Proxy on VPS to bypass regional restrictions
# Usage: ./deploy_proxy_vps.sh VPS_IP [VPS_USER]

VPS_IP="${1:-165.101.18.17}"  # Default to your known VPS IP
VPS_USER="${2:-root}"
PROXY_PORT="8888"

echo "================================"
echo "  SORA API PROXY DEPLOYMENT"
echo "================================"
echo ""
echo "VPS: ${VPS_USER}@${VPS_IP}"
echo "Proxy Port: ${PROXY_PORT}"
echo ""

# Create deployment package
echo "Creating deployment package..."
mkdir -p /tmp/sora-proxy-deploy
cp cmd/proxy/main.go /tmp/sora-proxy-deploy/
cp go.mod /tmp/sora-proxy-deploy/
cp go.sum /tmp/sora-proxy-deploy/

cat > /tmp/sora-proxy-deploy/run_proxy.sh << 'EOF'
#!/bin/bash

# Install Go if not present
if ! command -v go &> /dev/null; then
    echo "Installing Go..."
    wget -q https://go.dev/dl/go1.21.5.linux-amd64.tar.gz
    sudo tar -C /usr/local -xzf go1.21.5.linux-amd64.tar.gz
    echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
    source ~/.bashrc
    rm go1.21.5.linux-amd64.tar.gz
fi

# Build and run the proxy
cd /opt/sora-proxy
go build -o sora-proxy main.go
nohup ./sora-proxy > proxy.log 2>&1 &
echo $! > proxy.pid
echo "Proxy started with PID $(cat proxy.pid)"
EOF

chmod +x /tmp/sora-proxy-deploy/run_proxy.sh

cat > /tmp/sora-proxy-deploy/sora-proxy.service << EOF
[Unit]
Description=Sora API Proxy
After=network.target

[Service]
Type=simple
User=root
WorkingDirectory=/opt/sora-proxy
ExecStart=/opt/sora-proxy/sora-proxy
Environment="PROXY_PORT=${PROXY_PORT}"
Restart=always
RestartSec=10

[Install]
WantedBy=multi-user.target
EOF

# Create tarball
cd /tmp
tar -czf sora-proxy-deploy.tar.gz sora-proxy-deploy/

echo ""
echo "Uploading to VPS..."
scp -o StrictHostKeyChecking=no /tmp/sora-proxy-deploy.tar.gz ${VPS_USER}@${VPS_IP}:/tmp/

echo ""
echo "Setting up proxy on VPS..."
ssh -o StrictHostKeyChecking=no ${VPS_USER}@${VPS_IP} << REMOTE_COMMANDS
    # Extract files
    cd /tmp
    tar -xzf sora-proxy-deploy.tar.gz
    
    # Create directory
    mkdir -p /opt/sora-proxy
    
    # Copy files
    cp sora-proxy-deploy/main.go /opt/sora-proxy/
    cp sora-proxy-deploy/go.* /opt/sora-proxy/
    cp sora-proxy-deploy/sora-proxy.service /etc/systemd/system/
    
    # Install Go if needed
    if ! command -v go &> /dev/null; then
        echo "Installing Go..."
        wget -q https://go.dev/dl/go1.21.5.linux-amd64.tar.gz
        tar -C /usr/local -xzf go1.21.5.linux-amd64.tar.gz
        echo 'export PATH=\$PATH:/usr/local/go/bin' >> /etc/profile
        export PATH=\$PATH:/usr/local/go/bin
        rm go1.21.5.linux-amd64.tar.gz
    fi
    
    # Build proxy
    cd /opt/sora-proxy
    /usr/local/go/bin/go mod init sora-proxy 2>/dev/null || true
    /usr/local/go/bin/go build -o sora-proxy main.go
    
    # Setup systemd service
    systemctl daemon-reload
    systemctl enable sora-proxy
    systemctl restart sora-proxy
    
    # Check status
    sleep 2
    systemctl status sora-proxy --no-pager
    
    # Test the proxy
    curl -s -o /dev/null -w "%{http_code}" http://localhost:${PROXY_PORT}/api/health || echo "Proxy might need a moment to start..."
    
    echo ""
    echo "Proxy setup complete!"
    echo "Proxy URL: http://${VPS_IP}:${PROXY_PORT}"
REMOTE_COMMANDS

echo ""
echo "================================"
echo "  DEPLOYMENT COMPLETE"
echo "================================"
echo ""
echo "Your proxy is running at: http://${VPS_IP}:${PROXY_PORT}"
echo ""
echo "Update your .env file:"
echo "  USE_PROXY=true"
echo "  PROXY_URL=http://${VPS_IP}:${PROXY_PORT}"
echo ""
echo "To check proxy logs on VPS:"
echo "  ssh ${VPS_USER}@${VPS_IP} 'journalctl -u sora-proxy -f'"
echo ""

# Cleanup
rm -rf /tmp/sora-proxy-deploy*

# 🔓 SORA API PROXY SETUP - BYPASS REGIONAL RESTRICTIONS

Since Sora API is blocked in Indonesia, you can use a proxy through your VPS to access it.

## 📍 Quick Setup Options

### Option 1: Use Your VPS at 165.101.18.17 or 37.60.243.207

1. **Deploy proxy to VPS (one-time setup):**
```bash
# Deploy to VPS 165.101.18.17
./deploy_proxy_vps.sh 165.101.18.17 root

# OR deploy to VPS 37.60.243.207  
./deploy_proxy_vps.sh 37.60.243.207 root
```

2. **Update your .env file:**
```bash
# Comment out local proxy
# USE_PROXY=true
# PROXY_URL=http://localhost:8888

# Use VPS proxy instead
USE_PROXY=true
PROXY_URL=http://165.101.18.17:8888
# OR
# PROXY_URL=http://37.60.243.207:8888
```

3. **Restart the application:**
```bash
make run
# OR
go run cmd/server/main.go
```

### Option 2: Use SSH Tunnel (No VPS Setup Required)

1. **Create SSH tunnel to your VPS:**
```bash
# This forwards local port 8888 to VPS port 8888
ssh -L 8888:localhost:8888 root@165.101.18.17 -N &

# OR for the other VPS
ssh -L 8888:localhost:8888 root@37.60.243.207 -N &
```

2. **Keep .env as is (using localhost proxy):**
```bash
USE_PROXY=true
PROXY_URL=http://localhost:8888
```

3. **Run the proxy on VPS:**
```bash
# SSH to VPS first
ssh root@165.101.18.17

# On VPS, run:
cd /opt/sora-proxy
./sora-proxy &
```

### Option 3: Use VPN/WARP (Simplest)

If you have WARP or VPN installed:

1. **Disable proxy in .env:**
```bash
USE_PROXY=false
# PROXY_URL=http://localhost:8888
```

2. **Enable your VPN/WARP**

3. **Run normally:**
```bash
make run
```

## 🔍 Verify Proxy is Working

1. **Check logs when starting:**
```
2025/10/31 18:42:50 Using proxy: http://localhost:8888  ← Proxy enabled
2025/10/31 18:42:50 Server starting on port 8090
```

2. **Test video generation:**
- Open http://localhost:8090
- Try generating a video
- If it works, proxy is successful!

## 🛠️ Troubleshooting

### Error: "Failed to generate video: API error: status code 404"
- **Cause**: Sora API blocked in your region
- **Fix**: Enable proxy in .env

### Error: "dial tcp: connection refused"
- **Cause**: Proxy not running
- **Fix**: Start proxy on VPS or locally

### Proxy Commands on VPS

```bash
# Check proxy status
systemctl status sora-proxy

# View proxy logs
journalctl -u sora-proxy -f

# Restart proxy
systemctl restart sora-proxy

# Stop proxy
systemctl stop sora-proxy
```

## 📝 Environment Variables

```bash
# .env configuration
SORA_API_KEY=sk-proj-xxxxx  # Your OpenAI API key
PORT=8090                    # Application port
DEBUG=true                   # Enable debug logging

# Proxy settings
USE_PROXY=true              # Enable/disable proxy
PROXY_URL=http://xxx:8888   # Proxy server URL
```

## 🌍 How It Works

```
[Your Browser in Indonesia]
           ↓
    [Sora App :8090]
           ↓
    [Proxy :8888] ← Can be local or VPS
           ↓
    [Your VPS Outside Indonesia]
           ↓
    [OpenAI/Sora API]
```

The proxy forwards your requests through a VPS in a region where Sora API is accessible.

## 🔒 Security Notes

- The proxy doesn't log or store your API keys
- All requests are forwarded as-is
- Use HTTPS in production for security
- Consider adding authentication to proxy in production

## 🚀 Production Deployment

For production, deploy both the app and proxy to your VPS:

```bash
# On VPS
cd /opt
git clone your-repo sora2api-go
cd sora2api-go

# Setup environment
cp .env.example .env
# Edit .env with your settings

# Build
go build -o sora-app cmd/server/main.go
go build -o sora-proxy cmd/proxy/main.go

# Run with systemd
systemctl start sora-app
systemctl start sora-proxy
```

---

**Remember**: The proxy is only needed if Sora API is blocked in your region. If you're in a supported region, you can disable the proxy for better performance.

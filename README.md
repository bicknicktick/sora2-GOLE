<div align="center">

# 🎬 SORA 2 API - GOLE

<img src="https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go" />
<img src="https://img.shields.io/badge/OpenAI-412991?style=for-the-badge&logo=openai&logoColor=white" alt="OpenAI" />
<img src="https://img.shields.io/badge/WebSocket-010101?style=for-the-badge&logo=websocket&logoColor=white" alt="WebSocket" />

### **Next-Gen AI Video Generation with OpenAI Sora 2**

[![GitHub Stars](https://img.shields.io/github/stars/bicknicktick/sora2-GOLE?style=social)](https://github.com/bicknicktick/sora2-GOLE)
[![GitHub Forks](https://img.shields.io/github/forks/bicknicktick/sora2-GOLE?style=social)](https://github.com/bicknicktick/sora2-GOLE)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

<h3>
  <a href="#-features">Features</a> •
  <a href="#-quick-start">Quick Start</a> •
  <a href="#-api-docs">API</a> •
  <a href="#-demo">Demo</a> •
  <a href="#-support">Support</a>
</h3>

---

<p align="center">
  <strong>Powered by</strong><br/>
  <a href="https://e.bitzy.id">
    <img src="https://img.shields.io/badge/e.bitzy.id-FF6B6B?style=for-the-badge&logo=data:image/svg+xml;base64,PHN2ZyB3aWR0aD0iMjQiIGhlaWdodD0iMjQiIHZpZXdOYXg9IjAgMCAyNCAyNCIgZmlsbD0ibm9uZSIgeG1sbnM9Imh0dHA6Ly93d3cudzMub3JnLzIwMDAvc3ZnIj4KPHBhdGggZD0iTTEyIDJMMyA3VjE3TDEyIDIyTDIxIDE3VjdMMTIgMloiIGZpbGw9IndoaXRlIi8+Cjwvc3ZnPg==" alt="e.bitzy.id" />
  </a>
</p>

<p align="center">
  <strong>Support Development</strong><br/>
  <a href="https://paypal.me/bitzyid">
    <img src="https://img.shields.io/badge/PayPal-00457C?style=for-the-badge&logo=paypal&logoColor=white" alt="Donate via PayPal" />
  </a>
  <a href="https://github.com/sponsors/bicknicktick">
    <img src="https://img.shields.io/badge/GitHub_Sponsors-EA4AAA?style=for-the-badge&logo=github-sponsors&logoColor=white" alt="GitHub Sponsors" />
  </a>
</p>

</div>

## ✨ Features

<table>
<tr>
<td width="50%">

### 🎥 Video Generation
- **Text-to-Video** - Transform prompts into stunning videos
- **Image-to-Video** - Animate static images
- **Real Sora 2 API** - Direct OpenAI integration
- **Multiple Styles** - Cinematic, artistic, realistic
- **HD Quality** - Up to 4K resolution support

</td>
<td width="50%">

### 🚀 Technical
- **WebSocket Support** - Real-time status updates
- **Threads UI** - Beautiful dark theme interface
- **RESTful API** - Clean, documented endpoints
- **Fast Processing** - Optimized for performance
- **100% Test Coverage** - Production ready

</td>
</tr>
</table>

## 🛠️ Tech Stack

<div align="center">

| Component | Technology |
|-----------|------------|
| **Backend** | Go 1.21, Gorilla Mux |
| **API** | OpenAI Sora 2, RESTful |
| **Real-time** | WebSockets |
| **Frontend** | Vanilla JS, Space Grotesk |
| **Storage** | JSON + File System |
| **Testing** | Testify Framework |

</div>

## 🚀 Quick Start

### Prerequisites

<div align="center">

![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat-square&logo=go)
![Git](https://img.shields.io/badge/Git-2.0+-F05032?style=flat-square&logo=git)
![OpenAI](https://img.shields.io/badge/OpenAI-API_Key-412991?style=flat-square&logo=openai)

</div>

### ⚡ Installation

```bash
# 1️⃣ Clone the repository
git clone https://github.com/bicknicktick/sora2-GOLE.git
cd sora2-GOLE

# 2️⃣ Install dependencies
go mod download

# 3️⃣ Configure environment
cp .env.example .env
nano .env  # Add your OpenAI API key

# 4️⃣ Run the server
go run cmd/server/main.go

# 🎉 Open browser at http://localhost:8090
```

### 🐳 Docker Installation

```bash
# Build and run with Docker
docker build -t sora2-gole .
docker run -p 8090:8090 --env-file .env sora2-gole
```

## 📚 API Documentation

<details>
<summary><b>🎬 Create Video</b> - <code>POST /api/videos</code></summary>

### Request
```json
{
  "prompt": "A cinematic sunset over mountains",
  "model": "sora-2",     // or "sora-2-pro"
  "image_url": "https://..." // optional for image-to-video
}
```

### Response
```json
{
  "success": true,
  "data": {
    "id": "vid_abc123",
    "status": "processing",
    "created_at": "2024-10-31T12:00:00Z",
    "progress": 0
  }
}
```
</details>

<details>
<summary><b>📊 Get Video Status</b> - <code>GET /api/videos/{id}</code></summary>

### Response
```json
{
  "success": true,
  "data": {
    "id": "vid_abc123",
    "status": "completed",
    "video_url": "https://cdn.openai.com/video.mp4",
    "thumbnail_url": "https://cdn.openai.com/thumb.jpg",
    "progress": 100,
    "duration": 10
  }
}
```
</details>

<details>
<summary><b>📋 List Videos</b> - <code>GET /api/videos</code></summary>

### Response
```json
{
  "success": true,
  "data": [
    {
      "id": "vid_abc123",
      "status": "completed",
      "created_at": "2024-10-31T12:00:00Z"
    }
  ]
}
```
</details>

<details>
<summary><b>🔄 WebSocket Updates</b> - <code>WS /api/ws</code></summary>

```javascript
const ws = new WebSocket('ws://localhost:8090/api/ws');

ws.onmessage = (event) => {
  const update = JSON.parse(event.data);
  console.log(`Video ${update.id}: ${update.progress}%`);
};
```
</details>

## ⚙️ Configuration

### Environment Setup

Create `.env` file:
```bash
# OpenAI API Key (Required)
OPENAI_API_KEY=sk-proj-xxxxx

# Server Configuration
PORT=8090
DEBUG=true

# Sora Model Selection
USE_SORA_PRO=false  # Set true for higher quality

# Optional Proxy (for restricted regions)
USE_PROXY=false
PROXY_URL=http://your-vps:8888
```

### 📐 Video Parameters

| Parameter | Options |
|-----------|---------|
| **Model** | `sora-2`, `sora-2-pro` |
| **Resolution** | `1920×1080`, `1280×720`, `4K`, `Square`, `Vertical` |
| **Duration** | 2-30 seconds |
| **Styles** | `cinematic`, `realistic`, `artistic`, `animated` |

## 🧪 Testing

```bash
# Run all tests
make test

# With coverage report
go test ./... -cover -coverprofile=coverage.out
go tool cover -html=coverage.out

# Run specific tests
go test ./internal/sora -v
```

## 📁 Project Structure

```
sora2-GOLE/
├── 🚀 cmd/server/         # Application entry point
├── 🔧 internal/
│   ├── server/           # HTTP handlers & WebSocket
│   ├── sora/             # OpenAI Sora client
│   └── storage/          # Video management
├── 🎨 web/
│   ├── index.html        # Threads-inspired UI
│   └── static/
│       ├── css/          # Dark theme styles
│       └── js/           # Real-time frontend
├── 📦 data/              # Generated videos
├── 🔐 .env               # Configuration
└── 📖 README.md          # You are here!
```

## 🎨 UI Features

<div align="center">

| Feature | Description |
|---------|-------------|
| 🌙 **Dark Mode** | Threads-inspired black theme |
| ✨ **Gold Accents** | Premium #FFD700 highlights |
| 📱 **Responsive** | Mobile & desktop ready |
| 🎬 **Video Player** | Built-in modal player |
| 📡 **Real-time** | WebSocket progress updates |
| 🎯 **Drag & Drop** | Easy file uploads |

</div>

## 🤝 Contributing

We love contributions! Please see our [Contributing Guide](CONTRIBUTING.md) for details.

```bash
# Fork & clone the repo
git clone https://github.com/YOUR_USERNAME/sora2-GOLE
cd sora2-GOLE

# Create feature branch
git checkout -b feature/awesome-feature

# Make changes & test
make test

# Commit & push
git commit -m "✨ Add awesome feature"
git push origin feature/awesome-feature

# Open Pull Request
```

## 💖 Support This Project

<div align="center">

### Your support keeps this project alive and growing!

<a href="https://paypal.me/bitzyid">
  <img src="https://img.shields.io/badge/PayPal-Donate-00457C?style=for-the-badge&logo=paypal&logoColor=white" alt="PayPal" height="40"/>
</a>

<a href="https://github.com/sponsors/bicknicktick">
  <img src="https://img.shields.io/badge/GitHub-Sponsor-EA4AAA?style=for-the-badge&logo=github-sponsors&logoColor=white" alt="GitHub Sponsors" height="40"/>
</a>

<a href="https://www.buymeacoffee.com/bitzyid">
  <img src="https://img.shields.io/badge/Buy_Me_A_Coffee-Support-FFDD00?style=for-the-badge&logo=buy-me-a-coffee&logoColor=black" alt="Buy Me A Coffee" height="40"/>
</a>

### Other Ways to Support

- ⭐ **Star this repo** - It helps others find this project
- 🐛 **Report bugs** - Help us improve
- 💡 **Suggest features** - We love new ideas
- 📖 **Improve docs** - Make it easier for others
- 🌍 **Share** - Tell others about this project

</div>

## 📄 License

This project is licensed under the **MIT License** - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

<div align="center">

Special thanks to:

**OpenAI** for Sora 2 API • **Gorilla Toolkit** for Go libraries • **Threads** for UI inspiration

</div>

---

<div align="center">

### Powered by [**e.bitzy.id**](https://e.bitzy.id) 🚀

<sub>Built with ❤️ in Indonesia</sub>

<br/>

<a href="https://github.com/bicknicktick/sora2-GOLE">
  <img src="https://img.shields.io/github/stars/bicknicktick/sora2-GOLE?style=social" alt="GitHub Stars"/>
</a>

</div>

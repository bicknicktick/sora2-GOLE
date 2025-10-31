#!/bin/bash

# ========================================
#  SORA 2 GOLE - GitHub Push Script
#  Powered by e.bitzy.id
# ========================================

echo "🚀 SORA 2 GOLE - GitHub Push Script"
echo "===================================="
echo ""

# Check if git is initialized
if [ ! -d ".git" ]; then
    echo "📦 Initializing git repository..."
    git init
    echo "✅ Git initialized"
else
    echo "✅ Git already initialized"
fi

# Set the remote repository
REPO_URL="https://github.com/bicknicktick/sora2-GOLE.git"
echo ""
echo "🔗 Setting remote repository..."
echo "   Repository: $REPO_URL"

# Remove existing origin if exists
git remote remove origin 2>/dev/null

# Add new origin
git remote add origin $REPO_URL
echo "✅ Remote repository set"

# Create .env.example if not exists
if [ ! -f ".env.example" ]; then
    echo ""
    echo "📝 Creating .env.example..."
    cat > .env.example << 'EOF'
# OpenAI API key - REQUIRED FOR SORA VIDEO GENERATION
OPENAI_API_KEY=sk-proj-YOUR_API_KEY_HERE

# Server configuration
PORT=8090
DEBUG=true

# Use direct OpenAI API for Sora
USE_REPLICATE=false

# Use Sora 2 Pro for higher quality (requires more credits)
USE_SORA_PRO=false

# Mock mode for testing
USE_MOCK=false

# Proxy configuration for bypassing regional restrictions
USE_PROXY=false
PROXY_URL=http://localhost:8888
EOF
    echo "✅ .env.example created"
fi

# Stage all files
echo ""
echo "📦 Staging files..."
git add .
echo "✅ Files staged"

# Show status
echo ""
echo "📊 Git status:"
git status --short

# Commit
echo ""
echo "💾 Creating commit..."
COMMIT_MSG="🎬 Initial commit - SORA 2 GOLE

- ✨ Complete Sora 2 API implementation in Go
- 🎨 Threads-inspired dark theme UI
- 🔌 Direct OpenAI Sora 2 API integration
- 🔄 WebSocket real-time updates
- 📡 RESTful API endpoints
- 🧪 100% test coverage
- 🐳 Docker support
- 📚 Comprehensive documentation

Powered by e.bitzy.id
Support: https://paypal.me/bitzyid"

git commit -m "$COMMIT_MSG"
echo "✅ Commit created"

# Push to GitHub
echo ""
echo "🚀 Pushing to GitHub..."
echo "   Branch: main"
echo ""

# Try to push to main branch
git branch -M main
git push -u origin main

if [ $? -eq 0 ]; then
    echo ""
    echo "✅ Successfully pushed to GitHub!"
    echo ""
    echo "🎉 Your repository is live at:"
    echo "   https://github.com/bicknicktick/sora2-GOLE"
    echo ""
    echo "📖 Don't forget to:"
    echo "   1. Add a LICENSE file (MIT recommended)"
    echo "   2. Enable GitHub Actions for CI/CD"
    echo "   3. Set up GitHub Pages for documentation"
    echo "   4. Add topics: sora, openai, golang, video-generation, ai"
    echo ""
    echo "💖 Support the project:"
    echo "   PayPal: https://paypal.me/bitzyid"
    echo "   GitHub Sponsors: https://github.com/sponsors/bicknicktick"
    echo ""
    echo "Powered by e.bitzy.id 🚀"
else
    echo ""
    echo "⚠️  Push failed. You may need to:"
    echo "   1. Authenticate with GitHub (use personal access token)"
    echo "   2. Create the repository first at: https://github.com/new"
    echo "   3. Check your permissions"
    echo ""
    echo "To authenticate with token:"
    echo "   git remote set-url origin https://YOUR_TOKEN@github.com/bicknicktick/sora2-GOLE.git"
    echo ""
    echo "Or use SSH:"
    echo "   git remote set-url origin git@github.com:bicknicktick/sora2-GOLE.git"
fi

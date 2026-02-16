# Complete Setup Guide - Web UI

This guide will walk you through setting up and running the API Discovery Web UI from scratch.

## Table of Contents
1. [Prerequisites](#prerequisites)
2. [Installation](#installation)
3. [Configuration](#configuration)
4. [Running the Application](#running-the-application)
5. [Using the Interface](#using-the-interface)
6. [Troubleshooting](#troubleshooting)

## Prerequisites

### Required Software

**1. Go (1.21 or higher)**
```bash
# Check if installed
go version

# Install on macOS
brew install go

# Install on Ubuntu/Debian
sudo apt update
sudo apt install golang-go

# Install on Windows
# Download from: https://golang.org/dl/
```

**2. Node.js (18 or higher) and npm**
```bash
# Check if installed
node --version
npm --version

# Install on macOS
brew install node

# Install on Ubuntu/Debian
curl -fsSL https://deb.nodesource.com/setup_18.x | sudo -E bash -
sudo apt-get install -y nodejs

# Install on Windows
# Download from: https://nodejs.org/
```

**3. Anthropic API Key**
- Sign up at: https://console.anthropic.com/
- Navigate to API Keys
- Create a new key
- Save it securely

### System Requirements

- **OS**: macOS, Linux, or Windows (with WSL recommended)
- **RAM**: 4GB minimum, 8GB recommended
- **Disk Space**: 500MB for dependencies
- **Browser**: Chrome 90+, Firefox 88+, Safari 14+, or Edge 90+

## Installation

### Step 1: Extract the Project

```bash
# If you have the tar.gz file
tar -xzf api-discovery-bot.tar.gz
cd api-discovery-bot/web-ui
```

### Step 2: Run Setup Script

```bash
# Make scripts executable (if not already)
chmod +x setup.sh start-web-ui.sh

# Run setup
./setup.sh
```

This will:
- ✅ Verify Go and Node.js are installed
- ✅ Download Go dependencies for backend
- ✅ Install npm packages for frontend
- ✅ Verify all prerequisites are met

**Expected Output:**
```
==========================================
API Discovery Web UI - Setup
==========================================

✅ Go version: go1.21.x
✅ Node version: v18.x.x
✅ npm version: 9.x.x

📦 Setting up backend...
✅ Backend dependencies installed

📦 Setting up frontend...
✅ Frontend dependencies installed

==========================================
✅ Setup Complete!
==========================================

To start the application:
  ./start-web-ui.sh
```

### Step 3: Manual Setup (Alternative)

If the script doesn't work, you can set up manually:

**Backend:**
```bash
cd backend
go mod download
cd ..
```

**Frontend:**
```bash
cd frontend
npm install
cd ..
```

## Configuration

### Set Environment Variables

**Required: Anthropic API Key**

```bash
# Temporary (current session only)
export ANTHROPIC_API_KEY="your-anthropic-api-key-here"

# Permanent (add to shell profile)
# For bash
echo 'export ANTHROPIC_API_KEY="your-key"' >> ~/.bashrc
source ~/.bashrc

# For zsh
echo 'export ANTHROPIC_API_KEY="your-key"' >> ~/.zshrc
source ~/.zshrc
```

**Optional: Custom Ports**

Default ports:
- Backend: 8080
- Frontend: 3000

To change:

```bash
# Backend port
export PORT=8081

# Frontend port (edit vite.config.js)
cd frontend
# Change: server: { port: 3000 } to desired port
```

## Running the Application

### Quick Start (Recommended)

```bash
# From web-ui directory
./start-web-ui.sh
```

This will:
1. ✅ Check for API key
2. ✅ Start backend server (port 8080)
3. ✅ Start frontend dev server (port 3000)
4. ✅ Display URLs to access

**Expected Output:**
```
==========================================
API Discovery Web UI - Starting
==========================================

✅ ANTHROPIC_API_KEY is set

🚀 Starting backend server on port 8080...
⏳ Waiting for backend to start...
✅ Backend is running (PID: 12345)

🚀 Starting frontend on port 3000...
⏳ Waiting for frontend to start...

==========================================
✅ Application is running!
==========================================

🌐 Frontend: http://localhost:3000
🔌 Backend:  http://localhost:8080

Press Ctrl+C to stop all services
==========================================
```

### Manual Start (Alternative)

**Terminal 1 - Backend:**
```bash
cd backend
export ANTHROPIC_API_KEY="your-key"
PORT=8080 go run main.go
```

**Terminal 2 - Frontend:**
```bash
cd frontend
npm run dev
```

### Verifying It's Running

**Test Backend:**
```bash
curl http://localhost:8080/api/health
```

Expected response:
```json
{
  "status": "healthy",
  "services": 3,
  "loaded": [
    "Employee Service",
    "Department Service",
    "Payroll Service"
  ]
}
```

**Test Frontend:**
Open browser and navigate to: http://localhost:3000

## Using the Interface

### First Time Setup

1. **Open Browser**: Navigate to http://localhost:3000
2. **Welcome Screen**: You'll see:
   - List of loaded services
   - Example queries
   - Service details
3. **Click Example**: Try an example query
4. **Watch Response**: See the AI assistant respond

### Asking Questions

**Good Questions:**
- "Where can I get employee info?"
- "How do I retrieve department statistics?"
- "Which service handles salary data?"
- "Show me APIs for calculating bonuses"
- "Can I filter employees by department?"

**What You'll Get:**
- ✅ Service name
- ✅ Exact endpoint (method + URL)
- ✅ Parameters (required and optional)
- ✅ Example curl command
- ✅ Response format
- ✅ Service owner contact

### Interface Features

**1. Service Overview**
- Cards showing each microservice
- Click to see details
- Service URLs and contacts

**2. Chat Messages**
- Your messages: Right side, purple gradient
- Assistant: Left side, light gray
- Timestamps on each message
- Markdown formatting (code blocks, lists, etc.)

**3. Input Box**
- Type your question
- Press Enter to send
- Shift+Enter for new line
- Auto-resizing text area

**4. Example Queries**
- Click to automatically send
- Learn query patterns
- Quick way to start

## Troubleshooting

### Problem: "ANTHROPIC_API_KEY not set"

**Solution:**
```bash
export ANTHROPIC_API_KEY="your-key-here"
```

Verify:
```bash
echo $ANTHROPIC_API_KEY
```

### Problem: "Port 8080 already in use"

**Solution 1: Kill existing process**
```bash
# Find process
lsof -i :8080

# Kill it
kill -9 <PID>
```

**Solution 2: Use different port**
```bash
PORT=8081 go run main.go
```

### Problem: "Port 3000 already in use"

**Solution:**
```bash
# Kill process
lsof -i :3000 | grep LISTEN | awk '{print $2}' | xargs kill -9

# Or change port in vite.config.js
```

### Problem: "Cannot connect to backend"

**Check:**
1. Backend is running: `curl http://localhost:8080/api/health`
2. CORS settings in backend/main.go
3. Correct API URL in frontend

**Solution:**
```bash
# Restart backend
cd backend
go run main.go

# Check frontend API URL (should be http://localhost:8080)
```

### Problem: "Module not found" (Go)

**Solution:**
```bash
cd backend
go mod tidy
go mod download
```

### Problem: "Dependencies error" (npm)

**Solution:**
```bash
cd frontend
rm -rf node_modules package-lock.json
npm install
```

### Problem: "Slow responses"

**Possible causes:**
1. Network latency to Anthropic API
2. Large swagger files
3. System resources

**Solution:**
- Check internet connection
- Ensure sufficient RAM (4GB+)
- Close unnecessary applications

### Problem: "Markdown not rendering"

**Check:**
- React Markdown package installed
- Browser console for errors
- Try clearing browser cache

**Solution:**
```bash
cd frontend
npm install react-markdown
npm run dev
```

### Problem: "CORS errors in console"

**Solution:**
Edit `backend/main.go`:
```go
c := cors.New(cors.Options{
    AllowedOrigins: []string{
        "http://localhost:3000",
        "http://localhost:5173",
        // Add your custom origin
    },
    // ...
})
```

## Advanced Configuration

### Custom Styling

Edit `frontend/src/styles/App.css`:

```css
/* Change primary colors */
.header {
  background: your-color;
}

/* Change gradient */
background: linear-gradient(135deg, #your-color-1 0%, #your-color-2 100%);
```

### Adding Services

1. Create swagger.json in microservices folder
2. Update `backend/main.go`:

```go
services := []struct {
    name string
    path string
}{
    // ... existing ...
    {"Your Service", "../microservices/your-service/swagger.json"},
}
```

3. Restart backend

### Modifying AI Behavior

Edit system prompt in `backend/main.go`:

```go
systemPrompt := `You are an API Discovery Assistant...
[Add your custom instructions here]
` + knowledgeContext
```

## Development Tips

### Hot Reload

- **Frontend**: Automatic with Vite (changes apply instantly)
- **Backend**: Restart server (`Ctrl+C` then `go run main.go`)

### Debugging

**Backend logs:**
```bash
# Run with verbose logging
cd backend
go run main.go 2>&1 | tee backend.log
```

**Frontend console:**
- Open browser DevTools (F12)
- Check Console tab for errors
- Check Network tab for API calls

### Building for Production

**Frontend:**
```bash
cd frontend
npm run build
# Output in dist/ folder
```

**Backend:**
```bash
cd backend
go build -o api-server
./api-server
```

## Next Steps

1. ✅ Try different queries
2. ✅ Explore all example questions
3. ✅ Add your own microservices
4. ✅ Customize the UI theme
5. ✅ Share with your team

## Getting Help

- Check `web-ui/README.md` for detailed docs
- Read `VISUAL_GUIDE.md` for UI explanations
- Review main `README.md` for architecture
- Check `TESTING.md` for examples

## Quick Reference

```bash
# Setup
cd web-ui && ./setup.sh

# Start
./start-web-ui.sh

# Stop
Ctrl+C (in terminal running start-web-ui.sh)

# Check health
curl http://localhost:8080/api/health

# View logs
# Backend: In terminal running start script
# Frontend: Browser console (F12)

# Restart
Ctrl+C then ./start-web-ui.sh
```

---

**Ready to go!** 🚀

Just run: `./start-web-ui.sh` and open http://localhost:3000

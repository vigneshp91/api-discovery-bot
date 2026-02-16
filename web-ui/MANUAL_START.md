# Manual Start Instructions

If the automated scripts aren't working, follow these manual steps:

## Option 1: Using Two Terminals (Recommended)

### Terminal 1 - Backend

```bash
# Navigate to backend directory
cd web-ui/backend

# Set your API key
export ANTHROPIC_API_KEY="your-anthropic-api-key-here"

# Start the backend server
PORT=8080 go run main.go
```

You should see:
```
Loading API Knowledge Base...
Successfully loaded 3 microservices
🚀 API Discovery Backend running on http://localhost:8080
📚 Loaded services: [Employee Service Department Service Payroll Service]
Ready to accept chat requests!
```

**Keep this terminal running!**

### Terminal 2 - Frontend

```bash
# Navigate to frontend directory
cd web-ui/frontend

# Start the frontend dev server
npm run dev
```

You should see:
```
VITE v5.0.8  ready in XXX ms

➜  Local:   http://localhost:3000/
➜  Network: use --host to expose
```

**Keep this terminal running!**

### Open Browser

Navigate to: **http://localhost:3000**

## Option 2: Using tmux (Advanced)

```bash
# Start tmux session
tmux new-session -s api-discovery

# Split window horizontally
Ctrl+b "

# In first pane (backend)
cd web-ui/backend
export ANTHROPIC_API_KEY="your-key"
PORT=8080 go run main.go

# Switch to second pane
Ctrl+b o

# In second pane (frontend)
cd web-ui/frontend
npm run dev

# Detach from session (optional)
Ctrl+b d

# Reattach later
tmux attach -t api-discovery
```

## Option 3: Using screen (Alternative)

```bash
# Start backend in screen
screen -S backend
cd web-ui/backend
export ANTHROPIC_API_KEY="your-key"
PORT=8080 go run main.go
# Detach: Ctrl+a d

# Start frontend in screen
screen -S frontend
cd web-ui/frontend
npm run dev
# Detach: Ctrl+a d

# List screens
screen -ls

# Reattach to backend
screen -r backend

# Reattach to frontend
screen -r frontend
```

## Troubleshooting Manual Start

### Backend Won't Start

**Error: "ANTHROPIC_API_KEY environment variable not set"**
```bash
export ANTHROPIC_API_KEY="your-actual-key"
# Verify:
echo $ANTHROPIC_API_KEY
```

**Error: "Failed to load swagger docs"**
```bash
# Check you're in the right directory
pwd
# Should end with: /web-ui/backend

# Check swagger files exist
ls -la ../../microservices/*/swagger.json
```

**Error: "Port 8080 already in use"**
```bash
# Find what's using the port
lsof -i :8080

# Kill it
kill -9 <PID>

# Or use different port
PORT=8081 go run main.go
# Then update frontend proxy in vite.config.js
```

### Frontend Won't Start

**Error: "Cannot find module"**
```bash
# Reinstall dependencies
rm -rf node_modules package-lock.json
npm install
```

**Error: "Port 3000 already in use"**
```bash
# Kill the process
lsof -i :3000
kill -9 <PID>

# Or change port in vite.config.js
```

**Error: "npm: command not found"**
```bash
# Install Node.js
# macOS:
brew install node

# Linux:
curl -fsSL https://deb.nodesource.com/setup_18.x | sudo -E bash -
sudo apt-get install -y nodejs
```

### Backend Running but Frontend Can't Connect

**Error in browser console: "Failed to fetch" or "Network error"**

1. Verify backend is running:
```bash
curl http://localhost:8080/api/health
```

2. Check CORS settings in `backend/main.go`:
```go
AllowedOrigins: []string{
    "http://localhost:3000",
    "http://localhost:5173",
},
```

3. Check proxy in `frontend/vite.config.js`:
```javascript
proxy: {
  '/api': {
    target: 'http://localhost:8080',
    changeOrigin: true,
  }
}
```

## Verification Steps

### 1. Test Backend

```bash
# Health check
curl http://localhost:8080/api/health

# Expected response:
{
  "status": "healthy",
  "services": 3,
  "loaded": ["Employee Service", "Department Service", "Payroll Service"]
}

# Test chat endpoint
curl -X POST http://localhost:8080/api/chat \
  -H "Content-Type: application/json" \
  -d '{"message":"Where can I get employee info?"}'
```

### 2. Test Frontend

1. Open http://localhost:3000
2. Should see welcome screen with 3 service cards
3. Try clicking an example query
4. Should get a response in chat

### 3. Check Logs

**Backend logs:**
- Should show: "Loading API Knowledge Base..."
- Should show: "Successfully loaded 3 microservices"
- Each request shows: "Received query: ..."

**Frontend logs:**
- Open browser DevTools (F12)
- Console should be clear of errors
- Network tab should show successful POST to /api/chat

## Environment Variables

Make sure these are set correctly:

```bash
# Required
export ANTHROPIC_API_KEY="sk-ant-..."

# Optional
export PORT=8080  # Backend port (default: 8080)

# Verify
env | grep ANTHROPIC
```

## Directory Structure Verification

Make sure you're in the right location:

```bash
# From project root
ls -la
# Should see: web-ui/ microservices/ agent/ README.md

cd web-ui
ls -la
# Should see: backend/ frontend/ setup.sh start-web-ui.sh

cd backend
ls -la
# Should see: main.go go.mod

cd ../frontend
ls -la
# Should see: src/ package.json vite.config.js index.html
```

## Process Management

### Check Running Processes

```bash
# Find backend
ps aux | grep "go run main.go"

# Find frontend
ps aux | grep "vite"
```

### Stop Processes

```bash
# Stop backend
pkill -f "go run main.go"

# Stop frontend
pkill -f "vite"

# Or by port
lsof -ti:8080 | xargs kill -9
lsof -ti:3000 | xargs kill -9
```

## Quick Reference Card

```
┌─────────────────────────────────────────────────────────┐
│           API Discovery Web UI - Quick Start            │
├─────────────────────────────────────────────────────────┤
│                                                          │
│  Terminal 1 (Backend):                                  │
│  $ cd web-ui/backend                                    │
│  $ export ANTHROPIC_API_KEY="your-key"                  │
│  $ PORT=8080 go run main.go                             │
│                                                          │
│  Terminal 2 (Frontend):                                 │
│  $ cd web-ui/frontend                                   │
│  $ npm run dev                                          │
│                                                          │
│  Browser:                                               │
│  → http://localhost:3000                                │
│                                                          │
│  Test Backend:                                          │
│  $ curl http://localhost:8080/api/health                │
│                                                          │
│  Stop:                                                  │
│  Ctrl+C in each terminal                                │
│                                                          │
└─────────────────────────────────────────────────────────┘
```

## Still Having Issues?

1. **Check all prerequisites:**
   - Go 1.21+ installed: `go version`
   - Node.js 18+ installed: `node --version`
   - npm installed: `npm --version`

2. **Verify setup completed:**
   ```bash
   cd web-ui
   ./setup.sh
   ```

3. **Check file permissions:**
   ```bash
   chmod +x *.sh
   ```

4. **Try cleaning and reinstalling:**
   ```bash
   # Backend
   cd backend
   rm -rf go.sum
   go mod tidy
   go mod download
   
   # Frontend
   cd ../frontend
   rm -rf node_modules package-lock.json
   npm install
   ```

5. **Read the logs carefully** - error messages usually point to the issue

6. **Check the documentation:**
   - `README.md` - Overview
   - `SETUP_GUIDE.md` - Detailed setup
   - `WEB_UI_OVERVIEW.md` - Complete reference

## Success Indicators

✅ Backend started successfully:
- Console shows "Ready to accept chat requests!"
- `curl localhost:8080/api/health` returns JSON

✅ Frontend started successfully:
- Console shows "Local: http://localhost:3000"
- Browser loads the welcome screen

✅ Integration working:
- Can send messages in the UI
- Receive responses from the assistant
- No errors in browser console

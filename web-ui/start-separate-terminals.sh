#!/bin/bash

# Simple startup script for API Discovery Web UI

echo "=========================================="
echo "API Discovery Web UI - Quick Start"
echo "=========================================="
echo ""

# Check API key
if [ -z "$ANTHROPIC_API_KEY" ]; then
    echo "❌ ANTHROPIC_API_KEY not set"
    echo "Run: export ANTHROPIC_API_KEY='your-key'"
    exit 1
fi

echo "✅ Starting services..."
echo ""
echo "This will open 2 terminal windows:"
echo "  1. Backend (Go server)"
echo "  2. Frontend (React app)"
echo ""
echo "Press Ctrl+C in each window to stop them."
echo ""
sleep 2

# Detect OS for terminal command
if [[ "$OSTYPE" == "darwin"* ]]; then
    # macOS
    osascript -e 'tell app "Terminal" to do script "cd \"'"$(pwd)"'/backend\" && export ANTHROPIC_API_KEY=\"'"$ANTHROPIC_API_KEY"'\" && echo \"🚀 Starting Backend...\" && PORT=8080 go run main.go"'
    sleep 2
    osascript -e 'tell app "Terminal" to do script "cd \"'"$(pwd)"'/frontend\" && echo \"🚀 Starting Frontend...\" && npm run dev"'
elif [[ "$OSTYPE" == "linux-gnu"* ]]; then
    # Linux
    if command -v gnome-terminal &> /dev/null; then
        gnome-terminal -- bash -c "cd $(pwd)/backend && export ANTHROPIC_API_KEY='$ANTHROPIC_API_KEY' && echo '🚀 Starting Backend...' && PORT=8080 go run main.go; exec bash"
        sleep 2
        gnome-terminal -- bash -c "cd $(pwd)/frontend && echo '🚀 Starting Frontend...' && npm run dev; exec bash"
    elif command -v xterm &> /dev/null; then
        xterm -e "cd $(pwd)/backend && export ANTHROPIC_API_KEY='$ANTHROPIC_API_KEY' && PORT=8080 go run main.go" &
        sleep 2
        xterm -e "cd $(pwd)/frontend && npm run dev" &
    else
        echo "⚠️  Could not detect terminal emulator"
        echo "Please start manually:"
        echo ""
        echo "Terminal 1:"
        echo "  cd backend"
        echo "  export ANTHROPIC_API_KEY='$ANTHROPIC_API_KEY'"
        echo "  PORT=8080 go run main.go"
        echo ""
        echo "Terminal 2:"
        echo "  cd frontend"
        echo "  npm run dev"
        exit 1
    fi
else
    echo "⚠️  Unsupported OS: $OSTYPE"
    echo "Please start manually in separate terminals"
    exit 1
fi

echo ""
echo "✅ Services starting in new windows!"
echo ""
echo "🌐 Frontend will be at: http://localhost:3000"
echo "🔌 Backend will be at:  http://localhost:8080"
echo ""
echo "Wait a few seconds for services to start, then open:"
echo "  http://localhost:3000"
echo ""
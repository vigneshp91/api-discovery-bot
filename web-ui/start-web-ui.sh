#!/bin/bash

echo "=========================================="
echo "API Discovery Web UI - Starting"
echo "=========================================="
echo ""

# Check if ANTHROPIC_API_KEY is set
if [ -z "$ANTHROPIC_API_KEY" ]; then
    echo "❌ Error: ANTHROPIC_API_KEY environment variable is not set"
    echo ""
    echo "Please set your API key:"
    echo "  export ANTHROPIC_API_KEY='your-api-key-here'"
    echo ""
    exit 1
fi

echo "✅ ANTHROPIC_API_KEY is set"
echo ""

# Create log directory
mkdir -p logs

# Function to kill background processes on exit
cleanup() {
    echo ""
    echo "🛑 Shutting down services..."
    if [ ! -z "$BACKEND_PID" ]; then
        kill $BACKEND_PID 2>/dev/null
        echo "   ✓ Backend stopped"
    fi
    if [ ! -z "$FRONTEND_PID" ]; then
        kill $FRONTEND_PID 2>/dev/null
        echo "   ✓ Frontend stopped"
    fi
    exit 0
}

trap cleanup SIGINT SIGTERM EXIT

# Start backend
echo "🚀 Starting backend server on port 8080..."
cd backend
PORT=8080 go run main.go > ../logs/backend.log 2>&1 &
BACKEND_PID=$!
cd ..

# Wait for backend to be ready
echo "⏳ Waiting for backend to start..."
sleep 3

# Check if backend is running
if ! kill -0 $BACKEND_PID 2>/dev/null; then
    echo "❌ Backend failed to start"
    echo "Check logs/backend.log for details"
    cat logs/backend.log
    exit 1
fi

echo "✅ Backend is running (PID: $BACKEND_PID)"
echo ""

# Start frontend
echo "🚀 Starting frontend on port 3000..."
cd frontend
npm run dev > ../logs/frontend.log 2>&1 &
FRONTEND_PID=$!
cd ..

# Wait for frontend to be ready
echo "⏳ Waiting for frontend to start..."
sleep 5

# Check if frontend is running
if ! kill -0 $FRONTEND_PID 2>/dev/null; then
    echo "❌ Frontend failed to start"
    echo "Check logs/frontend.log for details"
    exit 1
fi

echo ""
echo "=========================================="
echo "✅ Application is running!"
echo "=========================================="
echo ""
echo "🌐 Frontend: http://localhost:3000"
echo "🔌 Backend:  http://localhost:8080"
echo ""
echo "📝 Logs saved to:"
echo "   - logs/backend.log"
echo "   - logs/frontend.log"
echo ""
echo "💡 Open http://localhost:3000 in your browser"
echo ""
echo "Press Ctrl+C to stop all services"
echo "=========================================="
echo ""

# Keep script running and wait for interrupt
while true; do
    # Check if processes are still running
    if ! kill -0 $BACKEND_PID 2>/dev/null; then
        echo "❌ Backend process died unexpectedly"
        echo "Check logs/backend.log for details"
        cleanup
    fi
    if ! kill -0 $FRONTEND_PID 2>/dev/null; then
        echo "❌ Frontend process died unexpectedly"
        echo "Check logs/frontend.log for details"
        cleanup
    fi
    sleep 2
done

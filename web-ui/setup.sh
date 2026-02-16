#!/bin/bash

echo "=========================================="
echo "API Discovery Web UI - Setup"
echo "=========================================="
echo ""

# Check prerequisites
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed"
    exit 1
fi

if ! command -v node &> /dev/null; then
    echo "❌ Node.js is not installed"
    exit 1
fi

echo "✅ Go version: $(go version)"
echo "✅ Node version: $(node --version)"
echo "✅ npm version: $(npm --version)"
echo ""

# Setup backend
echo "📦 Setting up backend..."
cd backend
go mod download
if [ $? -ne 0 ]; then
    echo "❌ Failed to download Go dependencies"
    exit 1
fi
echo "✅ Backend dependencies installed"
cd ..
echo ""

# Setup frontend
echo "📦 Setting up frontend..."
cd frontend
npm install
if [ $? -ne 0 ]; then
    echo "❌ Failed to install npm dependencies"
    exit 1
fi
echo "✅ Frontend dependencies installed"
cd ..
echo ""

echo "=========================================="
echo "✅ Setup Complete!"
echo "=========================================="
echo ""
echo "To start the application:"
echo "  ./start-web-ui.sh"
echo ""

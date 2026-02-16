#!/bin/bash

# API Discovery Bot - Quick Start Script

echo "==================================="
echo "API Discovery Bot - Quick Start"
echo "==================================="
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

# Check Go installation
if ! command -v go &> /dev/null; then
    echo "❌ Error: Go is not installed"
    echo "Please install Go 1.21+ from https://golang.org/dl/"
    exit 1
fi

echo "✅ Go is installed: $(go version)"
echo ""

# Install agent dependencies
echo "📦 Installing agent dependencies..."
cd agent
go mod download
if [ $? -ne 0 ]; then
    echo "❌ Failed to download dependencies"
    exit 1
fi
echo "✅ Dependencies installed"
echo ""

# Run the agent
echo "🚀 Starting API Discovery Agent..."
echo ""
echo "You can now ask questions like:"
echo "  - Where can I get employee info?"
echo "  - How do I get department statistics?"
echo "  - Show me APIs for payroll information"
echo ""
echo "Type 'exit' to quit"
echo ""
echo "==================================="
echo ""

go run main.go

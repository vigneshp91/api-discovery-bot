# API Discovery Web UI

A modern, intuitive web interface for the API Discovery chatbot.

## Features

✨ **Modern Chat Interface**: Clean, responsive design with real-time messaging
🎨 **Beautiful UI**: Gradient themes and smooth animations
📱 **Fully Responsive**: Works on desktop, tablet, and mobile
💬 **Markdown Support**: Rich text formatting in responses
🚀 **Real-time Updates**: Instant responses from the AI assistant
📊 **Service Overview**: See all loaded microservices at a glance
💡 **Example Queries**: Quick-start buttons with common questions

## Tech Stack

### Backend
- **Go 1.21+**: Backend server
- **Gorilla Mux**: HTTP routing
- **Anthropic SDK**: Claude AI integration
- **CORS**: Cross-origin support

### Frontend
- **React 18**: UI framework
- **Vite**: Build tool and dev server
- **Axios**: HTTP client
- **React Markdown**: Markdown rendering
- **CSS3**: Custom styling with animations

## Prerequisites

- Go 1.21 or higher
- Node.js 18+ and npm
- Anthropic API Key

## Quick Start

### 1. Setup (First Time Only)

```bash
cd web-ui
./setup.sh
```

This will:
- Install Go dependencies for backend
- Install npm packages for frontend
- Verify all prerequisites

### 2. Set Your API Key

```bash
export ANTHROPIC_API_KEY="your-anthropic-api-key"
```

### 3. Start the Application

```bash
./start-web-ui.sh
```

This starts both backend and frontend servers:
- **Frontend**: http://localhost:3000
- **Backend API**: http://localhost:8080

### 4. Open Your Browser

Navigate to: **http://localhost:3000**

## Manual Setup (Alternative)

If you prefer to start services separately:

### Backend

```bash
cd backend
export ANTHROPIC_API_KEY="your-key"
go mod download
PORT=8080 go run main.go
```

### Frontend

```bash
cd frontend
npm install
npm run dev
```

## Project Structure

```
web-ui/
├── backend/
│   ├── main.go           # Go server with API endpoints
│   └── go.mod            # Go dependencies
├── frontend/
│   ├── src/
│   │   ├── App.jsx       # Main React component
│   │   ├── main.jsx      # Entry point
│   │   └── styles/       # CSS files
│   ├── index.html        # HTML template
│   ├── package.json      # npm dependencies
│   └── vite.config.js    # Vite configuration
├── setup.sh              # Setup script
├── start-web-ui.sh       # Start script
└── README.md             # This file
```

## API Endpoints

### Backend API

**POST /api/chat**
- Send a message to the chatbot
- Request: `{ "message": "your question" }`
- Response: `{ "response": "AI response", "timestamp": "2024-..." }`

**GET /api/health**
- Check backend health status
- Response: `{ "status": "healthy", "services": 3, "loaded": [...] }`

**GET /api/services**
- Get list of loaded microservices
- Response: `[{ "name": "...", "description": "...", ... }]`

## Usage Examples

### Example Queries

Try asking:
- "Where can I get employee info?"
- "How do I retrieve department statistics?"
- "Which service handles salary data?"
- "Show me all payroll-related APIs"
- "Can I filter employees by department?"

### Expected Responses

The assistant provides:
- ✅ Service name and ownership
- ✅ Exact API endpoints with HTTP methods
- ✅ Required and optional parameters
- ✅ Example curl commands
- ✅ Response format details

## Features in Detail

### 1. Welcome Screen
- Overview of all loaded services
- Quick example queries
- Service metadata display

### 2. Chat Interface
- User messages on the right (purple gradient)
- Assistant messages on the left (light gray)
- Timestamps for each message
- Typing indicator during processing

### 3. Message Formatting
- **Markdown support**: Headers, lists, code blocks
- **Syntax highlighting**: For code snippets
- **Auto-scroll**: To latest message
- **Responsive layout**: Adapts to screen size

### 4. Input Area
- Multi-line support (Shift+Enter)
- Send button with animation
- Input validation
- Keyboard shortcuts

## Customization

### Changing Colors

Edit `frontend/src/styles/App.css`:

```css
/* Primary gradient */
background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);

/* You can change to any gradient */
background: linear-gradient(135deg, #your-color-1 0%, #your-color-2 100%);
```

### Adding New Services

1. Add Swagger JSON to microservices directory
2. Update `backend/main.go`:

```go
services := []struct {
    name string
    path string
}{
    // ... existing services ...
    {"New Service", "../microservices/new-service/swagger.json"},
}
```

3. Restart backend

### Modifying System Prompt

Edit the system prompt in `backend/main.go` in the `QueryAgent` function:

```go
systemPrompt := `You are an API Discovery Assistant...
[Your custom instructions here]
` + knowledgeContext
```

## Troubleshooting

### Port Already in Use

**Backend (8080)**:
```bash
# Find and kill process
lsof -ti:8080 | xargs kill -9

# Or change port
PORT=8081 go run main.go
```

**Frontend (3000)**:
```bash
# Kill process
lsof -ti:3000 | xargs kill -9

# Or change in vite.config.js
```

### API Key Issues

```bash
# Verify it's set
echo $ANTHROPIC_API_KEY

# Set it
export ANTHROPIC_API_KEY="your-key"

# Or add to ~/.bashrc for persistence
echo 'export ANTHROPIC_API_KEY="your-key"' >> ~/.bashrc
source ~/.bashrc
```

### CORS Errors

The backend includes CORS middleware configured for:
- `http://localhost:3000` (Vite default)
- `http://localhost:5173` (Vite alternative)

To add more origins, edit `backend/main.go`:

```go
c := cors.New(cors.Options{
    AllowedOrigins: []string{
        "http://localhost:3000",
        "http://localhost:5173",
        "http://your-custom-origin",
    },
    // ...
})
```

### Module Not Found (Go)

```bash
cd backend
go mod tidy
go mod download
```

### Dependencies Error (npm)

```bash
cd frontend
rm -rf node_modules package-lock.json
npm install
```

## Development

### Hot Reload

Both servers support hot reload:
- **Backend**: Restart with `go run main.go`
- **Frontend**: Automatic with Vite

### Building for Production

**Frontend**:
```bash
cd frontend
npm run build
# Output in dist/
```

**Backend**:
```bash
cd backend
go build -o api-server
./api-server
```

## Performance

- **Backend Response Time**: 1-2 seconds per query
- **Frontend Load Time**: < 1 second
- **Memory Usage**: ~50MB (backend), ~100MB (frontend)
- **Concurrent Users**: Supports multiple simultaneous chats

## Browser Support

- ✅ Chrome 90+
- ✅ Firefox 88+
- ✅ Safari 14+
- ✅ Edge 90+

## Security Notes

- API key is server-side only (not exposed to frontend)
- CORS configured for specific origins
- Input validation on both client and server
- No sensitive data logged

## Future Enhancements

- [ ] User authentication
- [ ] Chat history persistence
- [ ] Export conversation
- [ ] Dark mode toggle
- [ ] Voice input
- [ ] Multiple language support
- [ ] API usage analytics
- [ ] Service health indicators
- [ ] Favorite queries
- [ ] Share conversations

## Contributing

To add new features:

1. Backend changes: Modify `backend/main.go`
2. Frontend changes: Modify `frontend/src/App.jsx`
3. Styling: Edit `frontend/src/styles/App.css`
4. Test thoroughly before committing

## License

MIT License - Same as parent project

---

## Quick Commands Reference

```bash
# Setup (first time)
./setup.sh

# Start everything
./start-web-ui.sh

# Start backend only
cd backend && PORT=8080 go run main.go

# Start frontend only
cd frontend && npm run dev

# Install dependencies
cd backend && go mod download
cd frontend && npm install

# Build for production
cd frontend && npm run build
```

**Need Help?** Check the main project README or open an issue.

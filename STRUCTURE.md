# Project Structure

```
api-discovery-bot/
├── README.md                          # Main documentation
├── TESTING.md                         # Testing guide with examples
├── start.sh                           # Quick start script
│
├── microservices/                     # Microservices directory
│   ├── employee-service/
│   │   ├── main.go                   # Employee service implementation
│   │   └── swagger.json              # Employee API documentation
│   │
│   ├── department-service/
│   │   ├── main.go                   # Department service implementation
│   │   └── swagger.json              # Department API documentation
│   │
│   └── payroll-service/
│       ├── main.go                   # Payroll service implementation
│       └── swagger.json              # Payroll API documentation
│
└── agent/                             # AI Agent directory
    ├── go.mod                        # Go dependencies
    ├── main.go                       # Interactive chatbot
    └── demo.go                       # Demo mode (no user input)
```

## File Descriptions

### Root Level

**README.md**
- Complete project documentation
- Setup instructions
- Usage examples
- Architecture overview

**TESTING.md**
- Detailed testing guide
- Expected query/response examples
- Troubleshooting tips
- Success criteria

**start.sh**
- Quick start script
- Checks prerequisites
- Installs dependencies
- Launches agent

### Microservices

Each microservice contains:

**main.go**
- RESTful API implementation
- Route handlers
- Swagger annotations
- Mock data responses

**swagger.json**
- OpenAPI/Swagger 2.0 specification
- Complete API documentation
- Endpoint definitions
- Request/response schemas

#### Employee Service (Port 8001)
Endpoints:
- `GET /api/v1/employees` - List all employees
- `GET /api/v1/employees/{id}` - Get employee by ID
- `POST /api/v1/employees` - Create new employee
- `GET /api/v1/employees/{id}/contact` - Get contact info

#### Department Service (Port 8002)
Endpoints:
- `GET /api/v1/departments` - List all departments
- `GET /api/v1/departments/{id}` - Get department by ID
- `GET /api/v1/departments/{id}/stats` - Get department statistics
- `GET /api/v1/departments/{id}/employees` - Get department employees

#### Payroll Service (Port 8003)
Endpoints:
- `GET /api/v1/payroll` - Get payroll information
- `GET /api/v1/payroll/{employeeId}/paystub/{period}` - Get pay stub
- `GET /api/v1/payroll/{employeeId}/salary-history` - Get salary history
- `GET /api/v1/payroll/{employeeId}/calculate-bonus` - Calculate bonus

### Agent

**go.mod**
- Go module definition
- Anthropic SDK dependency
- Required packages

**main.go** (Interactive Mode)
- Loads Swagger documents
- Builds knowledge base context
- Interactive command-line interface
- Real-time query processing using Claude API
- Formatted response output

Key Functions:
- `LoadSwaggerDocs()` - Reads all swagger.json files
- `BuildKnowledgeBaseContext()` - Creates API context
- `QueryAgent()` - Sends query to Claude API
- `main()` - Interactive loop

**demo.go** (Demo Mode)
- Same core functionality as main.go
- Runs predefined queries automatically
- No user input required
- Perfect for testing and demonstrations

## Data Flow

```
User Query
    ↓
Agent (main.go)
    ↓
LoadSwaggerDocs() → Reads swagger.json files
    ↓
BuildKnowledgeBaseContext() → Creates formatted context
    ↓
QueryAgent() → Sends to Claude API with:
    - System prompt (role definition)
    - Knowledge base (all API docs)
    - User query
    ↓
Claude API → Processes query and returns answer
    ↓
Response → Formatted and displayed to user
```

## Key Technologies

- **Golang**: Microservices and agent implementation
- **Anthropic Claude API**: Natural language understanding
- **Swagger/OpenAPI**: API documentation standard
- **Gorilla Mux**: HTTP routing (for services)
- **Anthropic SDK**: Go client for Claude API

## Size Metrics

- **Total Files**: 11
- **Lines of Code**: ~1,500
- **Microservices**: 3 (each ~150 LOC)
- **Agent Core**: ~200 LOC
- **Swagger Docs**: ~700 LOC (JSON)
- **Documentation**: ~900 LOC (Markdown)

## Dependencies

### For Agent
```go
require (
    github.com/anthropics/anthropic-sdk-go v0.2.0-alpha.5
)
```

### For Microservices (Optional - only if running services)
```go
require (
    github.com/gorilla/mux
    github.com/swaggo/http-swagger
)
```

## Configuration

### Environment Variables
- `ANTHROPIC_API_KEY` - Required for agent to work

### Ports
- `8001` - Employee Service
- `8002` - Department Service
- `8003` - Payroll Service

## Usage Modes

### 1. Agent Only (Recommended for POC)
```bash
cd agent
export ANTHROPIC_API_KEY="your-key"
go run main.go          # Interactive
# or
go run demo.go          # Automatic demo
```

### 2. Full Stack (Agent + Services)
```bash
# Terminal 1-3: Start services
cd microservices/employee-service && go run main.go
cd microservices/department-service && go run main.go
cd microservices/payroll-service && go run main.go

# Terminal 4: Start agent
cd agent && go run main.go
```

## Extensibility

### Adding New Services

1. Create new service directory:
```bash
mkdir microservices/new-service
```

2. Create main.go with Swagger annotations

3. Generate swagger.json

4. Update agent/main.go:
```go
services := []struct {
    name string
    path string
}{
    // ... existing services ...
    {"New Service", "../microservices/new-service/swagger.json"},
}
```

5. Restart agent

### Customizing Agent Behavior

Modify the system prompt in `QueryAgent()`:
```go
systemPrompt := `You are an API Discovery Assistant...
[Add custom instructions here]
` + knowledgeContext
```

## Best Practices

1. **Keep Swagger docs up-to-date** - Agent relies on accurate documentation
2. **Use descriptive endpoint names** - Helps Claude understand intent
3. **Include rich descriptions** - Better context = better responses
4. **Document all parameters** - Required for complete API information
5. **Maintain service contacts** - Essential for developer support

## Future Enhancements

- [ ] Web UI using React/Vue
- [ ] Database for query history
- [ ] API usage analytics
- [ ] Multi-tenant support
- [ ] Real-time service health checks
- [ ] Automatic Swagger generation
- [ ] Integration tests
- [ ] Docker containerization
- [ ] Kubernetes deployment configs

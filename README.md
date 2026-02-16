# API Discovery Chatbot POC

An AI-powered chatbot that helps developers discover and query microservice APIs using natural language.

## Architecture

This POC consists of:

1. **3 Microservices** (Golang):
   - Employee Service (port 8001)
   - Department Service (port 8002)
   - Payroll Service (port 8003)

2. **AI Agent** (Golang):
   - Reads Swagger documentation from all services
   - Uses Claude API to understand natural language queries
   - Returns relevant API information with examples

3. **Web UI** (React + Go):
   - Modern chat interface (React + Vite)
   - RESTful backend API (Go)
   - Real-time messaging with markdown support
   - Responsive design for all devices

## Prerequisites

- Go 1.21+
- Anthropic API Key
- (Optional) curl for testing

## Setup

### Option 1: Web UI (Recommended)

```bash
# 1. Set your API key
export ANTHROPIC_API_KEY="your-api-key-here"

# 2. Setup and start
cd web-ui
./setup.sh
./start-web-ui.sh

# 3. Open browser
# Navigate to http://localhost:3000
```

### Option 2: Command Line Agent

```bash
export ANTHROPIC_API_KEY="your-api-key-here"
```

### 2. Install Dependencies

```bash
# For the agent
cd agent
go mod download
cd ..
```

### 3. Run the Services (Optional)

The microservices are not required to be running since the agent reads from swagger.json files.
However, if you want to test the actual APIs:

```bash
# Terminal 1 - Employee Service
cd microservices/employee-service
go mod init employee-service
go get github.com/gorilla/mux
go get github.com/swaggo/http-swagger
go run main.go

# Terminal 2 - Department Service
cd microservices/department-service
go mod init department-service
go get github.com/gorilla/mux
go get github.com/swaggo/http-swagger
go run main.go

# Terminal 3 - Payroll Service
cd microservices/payroll-service
go mod init payroll-service
go get github.com/gorilla/mux
go get github.com/swaggo/http-swagger
go run main.go
```

### 4. Run the AI Agent

```bash
cd agent
go run main.go
```

## Usage

### Web UI (Recommended)

After starting with `./start-web-ui.sh`, open **http://localhost:3000** in your browser:

**Features:**
- 💬 Modern chat interface with real-time responses
- 📱 Fully responsive design (desktop, tablet, mobile)
- ✨ Markdown formatting for code blocks and lists
- 🎨 Beautiful gradient theme
- 💡 Example queries to get started quickly
- 📊 See all loaded services at a glance

### Command Line Interface

Once the agent is running, you can ask natural language questions:

### Example Queries

**Query 1: Finding Employee Information**
```
You: Where can I get employee info?

🤖 Assistant: You can get employee information from the Employee Service. Here are the available endpoints:

GET /api/v1/employees/{id}
- Summary: Get employee by ID
- Description: Retrieve detailed information about a specific employee
- Parameters:
  - id (path): Employee ID [required: true]
- Response: Returns Employee object with id, name, email, department, position, salary

Example curl:
curl -X GET "http://localhost:8001/api/v1/employees/emp-001"

Service Owner: employee-team@company.com
```

**Query 2: Finding Department Statistics**
```
You: How do I get department statistics?

🤖 Assistant: Department statistics are available through the Department Service:

GET /api/v1/departments/{id}/stats
- Summary: Get department statistics
- Description: Retrieve statistics and metrics for a department
- Parameters:
  - id (path): Department ID [required: true]

Returns: DepartmentStats object containing:
- employee_count
- average_salary
- open_positions

Example:
curl -X GET "http://localhost:8002/api/v1/departments/dept-001/stats"

Contact: department-team@company.com
```

**Query 3: Salary Information**
```
You: Which service handles salary history?

🤖 Assistant: Salary history is managed by the Payroll Service:

GET /api/v1/payroll/{employeeId}/salary-history
- Summary: Get salary history
- Description: Retrieve the complete salary history for an employee
- Parameters:
  - employeeId (path): Employee ID [required: true]

Response: Array of SalaryHistory objects showing:
- effective_date
- previous_salary
- new_salary
- reason

Example:
curl -X GET "http://localhost:8003/api/v1/payroll/emp-001/salary-history"

Service Owner: payroll-team@company.com
```

**Query 4: Finding All Employee-Related APIs**
```
You: Show me all APIs related to employees

🤖 Assistant: Here are all employee-related APIs across services:

EMPLOYEE SERVICE (http://localhost:8001/api/v1):
1. GET /employees - List all employees
2. GET /employees/{id} - Get specific employee
3. POST /employees - Create new employee
4. GET /employees/{id}/contact - Get employee contact info

DEPARTMENT SERVICE (http://localhost:8002/api/v1):
1. GET /departments/{id}/employees - List employees in a department

PAYROLL SERVICE (http://localhost:8003/api/v1):
1. GET /payroll?employeeId={id} - Get employee payroll
2. GET /payroll/{employeeId}/paystub/{period} - Get pay stub
3. GET /payroll/{employeeId}/salary-history - Get salary history
4. GET /payroll/{employeeId}/calculate-bonus - Calculate bonus

Contact the respective service teams for access.
```

## How It Works

1. **Knowledge Base Loading**: The agent loads all Swagger JSON files from the microservices
2. **Context Building**: Creates a comprehensive context with all API endpoints, parameters, and responses
3. **Query Processing**: Uses Claude API to:
   - Understand the user's intent
   - Search through the API documentation
   - Format relevant information clearly
4. **Response Generation**: Provides structured responses with:
   - Service name and ownership
   - Exact API endpoints
   - Required/optional parameters
   - Example curl commands
   - Contact information

## Features

- ✅ Natural language API discovery
- ✅ Multi-service search
- ✅ Detailed endpoint information
- ✅ Parameter specifications
- ✅ Example curl commands
- ✅ Service ownership info
- ✅ No need for services to be running

## API Documentation

Each microservice includes:

### Employee Service
- Employee CRUD operations
- Contact information retrieval
- Department filtering

### Department Service
- Department information
- Department statistics (employee count, budget)
- Employee listings by department

### Payroll Service
- Payroll information
- Pay stubs
- Salary history
- Bonus calculations

## Extending the System

To add new microservices:

1. Create the service with Swagger annotations
2. Generate `swagger.json` file
3. Add the service path to `LoadSwaggerDocs()` in `agent/main.go`
4. Restart the agent

## Testing API Endpoints

```bash
# Employee Service
curl http://localhost:8001/api/v1/employees
curl http://localhost:8001/api/v1/employees/emp-001

# Department Service
curl http://localhost:8002/api/v1/departments
curl http://localhost:8002/api/v1/departments/dept-001/stats

# Payroll Service
curl "http://localhost:8003/api/v1/payroll?employeeId=emp-001"
curl http://localhost:8003/api/v1/payroll/emp-001/salary-history
```

## Architecture Benefits

- **Centralized Discovery**: One place to find all APIs
- **Natural Language**: No need to browse multiple Swagger UIs
- **Context-Aware**: Claude understands intent and suggests related APIs
- **Up-to-Date**: Reads directly from Swagger docs
- **Scalable**: Easy to add new services

## Future Enhancements

- [ ] Web UI for the chatbot
- [ ] Real-time API health checks
- [ ] API usage examples with code snippets
- [ ] Integration with API gateway
- [ ] Historical query analytics
- [ ] API versioning support
- [ ] Rate limiting information
- [ ] Authentication/authorization details

## License

MIT

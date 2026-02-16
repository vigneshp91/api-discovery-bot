# Testing Guide and Examples

## Quick Test Commands

### Test the Demo (No User Input Required)

```bash
cd agent
export ANTHROPIC_API_KEY="your-api-key"
go run demo.go
```

This runs 4 predefined queries automatically.

### Test Interactive Mode

```bash
cd agent
export ANTHROPIC_API_KEY="your-api-key"
go run main.go
```

## Example Query & Response Scenarios

### Scenario 1: Basic Employee Information

**Query:** "Where can I get employee info?"

**Expected Response:**
```
You can retrieve employee information from the Employee Service:

**Primary Endpoint:**
GET http://localhost:8001/api/v1/employees/{id}
- Get detailed information about a specific employee
- Required parameter: id (path) - Employee ID
- Returns: Employee object with all details

**List All Employees:**
GET http://localhost:8001/api/v1/employees
- Get all employees with optional department filtering
- Optional parameter: department (query) - Filter by department

**Example curl commands:**
curl -X GET "http://localhost:8001/api/v1/employees/emp-001"
curl -X GET "http://localhost:8001/api/v1/employees?department=Engineering"

**Service Owner:** employee-team@company.com
```

### Scenario 2: Department Statistics

**Query:** "How do I get department statistics?"

**Expected Response:**
```
Department statistics are available from the Department Service:

**Endpoint:**
GET http://localhost:8002/api/v1/departments/{id}/stats
- Retrieve statistics and metrics for a department
- Required parameter: id (path) - Department ID

**Response includes:**
- employee_count: Number of employees in the department
- average_salary: Average salary across the department
- open_positions: Number of open job positions

**Example:**
curl -X GET "http://localhost:8002/api/v1/departments/dept-001/stats"

**Service Owner:** department-team@company.com
```

### Scenario 3: Payroll Information

**Query:** "Show me APIs for payroll information"

**Expected Response:**
```
The Payroll Service provides several endpoints for payroll data:

1. **Get Payroll Information:**
   GET http://localhost:8003/api/v1/payroll
   - Required: employeeId (query parameter)
   - Optional: period (query parameter) - Format: YYYY-MM
   
2. **Get Pay Stub:**
   GET http://localhost:8003/api/v1/payroll/{employeeId}/paystub/{period}
   - Detailed pay stub for a specific period
   - Required: employeeId and period (both path parameters)

3. **Get Salary History:**
   GET http://localhost:8003/api/v1/payroll/{employeeId}/salary-history
   - Complete salary change history
   - Required: employeeId (path parameter)

4. **Calculate Bonus:**
   GET http://localhost:8003/api/v1/payroll/{employeeId}/calculate-bonus
   - Calculate bonus based on performance
   - Required: employeeId (path), performanceScore (query)

**Example commands:**
curl -X GET "http://localhost:8003/api/v1/payroll?employeeId=emp-001"
curl -X GET "http://localhost:8003/api/v1/payroll/emp-001/paystub/2024-01"
curl -X GET "http://localhost:8003/api/v1/payroll/emp-001/salary-history"
curl -X GET "http://localhost:8003/api/v1/payroll/emp-001/calculate-bonus?performanceScore=85"

**Service Owner:** payroll-team@company.com
```

### Scenario 4: Cross-Service Query

**Query:** "I need to get all information about an employee including their department and payroll"

**Expected Response:**
```
To get complete employee information, you'll need to use multiple services:

**Step 1: Get Employee Details**
GET http://localhost:8001/api/v1/employees/{id}
- Returns: Basic employee info including department reference

**Step 2: Get Department Information**
GET http://localhost:8002/api/v1/departments/{id}
- Use the department ID from Step 1
- Returns: Department details, manager, budget, location

**Step 3: Get Payroll Information**
GET http://localhost:8003/api/v1/payroll?employeeId={id}
- Returns: Current payroll with salary, bonus, deductions

**Complete Workflow Example:**
# Get employee
curl -X GET "http://localhost:8001/api/v1/employees/emp-001"
# Response includes: "department": "dept-001"

# Get department details
curl -X GET "http://localhost:8002/api/v1/departments/dept-001"

# Get payroll
curl -X GET "http://localhost:8003/api/v1/payroll?employeeId=emp-001"

**Service Contacts:**
- Employee Service: employee-team@company.com
- Department Service: department-team@company.com
- Payroll Service: payroll-team@company.com
```

### Scenario 5: Specific Feature Query

**Query:** "Can I filter employees by department?"

**Expected Response:**
```
Yes! The Employee Service supports department filtering:

**Endpoint:**
GET http://localhost:8001/api/v1/employees
- Optional parameter: department (query) - Filter by department name

**Example:**
curl -X GET "http://localhost:8001/api/v1/employees?department=Engineering"

This will return all employees in the Engineering department.

**Alternative Approach:**
You can also use the Department Service to get employee IDs by department:
GET http://localhost:8002/api/v1/departments/{id}/employees

**Example:**
curl -X GET "http://localhost:8002/api/v1/departments/dept-001/employees"

This returns an array of employee IDs that you can then use with the Employee Service.

**Service Owners:**
- Employee Service: employee-team@company.com
- Department Service: department-team@company.com
```

## Advanced Queries to Test

### Complex Business Logic

**Query:** "How would I implement a salary increase workflow?"

**Query:** "What's the best way to get a department's total payroll cost?"

**Query:** "How can I find all employees with salaries above a certain amount?"

### Service Discovery

**Query:** "List all available endpoints across all services"

**Query:** "Which services are available for HR operations?"

**Query:** "What APIs would I use to onboard a new employee?"

## Testing the Actual Microservices

If you want to run and test the actual microservices:

### 1. Start Each Service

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

### 2. Test Endpoints Directly

```bash
# Employee Service Tests
curl http://localhost:8001/api/v1/employees
curl http://localhost:8001/api/v1/employees/emp-001
curl http://localhost:8001/api/v1/employees/emp-001/contact

# Department Service Tests
curl http://localhost:8002/api/v1/departments
curl http://localhost:8002/api/v1/departments/dept-001
curl http://localhost:8002/api/v1/departments/dept-001/stats
curl http://localhost:8002/api/v1/departments/dept-001/employees

# Payroll Service Tests
curl "http://localhost:8003/api/v1/payroll?employeeId=emp-001"
curl http://localhost:8003/api/v1/payroll/emp-001/paystub/2024-01
curl http://localhost:8003/api/v1/payroll/emp-001/salary-history
curl "http://localhost:8003/api/v1/payroll/emp-001/calculate-bonus?performanceScore=85"
```

## Expected Bot Capabilities

The agent should be able to:

✅ **Identify the right service** for any query
✅ **Provide exact endpoints** with HTTP methods
✅ **List all parameters** (required and optional)
✅ **Show response formats**
✅ **Generate curl examples**
✅ **Provide service owner contacts**
✅ **Handle cross-service workflows**
✅ **Understand natural language variations**
✅ **Suggest alternative approaches**
✅ **Explain relationships between services**

## Troubleshooting

### Agent Returns Generic Responses
- Check that swagger.json files are present and valid
- Verify the paths in `LoadSwaggerDocs()` are correct
- Ensure ANTHROPIC_API_KEY is set correctly

### Services Won't Start
- Check port availability (8001, 8002, 8003)
- Verify Go dependencies are installed
- Check for syntax errors in main.go files

### API Key Issues
```bash
# Check if set
echo $ANTHROPIC_API_KEY

# Set temporarily
export ANTHROPIC_API_KEY="your-key"

# Set permanently (add to ~/.bashrc or ~/.zshrc)
echo 'export ANTHROPIC_API_KEY="your-key"' >> ~/.bashrc
```

## Performance Expectations

- **First Query**: ~2-3 seconds (includes KB loading)
- **Subsequent Queries**: ~1-2 seconds
- **Knowledge Base Loading**: <1 second for 3 services

## Success Criteria

The POC is successful if:

1. ✅ Agent loads all 3 Swagger documents
2. ✅ Agent responds to natural language queries
3. ✅ Responses include correct service and endpoints
4. ✅ Responses include example curl commands
5. ✅ Responses include service ownership info
6. ✅ Agent handles cross-service scenarios
7. ✅ Agent provides actionable, accurate information

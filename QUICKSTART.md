# 🚀 Quick Start Guide

Get the API Discovery Bot running in **under 5 minutes**!

## Prerequisites

- Go 1.21 or higher
- Anthropic API Key ([Get one here](https://console.anthropic.com/))

## Setup (3 steps)

### 1. Set your API key

```bash
export ANTHROPIC_API_KEY="your-anthropic-api-key-here"
```

### 2. Navigate to the agent directory

```bash
cd agent
```

### 3. Install dependencies and run

```bash
go mod download
go run main.go
```

**OR** use the quick start script from the root directory:

```bash
./start.sh
```

## First Queries

Try these example queries:

```
Where can I get employee info?
How do I get department statistics?
Which service handles salary history?
Show me APIs for calculating bonuses
```

## Demo Mode (No Interaction Required)

To see the bot in action without typing:

```bash
cd agent
go run demo.go
```

This will run 4 predefined queries automatically.

## What's Included

✅ **3 Microservices** with complete Swagger documentation:
- Employee Service (employee info, contact details)
- Department Service (org structure, statistics)
- Payroll Service (salary, paystubs, bonuses)

✅ **AI-Powered Agent** that:
- Reads all Swagger docs
- Answers natural language queries
- Provides exact API endpoints
- Includes curl examples
- Shows service ownership

## Architecture

```
User Query → Agent → Claude API → Response
                ↓
        (reads swagger.json)
                ↓
    [Employee, Department, Payroll APIs]
```

## Example Interaction

```
You: Where can I get employee info?

🤖 Assistant: You can retrieve employee information from the Employee Service:

**Primary Endpoint:**
GET http://localhost:8001/api/v1/employees/{id}
- Get detailed information about a specific employee
- Required parameter: id (path) - Employee ID

**Example:**
curl -X GET "http://localhost:8001/api/v1/employees/emp-001"

**Service Owner:** employee-team@company.com
```

## Need Help?

- Read the full **README.md** for complete documentation
- Check **TESTING.md** for detailed examples and troubleshooting
- View **STRUCTURE.md** to understand the codebase

## Next Steps

1. ✅ Run the demo to see it work
2. ✅ Try your own queries
3. ✅ Add your own microservices
4. ✅ Customize the agent's behavior
5. ✅ Build a web UI (future enhancement)

## Troubleshooting

**"ANTHROPIC_API_KEY not set"**
```bash
export ANTHROPIC_API_KEY="your-key-here"
```

**"Go not found"**
- Install Go from https://golang.org/dl/

**Agent gives generic responses**
- Ensure swagger.json files exist in microservices folders
- Check file paths in agent/main.go

---

**Ready to go?** Just run: `./start.sh`

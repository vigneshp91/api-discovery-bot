package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"
)

type SwaggerDoc struct {
	Swagger     string                 `json:"swagger"`
	Info        SwaggerInfo            `json:"info"`
	Host        string                 `json:"host"`
	BasePath    string                 `json:"basePath"`
	Paths       map[string]interface{} `json:"paths"`
	Definitions map[string]interface{} `json:"definitions"`
}

type SwaggerInfo struct {
	Title       string         `json:"title"`
	Description string         `json:"description"`
	Contact     SwaggerContact `json:"contact"`
	Version     string         `json:"version"`
}

type SwaggerContact struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type APIKnowledgeBase struct {
	Services []ServiceInfo
}

type ServiceInfo struct {
	Name        string
	Description string
	BaseURL     string
	Contact     string
	SwaggerDoc  SwaggerDoc
}

// LoadSwaggerDocs loads all swagger documents from microservices
func LoadSwaggerDocs() (*APIKnowledgeBase, error) {
	kb := &APIKnowledgeBase{}

	services := []struct {
		name string
		path string
	}{
		{"Employee Service", "../microservices/employee-service/swagger.json"},
		{"Department Service", "../microservices/department-service/swagger.json"},
		{"Payroll Service", "../microservices/payroll-service/swagger.json"},
	}

	for _, svc := range services {
		data, err := ioutil.ReadFile(svc.path)
		if err != nil {
			return nil, fmt.Errorf("failed to read %s: %v", svc.name, err)
		}

		var swagger SwaggerDoc
		if err := json.Unmarshal(data, &swagger); err != nil {
			return nil, fmt.Errorf("failed to parse %s swagger: %v", svc.name, err)
		}

		kb.Services = append(kb.Services, ServiceInfo{
			Name:        svc.name,
			Description: swagger.Info.Description,
			BaseURL:     fmt.Sprintf("http://%s%s", swagger.Host, swagger.BasePath),
			Contact:     swagger.Info.Contact.Email,
			SwaggerDoc:  swagger,
		})
	}

	return kb, nil
}

// BuildKnowledgeBaseContext creates a formatted context for Claude
func BuildKnowledgeBaseContext(kb *APIKnowledgeBase) string {
	var context strings.Builder

	context.WriteString("API Knowledge Base - Available Microservices:\n\n")

	for _, service := range kb.Services {
		context.WriteString(fmt.Sprintf("=== %s ===\n", service.Name))
		context.WriteString(fmt.Sprintf("Description: %s\n", service.Description))
		context.WriteString(fmt.Sprintf("Base URL: %s\n", service.BaseURL))
		context.WriteString(fmt.Sprintf("Contact: %s\n\n", service.Contact))

		context.WriteString("Available Endpoints:\n")

		// Parse and display endpoints
		for path, pathData := range service.SwaggerDoc.Paths {
			pathMap, ok := pathData.(map[string]interface{})
			if !ok {
				continue
			}

			for method, methodData := range pathMap {
				methodMap, ok := methodData.(map[string]interface{})
				if !ok {
					continue
				}

				summary := methodMap["summary"]
				description := methodMap["description"]
				
				context.WriteString(fmt.Sprintf("\n  %s %s\n", strings.ToUpper(method), path))
				context.WriteString(fmt.Sprintf("  Summary: %s\n", summary))
				context.WriteString(fmt.Sprintf("  Description: %s\n", description))

				// Parameters
				if params, ok := methodMap["parameters"].([]interface{}); ok && len(params) > 0 {
					context.WriteString("  Parameters:\n")
					for _, param := range params {
						paramMap := param.(map[string]interface{})
						paramName := paramMap["name"]
						paramIn := paramMap["in"]
						paramDesc := paramMap["description"]
						required := paramMap["required"]
						context.WriteString(fmt.Sprintf("    - %s (%s): %s [required: %v]\n", 
							paramName, paramIn, paramDesc, required))
					}
				}

				// Responses
				if responses, ok := methodMap["responses"].(map[string]interface{}); ok {
					context.WriteString("  Responses:\n")
					for statusCode, respData := range responses {
						respMap := respData.(map[string]interface{})
						respDesc := respMap["description"]
						context.WriteString(fmt.Sprintf("    - %s: %s\n", statusCode, respDesc))
					}
				}
			}
		}
		context.WriteString("\n" + strings.Repeat("-", 80) + "\n\n")
	}

	return context.String()
}

// QueryAgent handles user queries using Claude API
func QueryAgent(kb *APIKnowledgeBase, userQuery string, apiKey string) (string, error) {
	client := anthropic.NewClient(
		anthropic.WithAPIKey(apiKey),
	)

	knowledgeContext := BuildKnowledgeBaseContext(kb)

	systemPrompt := `You are an API Discovery Assistant for a microservices architecture. 
Your role is to help developers find the right APIs for their needs.

You have access to the complete API documentation for all microservices in the organization.
When a developer asks about functionality, you should:

1. Identify which service(s) can fulfill their requirement
2. Provide the exact API endpoint(s) with HTTP method
3. List required and optional parameters
4. Specify the response format
5. Include the service owner contact information
6. Provide a complete example API call with curl

Be specific, accurate, and provide actionable information. Format your responses clearly.

Here is the complete API documentation:

` + knowledgeContext

	message, err := client.Messages.New(context.Background(), anthropic.MessageNewParams{
		Model:     anthropic.F(anthropic.ModelClaude_3_5_Sonnet_20241022),
		MaxTokens: anthropic.Int(2048),
		System: anthropic.F([]anthropic.TextBlockParam{
			anthropic.NewTextBlock(systemPrompt),
		}),
		Messages: anthropic.F([]anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(userQuery)),
		}),
	})

	if err != nil {
		return "", fmt.Errorf("API request failed: %v", err)
	}

	// Extract response text
	var response strings.Builder
	for _, block := range message.Content {
		if block.Type == "text" {
			response.WriteString(block.Text)
		}
	}

	return response.String(), nil
}

// PrettyPrintJSON formats JSON for better readability
func PrettyPrintJSON(data interface{}) string {
	b, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Sprintf("%v", data)
	}
	return string(b)
}

func main() {
	// Get API key from environment
	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey == "" {
		log.Fatal("ANTHROPIC_API_KEY environment variable not set")
	}

	// Load knowledge base
	fmt.Println("Loading API Knowledge Base...")
	kb, err := LoadSwaggerDocs()
	if err != nil {
		log.Fatalf("Failed to load swagger docs: %v", err)
	}

	fmt.Printf("Successfully loaded %d microservices\n\n", len(kb.Services))

	// Interactive loop
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("=== API Discovery Chat Bot ===")
	fmt.Println("Ask me anything about our APIs!")
	fmt.Println("Examples:")
	fmt.Println("  - Where can I get employee info?")
	fmt.Println("  - How do I get department statistics?")
	fmt.Println("  - Show me APIs for payroll information")
	fmt.Println("  - Which service handles salary history?")
	fmt.Println("\nType 'exit' to quit\n")

	for {
		fmt.Print("You: ")
		query, _ := reader.ReadString('\n')
		query = strings.TrimSpace(query)

		if query == "exit" || query == "quit" {
			fmt.Println("Goodbye!")
			break
		}

		if query == "" {
			continue
		}

		fmt.Print("\n🤖 Assistant: ")
		response, err := QueryAgent(kb, query, apiKey)
		if err != nil {
			fmt.Printf("Error: %v\n\n", err)
			continue
		}

		fmt.Printf("%s\n\n", response)
	}
}

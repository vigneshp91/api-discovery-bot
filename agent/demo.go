package main

import (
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

func BuildKnowledgeBaseContext(kb *APIKnowledgeBase) string {
	var context strings.Builder

	context.WriteString("API Knowledge Base - Available Microservices:\n\n")

	for _, service := range kb.Services {
		context.WriteString(fmt.Sprintf("=== %s ===\n", service.Name))
		context.WriteString(fmt.Sprintf("Description: %s\n", service.Description))
		context.WriteString(fmt.Sprintf("Base URL: %s\n", service.BaseURL))
		context.WriteString(fmt.Sprintf("Contact: %s\n\n", service.Contact))

		context.WriteString("Available Endpoints:\n")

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

	var response strings.Builder
	for _, block := range message.Content {
		if block.Type == "text" {
			response.WriteString(block.Text)
		}
	}

	return response.String(), nil
}

func main() {
	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey == "" {
		log.Fatal("ANTHROPIC_API_KEY environment variable not set")
	}

	fmt.Println("=== API Discovery Bot - Demo Mode ===\n")
	fmt.Println("Loading API Knowledge Base...")
	
	kb, err := LoadSwaggerDocs()
	if err != nil {
		log.Fatalf("Failed to load swagger docs: %v", err)
	}

	fmt.Printf("✅ Successfully loaded %d microservices\n\n", len(kb.Services))

	// Demo queries
	demoQueries := []string{
		"Where can I get employee info?",
		"How do I get department statistics?",
		"Which service handles salary history?",
		"Show me all APIs for calculating bonuses",
	}

	for i, query := range demoQueries {
		fmt.Printf("📝 Query %d: %s\n", i+1, query)
		fmt.Println(strings.Repeat("=", 80))
		
		response, err := QueryAgent(kb, query, apiKey)
		if err != nil {
			fmt.Printf("❌ Error: %v\n\n", err)
			continue
		}

		fmt.Printf("\n🤖 Response:\n%s\n\n", response)
		fmt.Println(strings.Repeat("-", 80))
		fmt.Println()
	}

	fmt.Println("✅ Demo completed!")
	fmt.Println("\nTo run the interactive version, use: go run main.go")
}

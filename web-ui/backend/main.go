package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
	"github.com/gorilla/mux"
	"github.com/rs/cors"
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

type ChatRequest struct {
	Message string `json:"message"`
}

type ChatResponse struct {
	Response  string    `json:"response"`
	Timestamp time.Time `json:"timestamp"`
	Error     string    `json:"error,omitempty"`
}

type HealthResponse struct {
	Status   string   `json:"status"`
	Services int      `json:"services"`
	Loaded   []string `json:"loaded"`
}

var knowledgeBase *APIKnowledgeBase
var client anthropic.Client

// LoadSwaggerDocs loads all swagger documents from microservices
func LoadSwaggerDocs() (*APIKnowledgeBase, error) {
	kb := &APIKnowledgeBase{}

	services := []struct {
		name string
		path string
	}{
		{"Employee Service", "../../microservices/employee-service/swagger.json"},
		{"Department Service", "../../microservices/department-service/swagger.json"},
		{"Payroll Service", "../../microservices/payroll-service/swagger.json"},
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

// QueryAgent handles user queries using Claude API
func QueryAgent(kb *APIKnowledgeBase, userQuery string) (string, error) {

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

Be specific, accurate, and provide actionable information. Format your responses clearly with proper markdown formatting for better readability in the web UI.

Here is the complete API documentation:

` + knowledgeContext

	message, err := client.Messages.New(context.Background(), anthropic.MessageNewParams{
		MaxTokens: 2048,
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(userQuery)),
		},
		System: []anthropic.TextBlockParam{
			{Text: systemPrompt},
		},
		Model: anthropic.ModelClaudeSonnet4_5_20250929,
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

// ChatHandler handles chat messages from the frontend
func ChatHandler(w http.ResponseWriter, r *http.Request) {
	var req ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Message == "" {
		respondWithError(w, http.StatusBadRequest, "Message cannot be empty")
		return
	}

	log.Printf("Received query: %s", req.Message)

	response, err := QueryAgent(knowledgeBase, req.Message)
	if err != nil {
		log.Printf("Error querying agent: %v", err)
		respondWithError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to process query: %v", err))
		return
	}

	chatResp := ChatResponse{
		Response:  response,
		Timestamp: time.Now(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(chatResp)
}

// HealthHandler returns the health status of the API
func HealthHandler(w http.ResponseWriter, r *http.Request) {
	serviceNames := make([]string, len(knowledgeBase.Services))
	for i, svc := range knowledgeBase.Services {
		serviceNames[i] = svc.Name
	}

	health := HealthResponse{
		Status:   "healthy",
		Services: len(knowledgeBase.Services),
		Loaded:   serviceNames,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(health)
}

// ServicesHandler returns the list of available services
func ServicesHandler(w http.ResponseWriter, r *http.Request) {
	services := make([]map[string]string, len(knowledgeBase.Services))
	for i, svc := range knowledgeBase.Services {
		services[i] = map[string]string{
			"name":        svc.Name,
			"description": svc.Description,
			"baseUrl":     svc.BaseURL,
			"contact":     svc.Contact,
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(services)
}

func respondWithError(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(ChatResponse{
		Error:     message,
		Timestamp: time.Now(),
	})
}

func main() {
	// Get API key from environment
	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey == "" {
		log.Fatal("ANTHROPIC_API_KEY environment variable not set")
	}

	// Initialize Anthropic client
	client = anthropic.NewClient(
		option.WithAPIKey(apiKey), // defaults to os.LookupEnv("ANTHROPIC_API_KEY")
	)

	// Load knowledge base
	log.Println("Loading API Knowledge Base...")
	var err error
	knowledgeBase, err = LoadSwaggerDocs()
	if err != nil {
		log.Fatalf("Failed to load swagger docs: %v", err)
	}
	log.Printf("Successfully loaded %d microservices\n", len(knowledgeBase.Services))

	// Setup router
	r := mux.NewRouter()

	// API routes
	api := r.PathPrefix("/api").Subrouter()
	api.HandleFunc("/chat", ChatHandler).Methods("POST")
	api.HandleFunc("/health", HealthHandler).Methods("GET")
	api.HandleFunc("/services", ServicesHandler).Methods("GET")

	// Setup CORS
	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000", "http://localhost:5173"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	})

	handler := c.Handler(r)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("🚀 API Discovery Backend running on http://localhost:%s\n", port)
	log.Printf("📚 Loaded services: %v\n", func() []string {
		names := make([]string, len(knowledgeBase.Services))
		for i, s := range knowledgeBase.Services {
			names[i] = s.Name
		}
		return names
	}())
	log.Println("Ready to accept chat requests!")

	if err := http.ListenAndServe(":"+port, handler); err != nil {
		log.Fatal(err)
	}
}

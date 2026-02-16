package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger"
)

// @title Employee Service API
// @version 1.0
// @description API for managing employee information
// @termsOfService http://swagger.io/terms/

// @contact.name Employee Service Team
// @contact.email employee-team@company.com

// @host localhost:8001
// @BasePath /api/v1

type Employee struct {
	ID         string `json:"id" example:"emp-001"`
	FirstName  string `json:"first_name" example:"John"`
	LastName   string `json:"last_name" example:"Doe"`
	Email      string `json:"email" example:"john.doe@company.com"`
	Department string `json:"department" example:"Engineering"`
	Position   string `json:"position" example:"Senior Developer"`
	Salary     int    `json:"salary" example:"85000"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// GetEmployee godoc
// @Summary Get employee by ID
// @Description Retrieve detailed information about a specific employee
// @Tags employees
// @Accept json
// @Produce json
// @Param id path string true "Employee ID"
// @Success 200 {object} Employee
// @Failure 404 {object} ErrorResponse
// @Router /employees/{id} [get]
func GetEmployee(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	employeeID := vars["id"]

	// Mock data
	employee := Employee{
		ID:         employeeID,
		FirstName:  "John",
		LastName:   "Doe",
		Email:      "john.doe@company.com",
		Department: "Engineering",
		Position:   "Senior Developer",
		Salary:     85000,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(employee)
}

// ListEmployees godoc
// @Summary List all employees
// @Description Get a list of all employees with optional filtering
// @Tags employees
// @Accept json
// @Produce json
// @Param department query string false "Filter by department"
// @Success 200 {array} Employee
// @Router /employees [get]
func ListEmployees(w http.ResponseWriter, r *http.Request) {
	employees := []Employee{
		{ID: "emp-001", FirstName: "John", LastName: "Doe", Email: "john.doe@company.com", Department: "Engineering", Position: "Senior Developer", Salary: 85000},
		{ID: "emp-002", FirstName: "Jane", LastName: "Smith", Email: "jane.smith@company.com", Department: "Marketing", Position: "Marketing Manager", Salary: 75000},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(employees)
}

// CreateEmployee godoc
// @Summary Create a new employee
// @Description Add a new employee to the system
// @Tags employees
// @Accept json
// @Produce json
// @Param employee body Employee true "Employee information"
// @Success 201 {object} Employee
// @Failure 400 {object} ErrorResponse
// @Router /employees [post]
func CreateEmployee(w http.ResponseWriter, r *http.Request) {
	var employee Employee
	json.NewDecoder(r.Body).Decode(&employee)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(employee)
}

// GetEmployeeContact godoc
// @Summary Get employee contact information
// @Description Retrieve only contact details of an employee
// @Tags employees
// @Accept json
// @Produce json
// @Param id path string true "Employee ID"
// @Success 200 {object} map[string]string
// @Failure 404 {object} ErrorResponse
// @Router /employees/{id}/contact [get]
func GetEmployeeContact(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	employeeID := vars["id"]

	contact := map[string]string{
		"id":    employeeID,
		"email": "john.doe@company.com",
		"phone": "+1-555-0123",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(contact)
}

func main() {
	r := mux.NewRouter()

	// API routes
	api := r.PathPrefix("/api/v1").Subrouter()
	api.HandleFunc("/employees", ListEmployees).Methods("GET")
	api.HandleFunc("/employees", CreateEmployee).Methods("POST")
	api.HandleFunc("/employees/{id}", GetEmployee).Methods("GET")
	api.HandleFunc("/employees/{id}/contact", GetEmployeeContact).Methods("GET")

	// Swagger UI
	r.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

	log.Println("Employee Service running on :8001")
	log.Fatal(http.ListenAndServe(":8001", r))
}

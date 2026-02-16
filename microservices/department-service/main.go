package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger"
)

// @title Department Service API
// @version 1.0
// @description API for managing department information and organizational structure
// @termsOfService http://swagger.io/terms/

// @contact.name Department Service Team
// @contact.email department-team@company.com

// @host localhost:8002
// @BasePath /api/v1

type Department struct {
	ID          string `json:"id" example:"dept-001"`
	Name        string `json:"name" example:"Engineering"`
	Description string `json:"description" example:"Software development and infrastructure"`
	Manager     string `json:"manager" example:"emp-005"`
	Budget      int    `json:"budget" example:"2000000"`
	Location    string `json:"location" example:"San Francisco"`
}

type DepartmentStats struct {
	DepartmentID   string `json:"department_id"`
	EmployeeCount  int    `json:"employee_count"`
	AverageSalary  int    `json:"average_salary"`
	OpenPositions  int    `json:"open_positions"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// GetDepartment godoc
// @Summary Get department by ID
// @Description Retrieve detailed information about a specific department
// @Tags departments
// @Accept json
// @Produce json
// @Param id path string true "Department ID"
// @Success 200 {object} Department
// @Failure 404 {object} ErrorResponse
// @Router /departments/{id} [get]
func GetDepartment(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	deptID := vars["id"]

	department := Department{
		ID:          deptID,
		Name:        "Engineering",
		Description: "Software development and infrastructure",
		Manager:     "emp-005",
		Budget:      2000000,
		Location:    "San Francisco",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(department)
}

// ListDepartments godoc
// @Summary List all departments
// @Description Get a list of all departments in the organization
// @Tags departments
// @Accept json
// @Produce json
// @Success 200 {array} Department
// @Router /departments [get]
func ListDepartments(w http.ResponseWriter, r *http.Request) {
	departments := []Department{
		{ID: "dept-001", Name: "Engineering", Description: "Software development", Manager: "emp-005", Budget: 2000000, Location: "San Francisco"},
		{ID: "dept-002", Name: "Marketing", Description: "Brand and marketing", Manager: "emp-010", Budget: 500000, Location: "New York"},
		{ID: "dept-003", Name: "HR", Description: "Human resources", Manager: "emp-015", Budget: 300000, Location: "Chicago"},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(departments)
}

// GetDepartmentStats godoc
// @Summary Get department statistics
// @Description Retrieve statistics and metrics for a department
// @Tags departments
// @Accept json
// @Produce json
// @Param id path string true "Department ID"
// @Success 200 {object} DepartmentStats
// @Failure 404 {object} ErrorResponse
// @Router /departments/{id}/stats [get]
func GetDepartmentStats(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	deptID := vars["id"]

	stats := DepartmentStats{
		DepartmentID:   deptID,
		EmployeeCount:  45,
		AverageSalary:  78000,
		OpenPositions:  5,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

// GetDepartmentEmployees godoc
// @Summary Get employees in a department
// @Description List all employees belonging to a specific department
// @Tags departments
// @Accept json
// @Produce json
// @Param id path string true "Department ID"
// @Success 200 {array} string
// @Failure 404 {object} ErrorResponse
// @Router /departments/{id}/employees [get]
func GetDepartmentEmployees(w http.ResponseWriter, r *http.Request) {
	employeeIDs := []string{"emp-001", "emp-002", "emp-003"}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(employeeIDs)
}

func main() {
	r := mux.NewRouter()

	// API routes
	api := r.PathPrefix("/api/v1").Subrouter()
	api.HandleFunc("/departments", ListDepartments).Methods("GET")
	api.HandleFunc("/departments/{id}", GetDepartment).Methods("GET")
	api.HandleFunc("/departments/{id}/stats", GetDepartmentStats).Methods("GET")
	api.HandleFunc("/departments/{id}/employees", GetDepartmentEmployees).Methods("GET")

	// Swagger UI
	r.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

	log.Println("Department Service running on :8002")
	log.Fatal(http.ListenAndServe(":8002", r))
}

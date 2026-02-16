package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger"
)

// @title Payroll Service API
// @version 1.0
// @description API for managing payroll, salary, and compensation information
// @termsOfService http://swagger.io/terms/

// @contact.name Payroll Service Team
// @contact.email payroll-team@company.com

// @host localhost:8003
// @BasePath /api/v1

type Payroll struct {
	ID           string  `json:"id" example:"pay-001"`
	EmployeeID   string  `json:"employee_id" example:"emp-001"`
	BaseSalary   int     `json:"base_salary" example:"85000"`
	Bonus        int     `json:"bonus" example:"10000"`
	Deductions   int     `json:"deductions" example:"15000"`
	NetPay       int     `json:"net_pay" example:"80000"`
	PayPeriod    string  `json:"pay_period" example:"2024-01"`
}

type PayStub struct {
	EmployeeID    string `json:"employee_id"`
	PayPeriod     string `json:"pay_period"`
	GrossPay      int    `json:"gross_pay"`
	TaxDeductions int    `json:"tax_deductions"`
	NetPay        int    `json:"net_pay"`
	PaymentDate   string `json:"payment_date"`
}

type SalaryHistory struct {
	EmployeeID     string `json:"employee_id"`
	EffectiveDate  string `json:"effective_date"`
	PreviousSalary int    `json:"previous_salary"`
	NewSalary      int    `json:"new_salary"`
	Reason         string `json:"reason"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// GetPayroll godoc
// @Summary Get payroll information
// @Description Retrieve payroll details for a specific employee
// @Tags payroll
// @Accept json
// @Produce json
// @Param employeeId query string true "Employee ID"
// @Param period query string false "Pay period (YYYY-MM)"
// @Success 200 {object} Payroll
// @Failure 404 {object} ErrorResponse
// @Router /payroll [get]
func GetPayroll(w http.ResponseWriter, r *http.Request) {
	employeeID := r.URL.Query().Get("employeeId")

	payroll := Payroll{
		ID:         "pay-001",
		EmployeeID: employeeID,
		BaseSalary: 85000,
		Bonus:      10000,
		Deductions: 15000,
		NetPay:     80000,
		PayPeriod:  "2024-01",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(payroll)
}

// GetPayStub godoc
// @Summary Get pay stub
// @Description Retrieve detailed pay stub for an employee's pay period
// @Tags payroll
// @Accept json
// @Produce json
// @Param employeeId path string true "Employee ID"
// @Param period path string true "Pay period (YYYY-MM)"
// @Success 200 {object} PayStub
// @Failure 404 {object} ErrorResponse
// @Router /payroll/{employeeId}/paystub/{period} [get]
func GetPayStub(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	employeeID := vars["employeeId"]
	period := vars["period"]

	payStub := PayStub{
		EmployeeID:    employeeID,
		PayPeriod:     period,
		GrossPay:      95000,
		TaxDeductions: 15000,
		NetPay:        80000,
		PaymentDate:   "2024-01-31",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(payStub)
}

// GetSalaryHistory godoc
// @Summary Get salary history
// @Description Retrieve the complete salary history for an employee
// @Tags payroll
// @Accept json
// @Produce json
// @Param employeeId path string true "Employee ID"
// @Success 200 {array} SalaryHistory
// @Failure 404 {object} ErrorResponse
// @Router /payroll/{employeeId}/salary-history [get]
func GetSalaryHistory(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	employeeID := vars["employeeId"]

	history := []SalaryHistory{
		{EmployeeID: employeeID, EffectiveDate: "2023-01-01", PreviousSalary: 75000, NewSalary: 80000, Reason: "Annual raise"},
		{EmployeeID: employeeID, EffectiveDate: "2024-01-01", PreviousSalary: 80000, NewSalary: 85000, Reason: "Promotion"},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(history)
}

// CalculateBonus godoc
// @Summary Calculate bonus
// @Description Calculate bonus amount for an employee based on performance
// @Tags payroll
// @Accept json
// @Produce json
// @Param employeeId path string true "Employee ID"
// @Param performanceScore query number true "Performance score (0-100)"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} ErrorResponse
// @Router /payroll/{employeeId}/calculate-bonus [get]
func CalculateBonus(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	employeeID := vars["employeeId"]

	result := map[string]interface{}{
		"employee_id":       employeeID,
		"base_salary":       85000,
		"performance_score": 85,
		"bonus_amount":      12750,
		"bonus_percentage":  15,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func main() {
	r := mux.NewRouter()

	// API routes
	api := r.PathPrefix("/api/v1").Subrouter()
	api.HandleFunc("/payroll", GetPayroll).Methods("GET")
	api.HandleFunc("/payroll/{employeeId}/paystub/{period}", GetPayStub).Methods("GET")
	api.HandleFunc("/payroll/{employeeId}/salary-history", GetSalaryHistory).Methods("GET")
	api.HandleFunc("/payroll/{employeeId}/calculate-bonus", CalculateBonus).Methods("GET")

	// Swagger UI
	r.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

	log.Println("Payroll Service running on :8003")
	log.Fatal(http.ListenAndServe(":8003", r))
}

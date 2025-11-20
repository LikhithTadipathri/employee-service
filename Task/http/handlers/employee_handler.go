package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"employee-service/errors"
	"employee-service/http/response"
	"employee-service/models/employee"
	employeeService "employee-service/services/employee"

	"github.com/go-chi/chi/v5"
)

// EmployeeHandler handles HTTP requests for employees
type EmployeeHandler struct {
	service *employeeService.Service
}

// NewEmployeeHandler creates a new employee handler
func NewEmployeeHandler(service *employeeService.Service) *EmployeeHandler {
	return &EmployeeHandler{service: service}
}

// CreateEmployee handles POST /employees
func (h *EmployeeHandler) CreateEmployee(w http.ResponseWriter, r *http.Request) {
	var req employee.CreateEmployeeRequest

	// Decode request body
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Create employee
	emp, err := h.service.CreateEmployee(&req)
	if err != nil {
		// Check if it's a validation error
		if validationErr, ok := err.(*errors.ValidationError); ok {
			response.ErrorWithFields(w, http.StatusBadRequest, "Validation failed", validationErr.Fields)
			return
		}

		// Check if it's a duplicate email error
		errStr := err.Error()
		if strings.Contains(errStr, "duplicate") || strings.Contains(errStr, "unique constraint") {
			response.Error(w, http.StatusConflict, "Email address already exists")
			return
		}

		errors.LogError("Failed to create employee", err)
		response.Error(w, http.StatusInternalServerError, "Failed to create employee")
		return
	}

	response.Success(w, http.StatusCreated, emp, "Employee created successfully")
}

// GetEmployee handles GET /employees/{id}
func (h *EmployeeHandler) GetEmployee(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)

	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid employee ID")
		return
	}

	emp, err := h.service.GetEmployee(id)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			response.Error(w, appErr.Code, appErr.Message)
			return
		}

		errors.LogError("Failed to fetch employee", err)
		response.Error(w, http.StatusInternalServerError, "Failed to fetch employee")
		return
	}

	response.Success(w, http.StatusOK, emp, "Employee retrieved successfully")
}

// ListEmployees handles GET /employees
func (h *EmployeeHandler) ListEmployees(w http.ResponseWriter, r *http.Request) {
	// Get query parameters
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	limit := 10
	offset := 0

	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			limit = l
		}
	}

	if offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil {
			offset = o
		}
	}

	employees, total, err := h.service.ListEmployees(limit, offset)
	if err != nil {
		errors.LogError("Failed to list employees", err)
		response.Error(w, http.StatusInternalServerError, "Failed to fetch employees")
		return
	}

	// Prepare response with pagination info
	data := map[string]interface{}{
		"employees": employees,
		"pagination": map[string]interface{}{
			"limit":  limit,
			"offset": offset,
			"total":  total,
		},
	}

	response.Success(w, http.StatusOK, data, "Employees retrieved successfully")
}

// UpdateEmployee handles PUT /employees/{id}
func (h *EmployeeHandler) UpdateEmployee(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)

	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid employee ID")
		return
	}

	var req employee.UpdateEmployeeRequest

	// Decode request body
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Update employee
	emp, err := h.service.UpdateEmployee(id, &req)
	if err != nil {
		// Check if it's a validation error
		if validationErr, ok := err.(*errors.ValidationError); ok {
			response.ErrorWithFields(w, http.StatusBadRequest, "Validation failed", validationErr.Fields)
			return
		}

		// Check if it's an app error
		if appErr, ok := err.(*errors.AppError); ok {
			response.Error(w, appErr.Code, appErr.Message)
			return
		}

		errors.LogError("Failed to update employee", err)
		response.Error(w, http.StatusInternalServerError, "Failed to update employee")
		return
	}

	response.Success(w, http.StatusOK, emp, "Employee updated successfully")
}

// DeleteEmployee handles DELETE /employees/{id}
func (h *EmployeeHandler) DeleteEmployee(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)

	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid employee ID")
		return
	}

	// Delete employee
	err = h.service.DeleteEmployee(id)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			response.Error(w, appErr.Code, appErr.Message)
			return
		}

		errors.LogError("Failed to delete employee", err)
		response.Error(w, http.StatusInternalServerError, "Failed to delete employee")
		return
	}

	response.SuccessNoData(w, http.StatusOK, "Employee deleted successfully")
}

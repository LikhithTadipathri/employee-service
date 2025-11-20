package employee

import (
	"time"

	"employee-service/errors"
	"employee-service/models/employee"
	"employee-service/repositories/postgres"
)

// Service handles business logic for employees
type Service struct {
	repo *postgres.EmployeeRepository
}

// NewService creates a new employee service
func NewService(repo *postgres.EmployeeRepository) *Service {
	return &Service{repo: repo}
}

// CreateEmployee creates a new employee after validation
func (s *Service) CreateEmployee(req *employee.CreateEmployeeRequest) (*employee.Employee, error) {
	// Validate request
	if err := req.Validate(); err != nil {
		return nil, err
	}

	emp := &employee.Employee{
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Email:     req.Email,
		Phone:     req.Phone,
		Position:  req.Position,
		Salary:    req.Salary,
		Hired:     time.Now(),
	}

	return s.repo.CreateEmployee(emp)
}

// GetEmployee retrieves an employee by ID
func (s *Service) GetEmployee(id int) (*employee.Employee, error) {
	if id <= 0 {
		return nil, errors.BadRequestError("Invalid employee ID")
	}

	return s.repo.GetEmployeeByID(id)
}

// ListEmployees retrieves all employees with pagination
func (s *Service) ListEmployees(limit, offset int) ([]*employee.Employee, int, error) {
	// Validate pagination parameters
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}

	employees, err := s.repo.GetAllEmployees(limit, offset)
	if err != nil {
		return nil, 0, err
	}

	total, err := s.repo.GetEmployeeCount()
	if err != nil {
		return nil, 0, err
	}

	return employees, total, nil
}

// UpdateEmployee updates an employee record
func (s *Service) UpdateEmployee(id int, req *employee.UpdateEmployeeRequest) (*employee.Employee, error) {
	if id <= 0 {
		return nil, errors.BadRequestError("Invalid employee ID")
	}

	// Validate update request
	if err := req.Validate(); err != nil {
		return nil, err
	}

	return s.repo.UpdateEmployee(id, req)
}

// DeleteEmployee deletes an employee record
func (s *Service) DeleteEmployee(id int) error {
	if id <= 0 {
		return errors.BadRequestError("Invalid employee ID")
	}

	return s.repo.DeleteEmployee(id)
}

package employee

import (
	"time"

	customErr "employee-service/errors"
)

// Employee represents an employee record
type Employee struct {
	ID        int       `json:"id"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Position  string    `json:"position"`
	Salary    float64   `json:"salary"`
	Hired     time.Time `json:"hired_date"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CreateEmployeeRequest represents the request for creating an employee
type CreateEmployeeRequest struct {
	FirstName string  `json:"first_name"`
	LastName  string  `json:"last_name"`
	Email     string  `json:"email"`
	Phone     string  `json:"phone"`
	Position  string  `json:"position"`
	Salary    float64 `json:"salary"`
}

// UpdateEmployeeRequest represents the request for updating an employee
type UpdateEmployeeRequest struct {
	FirstName *string  `json:"first_name,omitempty"`
	LastName  *string  `json:"last_name,omitempty"`
	Email     *string  `json:"email,omitempty"`
	Phone     *string  `json:"phone,omitempty"`
	Position  *string  `json:"position,omitempty"`
	Salary    *float64 `json:"salary,omitempty"`
}

// Validate validates the create employee request
func (c *CreateEmployeeRequest) Validate() error {
	validationErr := customErr.NewValidationError()

	if c.FirstName == "" {
		validationErr.AddFieldError("first_name", "First name is required")
	}

	if c.LastName == "" {
		validationErr.AddFieldError("last_name", "Last name is required")
	}

	if c.Email == "" {
		validationErr.AddFieldError("email", "Email is required")
	}

	if c.Phone == "" {
		validationErr.AddFieldError("phone", "Phone is required")
	}

	if c.Position == "" {
		validationErr.AddFieldError("position", "Position is required")
	}

	if c.Salary < 0 {
		validationErr.AddFieldError("salary", "Salary cannot be negative")
	}

	return validationErr.Validate()
}

// ValidateUpdate validates the update employee request
func (u *UpdateEmployeeRequest) Validate() error {
	validationErr := customErr.NewValidationError()

	if u.FirstName != nil && *u.FirstName == "" {
		validationErr.AddFieldError("first_name", "First name cannot be empty")
	}

	if u.LastName != nil && *u.LastName == "" {
		validationErr.AddFieldError("last_name", "Last name cannot be empty")
	}

	if u.Email != nil && *u.Email == "" {
		validationErr.AddFieldError("email", "Email cannot be empty")
	}

	if u.Phone != nil && *u.Phone == "" {
		validationErr.AddFieldError("phone", "Phone cannot be empty")
	}

	if u.Position != nil && *u.Position == "" {
		validationErr.AddFieldError("position", "Position cannot be empty")
	}

	if u.Salary != nil && *u.Salary < 0 {
		validationErr.AddFieldError("salary", "Salary cannot be negative")
	}

	return validationErr.Validate()
}

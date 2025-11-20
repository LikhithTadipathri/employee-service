package postgres

import (
	"database/sql"
	"time"

	"employee-service/errors"
	"employee-service/models/employee"
)

// EmployeeRepository handles database operations for employees
type EmployeeRepository struct {
	db *sql.DB
}

// NewEmployeeRepository creates a new employee repository
func NewEmployeeRepository(db *sql.DB) *EmployeeRepository {
	return &EmployeeRepository{db: db}
}

// CreateEmployee creates a new employee in the database
func (r *EmployeeRepository) CreateEmployee(emp *employee.Employee) (*employee.Employee, error) {
	query := `
		INSERT INTO employees (first_name, last_name, email, phone, position, salary, hired_date, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, created_at, updated_at
	`

	now := time.Now()
	err := r.db.QueryRow(
		query,
		emp.FirstName,
		emp.LastName,
		emp.Email,
		emp.Phone,
		emp.Position,
		emp.Salary,
		emp.Hired,
		now,
		now,
	).Scan(&emp.ID, &emp.CreatedAt, &emp.UpdatedAt)

	if err != nil {
		return nil, errors.WrapError("failed to create employee", err)
	}

	return emp, nil
}

// GetEmployeeByID retrieves an employee by ID
func (r *EmployeeRepository) GetEmployeeByID(id int) (*employee.Employee, error) {
	query := `
		SELECT id, first_name, last_name, email, phone, position, salary, hired_date, created_at, updated_at
		FROM employees
		WHERE id = $1
	`

	emp := &employee.Employee{}
	err := r.db.QueryRow(query, id).Scan(
		&emp.ID,
		&emp.FirstName,
		&emp.LastName,
		&emp.Email,
		&emp.Phone,
		&emp.Position,
		&emp.Salary,
		&emp.Hired,
		&emp.CreatedAt,
		&emp.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, errors.NotFoundError("Employee")
	}

	if err != nil {
		return nil, errors.WrapError("failed to fetch employee", err)
	}

	return emp, nil
}

// GetAllEmployees retrieves all employees with pagination
func (r *EmployeeRepository) GetAllEmployees(limit, offset int) ([]*employee.Employee, error) {
	query := `
		SELECT id, first_name, last_name, email, phone, position, salary, hired_date, created_at, updated_at
		FROM employees
		ORDER BY id DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, errors.WrapError("failed to fetch employees", err)
	}
	defer rows.Close()

	var employees []*employee.Employee

	for rows.Next() {
		emp := &employee.Employee{}
		err := rows.Scan(
			&emp.ID,
			&emp.FirstName,
			&emp.LastName,
			&emp.Email,
			&emp.Phone,
			&emp.Position,
			&emp.Salary,
			&emp.Hired,
			&emp.CreatedAt,
			&emp.UpdatedAt,
		)

		if err != nil {
			return nil, errors.WrapError("failed to scan employee", err)
		}

		employees = append(employees, emp)
	}

	if err = rows.Err(); err != nil {
		return nil, errors.WrapError("error iterating employees", err)
	}

	return employees, nil
}

// UpdateEmployee updates an employee record
func (r *EmployeeRepository) UpdateEmployee(id int, updates *employee.UpdateEmployeeRequest) (*employee.Employee, error) {
	// First check if employee exists
	emp, err := r.GetEmployeeByID(id)
	if err != nil {
		return nil, err
	}

	// Apply updates
	if updates.FirstName != nil {
		emp.FirstName = *updates.FirstName
	}
	if updates.LastName != nil {
		emp.LastName = *updates.LastName
	}
	if updates.Email != nil {
		emp.Email = *updates.Email
	}
	if updates.Phone != nil {
		emp.Phone = *updates.Phone
	}
	if updates.Position != nil {
		emp.Position = *updates.Position
	}
	if updates.Salary != nil {
		emp.Salary = *updates.Salary
	}

	emp.UpdatedAt = time.Now()

	query := `
		UPDATE employees
		SET first_name = $1, last_name = $2, email = $3, phone = $4, position = $5, salary = $6, updated_at = $7
		WHERE id = $8
		RETURNING updated_at
	`

	err = r.db.QueryRow(
		query,
		emp.FirstName,
		emp.LastName,
		emp.Email,
		emp.Phone,
		emp.Position,
		emp.Salary,
		emp.UpdatedAt,
		id,
	).Scan(&emp.UpdatedAt)

	if err != nil {
		return nil, errors.WrapError("failed to update employee", err)
	}

	return emp, nil
}

// DeleteEmployee deletes an employee record
func (r *EmployeeRepository) DeleteEmployee(id int) error {
	// Check if employee exists first
	_, err := r.GetEmployeeByID(id)
	if err != nil {
		return err
	}

	query := "DELETE FROM employees WHERE id = $1"

	result, err := r.db.Exec(query, id)
	if err != nil {
		return errors.WrapError("failed to delete employee", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return errors.WrapError("failed to get rows affected", err)
	}

	if rowsAffected == 0 {
		return errors.NotFoundError("Employee")
	}

	return nil
}

// GetEmployeeCount returns the total number of employees
func (r *EmployeeRepository) GetEmployeeCount() (int, error) {
	query := "SELECT COUNT(*) FROM employees"

	var count int
	err := r.db.QueryRow(query).Scan(&count)
	if err != nil {
		return 0, errors.WrapError("failed to count employees", err)
	}

	return count, nil
}

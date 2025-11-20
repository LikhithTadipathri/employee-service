package helpers

import (
	"database/sql"
	"fmt"
	"strings"

	_ "github.com/lib/pq"

	"employee-service/errors"
)

// InitDB initializes a database connection
func InitDB(connectionString string) (*sql.DB, error) {
	db, err := sql.Open("postgres", connectionString)
	if err != nil {
		return nil, errors.WrapError("failed to open database", err)
	}

	// Test the connection
	err = db.Ping()
	if err != nil {
		// If database doesn't exist, try to create it
		if strings.Contains(err.Error(), "database") && strings.Contains(err.Error(), "does not exist") {
			errors.LogInfo("Database does not exist, attempting to create it...")
			db, err = createDatabase(connectionString)
			if err != nil {
				return nil, err
			}
		} else {
			return nil, errors.WrapError("failed to connect to database", err)
		}
	}

	errors.LogInfo("Successfully connected to database")

	return db, nil
}

// createDatabase creates the database if it doesn't exist
func createDatabase(connectionString string) (*sql.DB, error) {
	// Extract database name from connection string
	dbName := extractDBName(connectionString)
	
	// Connect to postgres database to create the target database
	postgresConnStr := strings.ReplaceAll(connectionString, "dbname="+dbName, "dbname=postgres")
	
	db, err := sql.Open("postgres", postgresConnStr)
	if err != nil {
		return nil, errors.WrapError("failed to connect to postgres database", err)
	}
	defer db.Close()

	// Create the database
	query := fmt.Sprintf("CREATE DATABASE %s;", dbName)
	_, err = db.Exec(query)
	if err != nil {
		return nil, errors.WrapError("failed to create database", err)
	}

	errors.LogInfo("Database created successfully")

	// Now connect to the newly created database
	newDB, err := sql.Open("postgres", connectionString)
	if err != nil {
		return nil, errors.WrapError("failed to open database", err)
	}

	err = newDB.Ping()
	if err != nil {
		return nil, errors.WrapError("failed to connect to new database", err)
	}

	return newDB, nil
}

// extractDBName extracts database name from connection string
func extractDBName(connStr string) string {
	parts := strings.Split(connStr, " ")
	for _, part := range parts {
		if strings.HasPrefix(part, "dbname=") {
			return strings.TrimPrefix(part, "dbname=")
		}
	}
	return "employee_db"
}

// CloseDB closes the database connection
func CloseDB(db *sql.DB) error {
	if db != nil {
		return db.Close()
	}
	return nil
}

// Placeholder for backward compatibility
func CloseDatabase(db *sql.DB) error {
	return CloseDB(db)
}

// InitializeSchema initializes the database schema
func InitializeSchema(db *sql.DB) error {
	// Create table
	tableSchema := `
	CREATE TABLE IF NOT EXISTS employees (
		id SERIAL PRIMARY KEY,
		first_name VARCHAR(100) NOT NULL,
		last_name VARCHAR(100) NOT NULL,
		email VARCHAR(100) NOT NULL UNIQUE,
		phone VARCHAR(20) NOT NULL,
		position VARCHAR(100) NOT NULL,
		salary DECIMAL(10, 2) NOT NULL,
		hired_date TIMESTAMP NOT NULL,
		created_at TIMESTAMP NOT NULL,
		updated_at TIMESTAMP NOT NULL
	);
	`

	_, err := db.Exec(tableSchema)
	if err != nil {
		return errors.WrapError("failed to create employees table", err)
	}

	// Create indexes
	indexQueries := []string{
		"CREATE INDEX IF NOT EXISTS idx_employees_email ON employees(email);",
		"CREATE INDEX IF NOT EXISTS idx_employees_created_at ON employees(created_at);",
	}

	for _, query := range indexQueries {
		_, err := db.Exec(query)
		if err != nil {
			return errors.WrapError("failed to create index", err)
		}
	}

	errors.LogInfo("Database schema initialized successfully")
	return nil
}

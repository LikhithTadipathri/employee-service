package main

import (
	"log"

	"employee-service/config"
	"employee-service/errors"
	"employee-service/http"
	"employee-service/utils/helpers"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v\n", err)
	}

	errors.LogInfo("Configuration loaded successfully")

	// Initialize database connection
	db, err := helpers.InitDB(cfg.GetDatabaseURL())
	if err != nil {
		log.Fatalf("Failed to initialize database: %v\n", err)
	}
	defer helpers.CloseDB(db)

	// Initialize database schema
	err = helpers.InitializeSchema(db)
	if err != nil {
		log.Fatalf("Failed to initialize database schema: %v\n", err)
	}

	// Create HTTP server
	server := http.NewServer(cfg, db)
	server.Setup()

	errors.LogInfo("Starting employee management service...")

	// Start server
	if err := server.Start(); err != nil {
		log.Fatalf("Server error: %v\n", err)
	}
}

package http

import (
	"database/sql"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"

	"employee-service/config"
	"employee-service/errors"
	"employee-service/http/handlers"
	"employee-service/http/middlewares"
	"employee-service/repositories/postgres"
	employeeService "employee-service/services/employee"
)

// Server holds all the dependencies for the HTTP server
type Server struct {
	router *chi.Mux
	config *config.Config
	db     *sql.DB
}

// NewServer creates a new HTTP server
func NewServer(cfg *config.Config, db *sql.DB) *Server {
	return &Server{
		router: chi.NewRouter(),
		config: cfg,
		db:     db,
	}
}

// Setup sets up all routes and middleware
func (s *Server) Setup() {
	// Add global middleware
	s.router.Use(middlewares.CORSMiddleware())
	s.router.Use(middlewares.LoggerMiddleware)

	// Initialize repositories, services and handlers
	employeeRepo := postgres.NewEmployeeRepository(s.db)
	employeeServiceInstance := employeeService.NewService(employeeRepo)
	employeeHandler := handlers.NewEmployeeHandler(employeeServiceInstance)

	// Health check endpoint (no auth required)
	s.router.Get("/health", s.healthCheck)

	// API routes with auth
	s.router.Route("/api/v1/employees", func(r chi.Router) {
		// Optional: Add auth middleware if needed
		// r.Use(middlewares.AuthMiddleware)

		// Create employee
		r.Post("/", employeeHandler.CreateEmployee)

		// List employees
		r.Get("/", employeeHandler.ListEmployees)

		// Get specific employee
		r.Get("/{id}", employeeHandler.GetEmployee)

		// Update employee
		r.Put("/{id}", employeeHandler.UpdateEmployee)

		// Delete employee
		r.Delete("/{id}", employeeHandler.DeleteEmployee)
	})
}

// healthCheck handles health check endpoint
func (s *Server) healthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"healthy"}`))
}

// GetRouter returns the chi router
func (s *Server) GetRouter() *chi.Mux {
	return s.router
}

// Start starts the HTTP server
func (s *Server) Start() error {
	addr := fmt.Sprintf(":%d", s.config.Server.Port)
	
	errors.LogInfo("Starting server on port " + addr)
	return http.ListenAndServe(addr, s.router)
}

package middlewares

import (
	"net/http"
	"strings"

	"employee-service/http/response"
)

// AuthMiddleware is a simple auth middleware that checks for bearer token
// In production, you'd validate JWT tokens here
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Get authorization header
		authHeader := r.Header.Get("Authorization")

		// For now, we just check if the header is present and has Bearer token
		if authHeader == "" {
			response.Error(w, http.StatusUnauthorized, "Authorization header is required")
			return
		}

		// Check if it starts with "Bearer "
		if !strings.HasPrefix(authHeader, "Bearer ") {
			response.Error(w, http.StatusUnauthorized, "Invalid authorization header format")
			return
		}

		// In production, validate the token here
		// token := strings.TrimPrefix(authHeader, "Bearer ")
		// validate token...

		next.ServeHTTP(w, r)
	})
}

// OptionalAuthMiddleware is auth middleware that doesn't require auth
// Useful for endpoints that can be accessed with or without authentication
func OptionalAuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Get authorization header if present
		authHeader := r.Header.Get("Authorization")

		if authHeader != "" {
			if !strings.HasPrefix(authHeader, "Bearer ") {
				response.Error(w, http.StatusUnauthorized, "Invalid authorization header format")
				return
			}
			// Validate token if present...
		}

		next.ServeHTTP(w, r)
	})
}

package main

import (
	"encoding/json"
	"net/http"

	"coupon-import-api/internal/handler"
)

// Route constants
const (
	baseAPI       = "/coupon-import-api/v1"
	routeHello    = "/hello"
	routeImports  = "/imports"
	routeImportID = "/imports/"
	routeHealth   = "/health"
)

// setupRoutes registers all API routes and returns the router
func setupRoutes(importHandler *handler.ImportHandler) http.Handler {
	mux := http.NewServeMux()

	// API routes
	mux.HandleFunc("GET "+baseAPI+routeHello, handleHello)
	mux.HandleFunc("POST "+baseAPI+routeImports, importHandler.CreateImport)
	mux.HandleFunc("GET "+baseAPI+routeImportID, importHandler.GetImport)

	// Health check
	mux.HandleFunc("GET "+routeHealth, handleHealth)

	return mux
}

// handleHello returns a simple greeting
func handleHello(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"message": "Hello from Coupon Import API",
	})
}

// handleHealth returns service health status
func handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "UP",
	})
}

// writeJSON encodes body as JSON and writes to response
func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}


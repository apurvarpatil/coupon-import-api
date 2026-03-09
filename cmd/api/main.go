package main

import (
	"log"
	"net/http"

	"coupon-import-api/internal/handler"
	"coupon-import-api/internal/service"
)

func main() {
	// Initialize services
	importService := service.NewImportService()

	// Initialize handlers with dependency injection
	importHandler := handler.NewImportHandler(importService)

	// Setup routes
	router := setupRoutes(importHandler)

	// Start server
	log.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", router))
}
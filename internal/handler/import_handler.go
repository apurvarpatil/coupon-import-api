package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"coupon-import-api/internal/service"
)

// ImportHandler handles HTTP requests for import operations
type ImportHandler struct {
	importService service.ImportService
}

// NewImportHandler creates a new ImportHandler with the given service
func NewImportHandler(importService service.ImportService) *ImportHandler {
	return &ImportHandler{importService: importService}
}

// CreateImport handles POST /coupon-import-api/v1/imports
func (h *ImportHandler) CreateImport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	file, fileHeader, err := r.FormFile("file")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "No file uploaded"})
		return
	}
	defer file.Close()

	importRecord, err := h.importService.CreateImport(fileHeader)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, importRecord)
}

// GetImport handles GET /coupon-import-api/v1/imports/{id}
func (h *ImportHandler) GetImport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	importID := strings.TrimPrefix(r.URL.Path, "/coupon-import-api/v1/imports/")
	if importID == "" || importID == r.URL.Path {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing import id"})
		return
	}

	importRecord, err := h.importService.GetImportByID(importID)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, importRecord)
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

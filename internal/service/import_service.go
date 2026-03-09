package service

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"io"
	"mime/multipart"
	"strconv"
	"strings"
	"sync"
	"time"

	"coupon-import-api/internal/model"

	"github.com/google/uuid"
)

const (
	// MaxFailedRecordsToStore limits how many failed records we keep in memory
	MaxFailedRecordsToStore = 100
	// BatchSize for processing records (memory efficient for large files)
	BatchSize = 1000
)

// ImportService interface defines the contract for import operations
type ImportService interface {
	CreateImport(file *multipart.FileHeader) (*model.Import, error)
	GetImportByID(id string) (*model.Import, error)
	ProcessImport(importID string, file *multipart.FileHeader) error
}

// importService is the concrete implementation of ImportService
type importService struct {
	imports   map[string]*model.Import
	mu        sync.RWMutex
	validator *Validator
	// In production, you would have a database repository here
	// promotionCodeRepo repository.PromotionCodeRepository
}

// NewImportService creates a new instance of ImportService
func NewImportService() ImportService {
	return &importService{
		imports:   make(map[string]*model.Import),
		validator: NewValidator(),
	}
}

// CreateImport creates a new import record and starts processing asynchronously
func (s *importService) CreateImport(file *multipart.FileHeader) (*model.Import, error) {
	if file == nil {
		return nil, fmt.Errorf("file cannot be nil")
	}

	// Validate file extension
	if !strings.HasSuffix(strings.ToLower(file.Filename), ".csv") {
		return nil, fmt.Errorf("invalid file type, expected CSV file")
	}

	// Create new import record
	importRecord := &model.Import{
		ID:               uuid.New().String(),
		FileName:         file.Filename,
		Status:           model.StatusPending,
		TotalRecords:     0,
		SuccessCount:     0,
		FailureCount:     0,
		ProcessedRecords: 0,
		FailedRecords:    []model.FailedRecord{},
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	// Store the import record
	s.mu.Lock()
	s.imports[importRecord.ID] = importRecord
	s.mu.Unlock()

	// Process the file asynchronously
	go s.ProcessImport(importRecord.ID, file)

	return importRecord, nil
}

// GetImportByID retrieves an import record by its ID
func (s *importService) GetImportByID(id string) (*model.Import, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	importRecord, exists := s.imports[id]
	if !exists {
		return nil, fmt.Errorf("import with ID %s not found", id)
	}

	return importRecord, nil
}

// ProcessImport processes the CSV file and updates the import status
func (s *importService) ProcessImport(importID string, file *multipart.FileHeader) error {
	// Update status to processing
	s.updateImportStatus(importID, model.StatusProcessing, "")

	// Open the file
	src, err := file.Open()
	if err != nil {
		s.updateImportStatus(importID, model.StatusFailed, fmt.Sprintf("failed to open file: %v", err))
		return err
	}
	defer src.Close()

	// Use buffered reader for large files
	reader := csv.NewReader(bufio.NewReader(src))
	reader.LazyQuotes = true
	reader.TrimLeadingSpace = true

	// Read header
	header, err := reader.Read()
	if err != nil {
		s.updateImportStatus(importID, model.StatusFailed, fmt.Sprintf("failed to read CSV header: %v", err))
		return err
	}

	// Validate header
	columnMap, err := s.validateAndMapHeader(header)
	if err != nil {
		s.updateImportStatus(importID, model.StatusFailed, err.Error())
		return err
	}

	// Process records in batches (memory efficient for large files)
	rowNumber := 1 // Start at 1 (header is row 0)
	successCount := 0
	failureCount := 0
	var failedRecords []model.FailedRecord

	// Reset validator for this import
	validator := NewValidator()

	for {
		rowNumber++
		record, err := reader.Read()

		// Check for EOF
		if err == io.EOF {
			break
		}

		// Handle CSV parsing errors
		if err != nil {
			failureCount++
			if len(failedRecords) < MaxFailedRecordsToStore {
				failedRecords = append(failedRecords, model.FailedRecord{
					RowNumber: rowNumber,
					Errors:    []string{fmt.Sprintf("CSV parsing error: %v", err)},
					RawData:   strings.Join(record, ","),
				})
			}
			continue
		}

		// Parse and validate the record
		promoCode, parseErrors := s.parsePromotionCode(record, columnMap, rowNumber)

		if len(parseErrors) > 0 {
			// Parsing failed
			failureCount++
			if len(failedRecords) < MaxFailedRecordsToStore {
				failedRecords = append(failedRecords, model.FailedRecord{
					RowNumber: rowNumber,
					Code:      promoCode.Code,
					Errors:    parseErrors,
					RawData:   strings.Join(record, ","),
				})
			}
			continue
		}

		// Validate the promotion code
		validationErrors := validator.ValidatePromotionCode(promoCode, rowNumber)

		if len(validationErrors) > 0 {
			// Validation failed
			failureCount++
			if len(failedRecords) < MaxFailedRecordsToStore {
				failedRecords = append(failedRecords, model.FailedRecord{
					RowNumber: rowNumber,
					Code:      promoCode.Code,
					Errors:    validationErrors,
					RawData:   strings.Join(record, ","),
				})
			}
			continue
		}

		// Valid record - save it
		err = s.savePromotionCode(promoCode)
		if err != nil {
			failureCount++
			if len(failedRecords) < MaxFailedRecordsToStore {
				failedRecords = append(failedRecords, model.FailedRecord{
					RowNumber: rowNumber,
					Code:      promoCode.Code,
					Errors:    []string{fmt.Sprintf("failed to save: %v", err)},
					RawData:   strings.Join(record, ","),
				})
			}
			continue
		}

		// Mark code as used to prevent duplicates in same import
		validator.MarkCodeAsUsed(promoCode.Code)
		successCount++

		// Update progress periodically (every batch)
		if (successCount+failureCount)%BatchSize == 0 {
			s.updateProgress(importID, successCount, failureCount, rowNumber-1, failedRecords)
		}
	}

	totalRecords := rowNumber - 1 // Subtract header row

	// Final update
	s.mu.Lock()
	if imp, exists := s.imports[importID]; exists {
		imp.Status = model.StatusCompleted
		imp.TotalRecords = totalRecords
		imp.SuccessCount = successCount
		imp.FailureCount = failureCount
		imp.ProcessedRecords = totalRecords
		imp.FailedRecords = failedRecords
		imp.UpdatedAt = time.Now()
		completedAt := time.Now()
		imp.CompletedAt = &completedAt

		if totalRecords == 0 {
			imp.ErrorMessage = "No records found in CSV file"
		}
	}
	s.mu.Unlock()

	return nil
}

// validateAndMapHeader validates CSV header and creates column mapping
func (s *importService) validateAndMapHeader(header []string) (map[string]int, error) {
	requiredColumns := []string{
		"code", "discount_type", "discount_value", "currency",
		"min_order_value", "valid_from", "valid_until", "max_uses", "use_count",
	}

	columnMap := make(map[string]int)

	// Map columns (case-insensitive)
	for i, col := range header {
		columnMap[strings.ToLower(strings.TrimSpace(col))] = i
	}

	// Check for required columns
	var missingColumns []string
	for _, required := range requiredColumns {
		if _, exists := columnMap[required]; !exists {
			missingColumns = append(missingColumns, required)
		}
	}

	if len(missingColumns) > 0 {
		return nil, fmt.Errorf("missing required columns: %s", strings.Join(missingColumns, ", "))
	}

	return columnMap, nil
}

// parsePromotionCode parses a CSV record into a PromotionCode
func (s *importService) parsePromotionCode(record []string, columnMap map[string]int, rowNumber int) (*model.PromotionCode, []string) {
	var errors []string

	// Helper to safely get column value
	getValue := func(columnName string) string {
		if idx, exists := columnMap[columnName]; exists && idx < len(record) {
			return strings.TrimSpace(record[idx])
		}
		return ""
	}

	promoCode := &model.PromotionCode{
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Parse code
	promoCode.Code = strings.ToUpper(getValue("code"))

	// Parse discount_type
	discountTypeStr := strings.ToLower(getValue("discount_type"))
	if discountTypeStr == "percentage" {
		promoCode.DiscountType = model.DiscountTypePercentage
	} else if discountTypeStr == "fixed_amount" {
		promoCode.DiscountType = model.DiscountTypeFixedAmount
	} else if discountTypeStr != "" {
		errors = append(errors, fmt.Sprintf("invalid discount_type: %s", discountTypeStr))
	}

	// Parse discount_value
	if val := getValue("discount_value"); val != "" {
		parsed, err := strconv.ParseFloat(val, 64)
		if err != nil {
			errors = append(errors, fmt.Sprintf("invalid discount_value: %s", val))
		} else {
			promoCode.DiscountValue = parsed
		}
	}

	// Parse currency
	promoCode.Currency = strings.ToUpper(getValue("currency"))

	// Parse min_order_value
	if val := getValue("min_order_value"); val != "" {
		parsed, err := strconv.ParseFloat(val, 64)
		if err != nil {
			errors = append(errors, fmt.Sprintf("invalid min_order_value: %s", val))
		} else {
			promoCode.MinOrderValue = parsed
		}
	}

	// Parse valid_from (support multiple date formats)
	if val := getValue("valid_from"); val != "" {
		parsed, err := s.parseDateTime(val)
		if err != nil {
			errors = append(errors, fmt.Sprintf("invalid valid_from date: %s", val))
		} else {
			promoCode.ValidFrom = parsed
		}
	}

	// Parse valid_until
	if val := getValue("valid_until"); val != "" {
		parsed, err := s.parseDateTime(val)
		if err != nil {
			errors = append(errors, fmt.Sprintf("invalid valid_until date: %s", val))
		} else {
			promoCode.ValidUntil = parsed
		}
	}

	// Parse max_uses
	if val := getValue("max_uses"); val != "" {
		parsed, err := strconv.Atoi(val)
		if err != nil {
			errors = append(errors, fmt.Sprintf("invalid max_uses: %s", val))
		} else {
			promoCode.MaxUses = parsed
		}
	}

	// Parse use_count
	if val := getValue("use_count"); val != "" {
		parsed, err := strconv.Atoi(val)
		if err != nil {
			errors = append(errors, fmt.Sprintf("invalid use_count: %s", val))
		} else {
			promoCode.UseCount = parsed
		}
	}

	return promoCode, errors
}

// parseDateTime parses date/datetime strings in multiple formats
func (s *importService) parseDateTime(value string) (time.Time, error) {
	formats := []string{
		"2006-01-02T15:04:05Z",
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05",
		"2006-01-02",
		"01/02/2006",
		"02/01/2006",
		"2006-01-02T15:04:05.000Z",
	}

	for _, format := range formats {
		if t, err := time.Parse(format, value); err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("unable to parse date: %s", value)
}

// savePromotionCode saves a promotion code (in production, this would save to database)
func (s *importService) savePromotionCode(code *model.PromotionCode) error {
	// In production, save to database:
	// return s.promotionCodeRepo.Create(code)

	// For now, just simulate a small delay
	time.Sleep(1 * time.Millisecond)
	return nil
}

// updateProgress updates the import progress
func (s *importService) updateProgress(importID string, successCount, failureCount, processedRecords int, failedRecords []model.FailedRecord) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if imp, exists := s.imports[importID]; exists {
		imp.SuccessCount = successCount
		imp.FailureCount = failureCount
		imp.ProcessedRecords = processedRecords
		imp.FailedRecords = failedRecords
		imp.UpdatedAt = time.Now()
	}
}

// updateImportStatus updates the import status
func (s *importService) updateImportStatus(importID string, status model.ImportStatus, errorMsg string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if imp, exists := s.imports[importID]; exists {
		imp.Status = status
		imp.ErrorMessage = errorMsg
		imp.UpdatedAt = time.Now()

		if status == model.StatusCompleted || status == model.StatusFailed {
			completedAt := time.Now()
			imp.CompletedAt = &completedAt
		}
	}
}


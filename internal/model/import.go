package model

import "time"

// ImportStatus represents the status of an import job
type ImportStatus string

const (
	StatusPending    ImportStatus = "PENDING"
	StatusProcessing ImportStatus = "PROCESSING"
	StatusCompleted  ImportStatus = "COMPLETED"
	StatusFailed     ImportStatus = "FAILED"
)

// DiscountType represents the type of discount
type DiscountType string

const (
	DiscountTypePercentage  DiscountType = "percentage"
	DiscountTypeFixedAmount DiscountType = "fixed_amount"
)

// Import represents a coupon import job
type Import struct {
	ID               string          `json:"id"`
	FileName         string          `json:"fileName"`
	Status           ImportStatus    `json:"status"`
	TotalRecords     int             `json:"totalRecords"`
	SuccessCount     int             `json:"successCount"`
	FailureCount     int             `json:"failureCount"`
	ProcessedRecords int             `json:"processedRecords"`
	ErrorMessage     string          `json:"errorMessage,omitempty"`
	FailedRecords    []FailedRecord  `json:"failedRecords,omitempty"`
	CreatedAt        time.Time       `json:"createdAt"`
	UpdatedAt        time.Time       `json:"updatedAt"`
	CompletedAt      *time.Time      `json:"completedAt,omitempty"`
}

// FailedRecord represents a record that failed validation or import
type FailedRecord struct {
	RowNumber int      `json:"rowNumber"`
	Code      string   `json:"code,omitempty"`
	Errors    []string `json:"errors"`
	RawData   string   `json:"rawData,omitempty"`
}

// PromotionCode represents a promotional coupon
type PromotionCode struct {
	Code          string       `json:"code"`
	DiscountType  DiscountType `json:"discountType"`
	DiscountValue float64      `json:"discountValue"`
	Currency      string       `json:"currency"`
	MinOrderValue float64      `json:"minOrderValue"`
	ValidFrom     time.Time    `json:"validFrom"`
	ValidUntil    time.Time    `json:"validUntil"`
	MaxUses       int          `json:"maxUses"`
	UseCount      int          `json:"useCount"`
	CreatedAt     time.Time    `json:"createdAt"`
	UpdatedAt     time.Time    `json:"updatedAt"`
}


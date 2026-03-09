package service

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"coupon-import-api/internal/model"
)

// Validator handles validation of promotion codes
type Validator struct {
	codePattern      *regexp.Regexp
	validCurrencies  map[string]bool
	existingCodes    map[string]bool // In production, this would query the database
}

// NewValidator creates a new validator instance
func NewValidator() *Validator {
	return &Validator{
		codePattern: regexp.MustCompile(`^[A-Z0-9\-]+$`),
		validCurrencies: map[string]bool{
			"USD": true, "EUR": true, "GBP": true, "JPY": true,
			"AUD": true, "CAD": true, "CHF": true, "CNY": true,
			"SEK": true, "NZD": true, "INR": true, "BRL": true,
			// Add more ISO 4217 codes as needed
		},
		existingCodes: make(map[string]bool),
	}
}

// ValidatePromotionCode validates a promotion code and returns a list of errors
func (v *Validator) ValidatePromotionCode(code *model.PromotionCode, rowNumber int) []string {
	var errors []string

	// Validate code
	if code.Code == "" {
		errors = append(errors, "code is required")
	} else {
		// Check format: uppercase alphanumeric with hyphens only
		if !v.codePattern.MatchString(code.Code) {
			errors = append(errors, "code must contain only uppercase letters, numbers, and hyphens")
		}

		// Check if code contains lowercase (should be uppercase)
		if strings.ToUpper(code.Code) != code.Code {
			errors = append(errors, "code must be uppercase")
		}

		// Check for spaces
		if strings.Contains(code.Code, " ") {
			errors = append(errors, "code cannot contain spaces")
		}

		// Check uniqueness (in production, check against database)
		if v.existingCodes[code.Code] {
			errors = append(errors, fmt.Sprintf("code '%s' is not unique, already exists", code.Code))
		}
	}

	// Validate discount_type
	if code.DiscountType != model.DiscountTypePercentage && code.DiscountType != model.DiscountTypeFixedAmount {
		errors = append(errors, "discount_type must be either 'percentage' or 'fixed_amount'")
	}

	// Validate discount_value
	if code.DiscountValue <= 0 {
		errors = append(errors, "discount_value must be greater than 0")
	}

	// Additional validation for percentage
	if code.DiscountType == model.DiscountTypePercentage && code.DiscountValue > 100 {
		errors = append(errors, "discount_value cannot exceed 100 for percentage discounts")
	}

	// Validate currency (required)
	if code.Currency == "" {
		errors = append(errors, "currency is required")
	} else {
		// Ensure uppercase
		code.Currency = strings.ToUpper(code.Currency)

		// Check if valid ISO 4217 code
		if !v.validCurrencies[code.Currency] {
			errors = append(errors, fmt.Sprintf("currency '%s' is not a valid ISO 4217 code", code.Currency))
		}
	}

	// Validate min_order_value
	if code.MinOrderValue < 0 {
		errors = append(errors, "min_order_value cannot be negative")
	}

	// Validate dates
	if code.ValidFrom.IsZero() {
		errors = append(errors, "valid_from is required")
	}

	if code.ValidUntil.IsZero() {
		errors = append(errors, "valid_until is required")
	}

	// Check that valid_until is after valid_from
	if !code.ValidFrom.IsZero() && !code.ValidUntil.IsZero() {
		if !code.ValidUntil.After(code.ValidFrom) {
			errors = append(errors, "valid_until must be after valid_from")
		}
	}

	// Check if dates are in the past (warning - might be intentional)
	now := time.Now()
	if !code.ValidUntil.IsZero() && code.ValidUntil.Before(now) {
		errors = append(errors, fmt.Sprintf("valid_until is in the past (%s)", code.ValidUntil.Format("2006-01-02")))
	}

	// Validate max_uses
	if code.MaxUses < 0 {
		errors = append(errors, "max_uses cannot be negative")
	}

	// Validate use_count
	if code.UseCount < 0 {
		errors = append(errors, "use_count cannot be negative")
	}

	// Check logical constraint: use_count shouldn't exceed max_uses
	if code.MaxUses > 0 && code.UseCount > code.MaxUses {
		errors = append(errors, "use_count cannot exceed max_uses")
	}

	// Currency-specific validation for fixed_amount discounts
	if code.DiscountType == model.DiscountTypeFixedAmount && code.MinOrderValue > 0 {
		if code.DiscountValue >= code.MinOrderValue {
			errors = append(errors, "discount_value should be less than min_order_value for fixed_amount discounts")
		}
	}

	return errors
}

// MarkCodeAsUsed marks a code as existing (to prevent duplicates in same import)
func (v *Validator) MarkCodeAsUsed(code string) {
	v.existingCodes[code] = true
}

// Reset clears the existing codes map (useful for testing)
func (v *Validator) Reset() {
	v.existingCodes = make(map[string]bool)
}


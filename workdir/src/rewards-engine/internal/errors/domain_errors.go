package errors

import "fmt"

type DomainError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

func (e *DomainError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Common errors
var (
	ErrInvalidInput      = &DomainError{Code: "INVALID_INPUT", Message: "Invalid input data"}
	ErrNotFound          = &DomainError{Code: "NOT_FOUND", Message: "Resource not found"}
	ErrInternalError     = &DomainError{Code: "INTERNAL_ERROR", Message: "Internal system error"}
)

// Rewards Engine specific errors
var (
	ErrTransactionNotFound     = &DomainError{Code: "TXN_NOT_FOUND", Message: "Transaction not found"}
	ErrInvalidTransactionData  = &DomainError{Code: "TXN_INVALID_DATA", Message: "Invalid transaction data"}
	ErrDuplicateTransaction    = &DomainError{Code: "TXN_DUPLICATE", Message: "Duplicate transaction"}
	ErrInsufficientPoints      = &DomainError{Code: "POINTS_INSUFFICIENT", Message: "Insufficient points balance"}
	ErrCategoryNotFound        = &DomainError{Code: "CAT_NOT_FOUND", Message: "Category not found"}
	ErrTierCalculationFailed   = &DomainError{Code: "TIER_CALC_FAILED", Message: "Tier calculation failed"}
	ErrPointsCalculationFailed = &DomainError{Code: "POINTS_CALC_FAILED", Message: "Points calculation failed"}
)

func NewValidationError(field, message string) *DomainError {
	return &DomainError{
		Code:    "VALIDATION_ERROR",
		Message: message,
		Details: fmt.Sprintf("Field: %s", field),
	}
}

func WrapError(err error, code, message string) *DomainError {
	return &DomainError{
		Code:    code,
		Message: message,
		Details: err.Error(),
	}
}
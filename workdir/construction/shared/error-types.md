# Standardized Error Types - Cross-Unit

## Base Error Structure
```go
type DomainError struct {
    Code    string `json:"code"`
    Message string `json:"message"`
    Details string `json:"details,omitempty"`
    Field   string `json:"field,omitempty"`
}

func (e *DomainError) Error() string {
    return fmt.Sprintf("%s: %s", e.Code, e.Message)
}
```

## Common Error Codes
```go
var (
    // Validation Errors
    ErrInvalidInput     = &DomainError{Code: "INVALID_INPUT", Message: "Invalid input data"}
    ErrMissingField     = &DomainError{Code: "MISSING_FIELD", Message: "Required field is missing"}
    ErrInvalidFormat    = &DomainError{Code: "INVALID_FORMAT", Message: "Invalid data format"}
    
    // Authentication/Authorization
    ErrUnauthorized     = &DomainError{Code: "UNAUTHORIZED", Message: "Authentication required"}
    ErrForbidden        = &DomainError{Code: "FORBIDDEN", Message: "Access denied"}
    ErrInvalidToken     = &DomainError{Code: "INVALID_TOKEN", Message: "Invalid authentication token"}
    
    // Resource Errors
    ErrNotFound         = &DomainError{Code: "NOT_FOUND", Message: "Resource not found"}
    ErrAlreadyExists    = &DomainError{Code: "ALREADY_EXISTS", Message: "Resource already exists"}
    ErrConflict         = &DomainError{Code: "CONFLICT", Message: "Resource conflict"}
    
    // System Errors
    ErrInternalError    = &DomainError{Code: "INTERNAL_ERROR", Message: "Internal system error"}
    ErrServiceUnavailable = &DomainError{Code: "SERVICE_UNAVAILABLE", Message: "Service temporarily unavailable"}
    ErrTimeout          = &DomainError{Code: "TIMEOUT", Message: "Operation timeout"}
)
```

## Unit-Specific Error Codes

### Rewards Engine Errors
```go
var (
    ErrTransactionNotFound     = &DomainError{Code: "TXN_NOT_FOUND", Message: "Transaction not found"}
    ErrDuplicateTransaction    = &DomainError{Code: "TXN_DUPLICATE", Message: "Duplicate transaction"}
    ErrInvalidTransactionData  = &DomainError{Code: "TXN_INVALID_DATA", Message: "Invalid transaction data"}
    ErrPointsCalculationFailed = &DomainError{Code: "POINTS_CALC_FAILED", Message: "Points calculation failed"}
    ErrTierCalculationFailed   = &DomainError{Code: "TIER_CALC_FAILED", Message: "Tier calculation failed"}
    ErrCategoryNotFound        = &DomainError{Code: "CAT_NOT_FOUND", Message: "Category not found"}
)
```

### Redemption Services Errors
```go
var (
    ErrInsufficientPoints      = &DomainError{Code: "POINTS_INSUFFICIENT", Message: "Insufficient points balance"}
    ErrRewardItemNotFound      = &DomainError{Code: "REWARD_NOT_FOUND", Message: "Reward item not found"}
    ErrInventoryUnavailable    = &DomainError{Code: "INVENTORY_UNAVAILABLE", Message: "Insufficient inventory"}
    ErrOrderNotFound           = &DomainError{Code: "ORDER_NOT_FOUND", Message: "Redemption order not found"}
    ErrOrderCancelled          = &DomainError{Code: "ORDER_CANCELLED", Message: "Order has been cancelled"}
    ErrFulfillmentFailed       = &DomainError{Code: "FULFILLMENT_FAILED", Message: "Order fulfillment failed"}
)
```

### Customer Portal Errors
```go
var (
    ErrCustomerNotFound        = &DomainError{Code: "CUSTOMER_NOT_FOUND", Message: "Customer not found"}
    ErrDashboardLoadFailed     = &DomainError{Code: "DASHBOARD_LOAD_FAILED", Message: "Failed to load dashboard"}
    ErrProfileUpdateFailed     = &DomainError{Code: "PROFILE_UPDATE_FAILED", Message: "Failed to update profile"}
    ErrSessionExpired          = &DomainError{Code: "SESSION_EXPIRED", Message: "User session expired"}
)
```

### Analytics & Insights Errors
```go
var (
    ErrInsightGenerationFailed = &DomainError{Code: "INSIGHT_GEN_FAILED", Message: "Failed to generate insights"}
    ErrRecommendationFailed    = &DomainError{Code: "RECOMMENDATION_FAILED", Message: "Failed to generate recommendations"}
    ErrMLServiceUnavailable    = &DomainError{Code: "ML_SERVICE_UNAVAILABLE", Message: "ML service unavailable"}
    ErrDataProcessingFailed    = &DomainError{Code: "DATA_PROCESSING_FAILED", Message: "Data processing failed"}
)
```

### Engagement & Communications Errors
```go
var (
    ErrCampaignNotFound        = &DomainError{Code: "CAMPAIGN_NOT_FOUND", Message: "Campaign not found"}
    ErrNotificationFailed      = &DomainError{Code: "NOTIFICATION_FAILED", Message: "Notification delivery failed"}
    ErrTemplateNotFound        = &DomainError{Code: "TEMPLATE_NOT_FOUND", Message: "Template not found"}
    ErrSegmentationFailed      = &DomainError{Code: "SEGMENTATION_FAILED", Message: "Customer segmentation failed"}
    ErrAchievementNotFound     = &DomainError{Code: "ACHIEVEMENT_NOT_FOUND", Message: "Achievement not found"}
)
```

## Error Helper Functions
```go
func NewValidationError(field, message string) *DomainError {
    return &DomainError{
        Code:    "VALIDATION_ERROR",
        Message: message,
        Field:   field,
    }
}

func NewNotFoundError(resource string) *DomainError {
    return &DomainError{
        Code:    "NOT_FOUND",
        Message: fmt.Sprintf("%s not found", resource),
    }
}

func WrapError(err error, code, message string) *DomainError {
    return &DomainError{
        Code:    code,
        Message: message,
        Details: err.Error(),
    }
}
```
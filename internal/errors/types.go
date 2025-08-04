package errors

import (
	"fmt"
	"net/http"
)

// ErrorType represents the type of error
type ErrorType string

const (
	// Configuration errors
	ErrorTypeConfig ErrorType = "CONFIG"

	// API connection errors
	ErrorTypeConnection ErrorType = "CONNECTION"

	// Authentication errors
	ErrorTypeAuth ErrorType = "AUTH"

	// Permission errors
	ErrorTypePermission ErrorType = "PERMISSION"

	// Not found errors
	ErrorTypeNotFound ErrorType = "NOT_FOUND"

	// Rate limiting errors
	ErrorTypeRateLimit ErrorType = "RATE_LIMIT"

	// Data validation errors
	ErrorTypeValidation ErrorType = "VALIDATION"

	// Timezone handling errors
	ErrorTypeTimezone ErrorType = "TIMEZONE"

	// Data processing errors
	ErrorTypeProcessing ErrorType = "PROCESSING"

	// Unknown/generic errors
	ErrorTypeUnknown ErrorType = "UNKNOWN"
)

// AppError represents a structured application error
type AppError struct {
	Type        ErrorType `json:"type"`
	Message     string    `json:"message"`
	UserMessage string    `json:"userMessage,omitempty"`
	Details     string    `json:"details,omitempty"`
	Cause       error     `json:"-"`
	Retryable   bool      `json:"retryable"`
	HTTPStatus  int       `json:"httpStatus,omitempty"`
}

// Error implements the error interface
func (e *AppError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %s (caused by: %v)", e.Type, e.Message, e.Cause)
	}
	return fmt.Sprintf("%s: %s", e.Type, e.Message)
}

// Unwrap returns the underlying cause
func (e *AppError) Unwrap() error {
	return e.Cause
}

// GetUserMessage returns a user-friendly error message
func (e *AppError) GetUserMessage() string {
	if e.UserMessage != "" {
		return e.UserMessage
	}
	return e.Message
}

// IsRetryable returns whether the error should be retried
func (e *AppError) IsRetryable() bool {
	return e.Retryable
}

// NewAppError creates a new application error
func NewAppError(errorType ErrorType, message string, cause error) *AppError {
	return &AppError{
		Type:       errorType,
		Message:    message,
		Cause:      cause,
		Retryable:  false,
		HTTPStatus: 0,
	}
}

// WithUserMessage adds a user-friendly message
func (e *AppError) WithUserMessage(msg string) *AppError {
	e.UserMessage = msg
	return e
}

// WithDetails adds additional details
func (e *AppError) WithDetails(details string) *AppError {
	e.Details = details
	return e
}

// WithRetryable marks the error as retryable
func (e *AppError) WithRetryable(retryable bool) *AppError {
	e.Retryable = retryable
	return e
}

// WithHTTPStatus adds HTTP status code
func (e *AppError) WithHTTPStatus(status int) *AppError {
	e.HTTPStatus = status
	return e
}

// Configuration errors
func NewConfigError(message string, cause error) *AppError {
	return NewAppError(ErrorTypeConfig, message, cause).
		WithUserMessage("Configuration error. Please check your settings and try again.")
}

// Connection errors
func NewConnectionError(message string, cause error) *AppError {
	return NewAppError(ErrorTypeConnection, message, cause).
		WithUserMessage("Unable to connect to Jira instance. Please check your network connection and base URL.").
		WithRetryable(true)
}

// Authentication errors
func NewAuthError(message string, cause error) *AppError {
	return NewAppError(ErrorTypeAuth, message, cause).
		WithUserMessage("Invalid credentials. Please check your API key and email address.").
		WithHTTPStatus(http.StatusUnauthorized)
}

// Permission errors
func NewPermissionError(project string, cause error) *AppError {
	userMsg := fmt.Sprintf("Project '%s' not found or access denied. Please check the project key and your permissions.", project)
	return NewAppError(ErrorTypePermission, fmt.Sprintf("access denied to project: %s", project), cause).
		WithUserMessage(userMsg).
		WithHTTPStatus(http.StatusForbidden)
}

// Not found errors
func NewNotFoundError(resource string, cause error) *AppError {
	userMsg := fmt.Sprintf("Resource '%s' not found.", resource)
	return NewAppError(ErrorTypeNotFound, fmt.Sprintf("resource not found: %s", resource), cause).
		WithUserMessage(userMsg).
		WithHTTPStatus(http.StatusNotFound)
}

// Rate limit errors
func NewRateLimitError(cause error) *AppError {
	return NewAppError(ErrorTypeRateLimit, "API rate limit exceeded", cause).
		WithUserMessage("Jira API rate limit exceeded. Please try again later.").
		WithRetryable(true).
		WithHTTPStatus(http.StatusTooManyRequests)
}

// Validation errors
func NewValidationError(field string, value string, cause error) *AppError {
	message := fmt.Sprintf("validation failed for field '%s' with value '%s'", field, value)
	userMsg := fmt.Sprintf("Invalid value for %s: %s", field, value)
	return NewAppError(ErrorTypeValidation, message, cause).
		WithUserMessage(userMsg)
}

// Timezone errors
func NewTimezoneError(timezone string, cause error) *AppError {
	message := fmt.Sprintf("timezone error: %s", timezone)
	userMsg := "Could not determine user timezone, using UTC as fallback"
	return NewAppError(ErrorTypeTimezone, message, cause).
		WithUserMessage(userMsg).
		WithRetryable(false)
}

// Processing errors
func NewProcessingError(message string, cause error) *AppError {
	return NewAppError(ErrorTypeProcessing, message, cause).
		WithUserMessage("An error occurred while processing data. Please try again.")
}

// No data errors
func NewNoDataError(project string, date string) *AppError {
	userMsg := fmt.Sprintf("No time logged for project '%s' on %s", project, date)
	return NewAppError(ErrorTypeNotFound, fmt.Sprintf("no worklog data found for project %s on %s", project, date), nil).
		WithUserMessage(userMsg)
}

// Helper functions to check error types
func IsConfigError(err error) bool {
	return isErrorType(err, ErrorTypeConfig)
}

func IsConnectionError(err error) bool {
	return isErrorType(err, ErrorTypeConnection)
}

func IsAuthError(err error) bool {
	return isErrorType(err, ErrorTypeAuth)
}

func IsPermissionError(err error) bool {
	return isErrorType(err, ErrorTypePermission)
}

func IsNotFoundError(err error) bool {
	return isErrorType(err, ErrorTypeNotFound)
}

func IsRateLimitError(err error) bool {
	return isErrorType(err, ErrorTypeRateLimit)
}

func IsValidationError(err error) bool {
	return isErrorType(err, ErrorTypeValidation)
}

func IsTimezoneError(err error) bool {
	return isErrorType(err, ErrorTypeTimezone)
}

func IsProcessingError(err error) bool {
	return isErrorType(err, ErrorTypeProcessing)
}

func IsRetryableError(err error) bool {
	if appErr, ok := err.(*AppError); ok {
		return appErr.IsRetryable()
	}
	return false
}

func isErrorType(err error, errorType ErrorType) bool {
	if appErr, ok := err.(*AppError); ok {
		return appErr.Type == errorType
	}
	return false
}

// GetUserMessage extracts user-friendly message from any error
func GetUserMessage(err error) string {
	if appErr, ok := err.(*AppError); ok {
		return appErr.GetUserMessage()
	}
	return err.Error()
}

// GetErrorType extracts error type from any error
func GetErrorType(err error) ErrorType {
	if appErr, ok := err.(*AppError); ok {
		return appErr.Type
	}
	return ErrorTypeUnknown
}

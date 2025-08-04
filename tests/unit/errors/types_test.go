package errors

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	appErrors "github.com/artembykov/jira_day_tracking/internal/errors"
)

func TestAppError_Error(t *testing.T) {
	tests := []struct {
		name     string
		appError *appErrors.AppError
		expected string
	}{
		{
			name: "error with cause",
			appError: &appErrors.AppError{
				Type:    appErrors.ErrorTypeConfig,
				Message: "configuration error",
				Cause:   errors.New("underlying error"),
			},
			expected: "CONFIG: configuration error (caused by: underlying error)",
		},
		{
			name: "error without cause",
			appError: &appErrors.AppError{
				Type:    appErrors.ErrorTypeAuth,
				Message: "authentication failed",
				Cause:   nil,
			},
			expected: "AUTH: authentication failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.appError.Error())
		})
	}
}

func TestAppError_Unwrap(t *testing.T) {
	cause := errors.New("underlying error")
	appError := &appErrors.AppError{
		Type:    appErrors.ErrorTypeConfig,
		Message: "configuration error",
		Cause:   cause,
	}

	assert.Equal(t, cause, appError.Unwrap())
}

func TestAppError_GetUserMessage(t *testing.T) {
	tests := []struct {
		name        string
		appError    *appErrors.AppError
		expected    string
		description string
	}{
		{
			name: "with user message",
			appError: &appErrors.AppError{
				Message:     "technical message",
				UserMessage: "user-friendly message",
			},
			expected:    "user-friendly message",
			description: "should return user message when available",
		},
		{
			name: "without user message",
			appError: &appErrors.AppError{
				Message:     "technical message",
				UserMessage: "",
			},
			expected:    "technical message",
			description: "should fallback to technical message",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.appError.GetUserMessage(), tt.description)
		})
	}
}

func TestAppError_IsRetryable(t *testing.T) {
	tests := []struct {
		name      string
		retryable bool
	}{
		{"retryable error", true},
		{"non-retryable error", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			appError := &appErrors.AppError{
				Retryable: tt.retryable,
			}
			assert.Equal(t, tt.retryable, appError.IsRetryable())
		})
	}
}

func TestNewAppError(t *testing.T) {
	cause := errors.New("test cause")
	appError := appErrors.NewAppError(appErrors.ErrorTypeConfig, "test message", cause)

	assert.Equal(t, appErrors.ErrorTypeConfig, appError.Type)
	assert.Equal(t, "test message", appError.Message)
	assert.Equal(t, cause, appError.Cause)
	assert.False(t, appError.Retryable)
	assert.Equal(t, 0, appError.HTTPStatus)
}

func TestAppError_WithMethods(t *testing.T) {
	appError := appErrors.NewAppError(appErrors.ErrorTypeConfig, "test message", nil)

	// Test chaining
	result := appError.
		WithUserMessage("user message").
		WithDetails("detailed info").
		WithRetryable(true).
		WithHTTPStatus(http.StatusBadRequest)

	assert.Equal(t, appError, result, "methods should return same instance for chaining")
	assert.Equal(t, "user message", appError.UserMessage)
	assert.Equal(t, "detailed info", appError.Details)
	assert.True(t, appError.Retryable)
	assert.Equal(t, http.StatusBadRequest, appError.HTTPStatus)
}

func TestConfigError(t *testing.T) {
	cause := errors.New("test cause")
	err := appErrors.NewConfigError("config message", cause)

	assert.Equal(t, appErrors.ErrorTypeConfig, err.Type)
	assert.Equal(t, "config message", err.Message)
	assert.Equal(t, cause, err.Cause)
	assert.Equal(t, "Configuration error. Please check your settings and try again.", err.UserMessage)
	assert.False(t, err.Retryable)
}

func TestConnectionError(t *testing.T) {
	cause := errors.New("connection failed")
	err := appErrors.NewConnectionError("connection message", cause)

	assert.Equal(t, appErrors.ErrorTypeConnection, err.Type)
	assert.Equal(t, "connection message", err.Message)
	assert.Equal(t, cause, err.Cause)
	assert.Contains(t, err.UserMessage, "Unable to connect to Jira instance")
	assert.True(t, err.Retryable)
}

func TestAuthError(t *testing.T) {
	cause := errors.New("auth failed")
	err := appErrors.NewAuthError("auth message", cause)

	assert.Equal(t, appErrors.ErrorTypeAuth, err.Type)
	assert.Equal(t, "auth message", err.Message)
	assert.Equal(t, cause, err.Cause)
	assert.Contains(t, err.UserMessage, "Invalid credentials")
	assert.Equal(t, http.StatusUnauthorized, err.HTTPStatus)
}

func TestPermissionError(t *testing.T) {
	cause := errors.New("permission denied")
	err := appErrors.NewPermissionError("TEST_PROJECT", cause)

	assert.Equal(t, appErrors.ErrorTypePermission, err.Type)
	assert.Contains(t, err.Message, "TEST_PROJECT")
	assert.Equal(t, cause, err.Cause)
	assert.Contains(t, err.UserMessage, "TEST_PROJECT")
	assert.Contains(t, err.UserMessage, "not found or access denied")
	assert.Equal(t, http.StatusForbidden, err.HTTPStatus)
}

func TestNotFoundError(t *testing.T) {
	cause := errors.New("not found")
	err := appErrors.NewNotFoundError("test_resource", cause)

	assert.Equal(t, appErrors.ErrorTypeNotFound, err.Type)
	assert.Contains(t, err.Message, "test_resource")
	assert.Equal(t, cause, err.Cause)
	assert.Contains(t, err.UserMessage, "test_resource")
	assert.Contains(t, err.UserMessage, "not found")
	assert.Equal(t, http.StatusNotFound, err.HTTPStatus)
}

func TestRateLimitError(t *testing.T) {
	cause := errors.New("rate limited")
	err := appErrors.NewRateLimitError(cause)

	assert.Equal(t, appErrors.ErrorTypeRateLimit, err.Type)
	assert.Contains(t, err.Message, "rate limit exceeded")
	assert.Equal(t, cause, err.Cause)
	assert.Contains(t, err.UserMessage, "rate limit exceeded")
	assert.True(t, err.Retryable)
	assert.Equal(t, http.StatusTooManyRequests, err.HTTPStatus)
}

func TestValidationError(t *testing.T) {
	cause := errors.New("validation failed")
	err := appErrors.NewValidationError("email", "invalid@", cause)

	assert.Equal(t, appErrors.ErrorTypeValidation, err.Type)
	assert.Contains(t, err.Message, "email")
	assert.Contains(t, err.Message, "invalid@")
	assert.Equal(t, cause, err.Cause)
	assert.Contains(t, err.UserMessage, "email")
	assert.Contains(t, err.UserMessage, "invalid@")
}

func TestTimezoneError(t *testing.T) {
	cause := errors.New("timezone error")
	err := appErrors.NewTimezoneError("Invalid/Timezone", cause)

	assert.Equal(t, appErrors.ErrorTypeTimezone, err.Type)
	assert.Contains(t, err.Message, "Invalid/Timezone")
	assert.Equal(t, cause, err.Cause)
	assert.Contains(t, err.UserMessage, "timezone")
	assert.Contains(t, err.UserMessage, "UTC")
	assert.False(t, err.Retryable)
}

func TestProcessingError(t *testing.T) {
	cause := errors.New("processing failed")
	err := appErrors.NewProcessingError("processing message", cause)

	assert.Equal(t, appErrors.ErrorTypeProcessing, err.Type)
	assert.Equal(t, "processing message", err.Message)
	assert.Equal(t, cause, err.Cause)
	assert.Contains(t, err.UserMessage, "processing data")
}

func TestNoDataError(t *testing.T) {
	err := appErrors.NewNoDataError("TEST_PROJECT", "2023-12-01")

	assert.Equal(t, appErrors.ErrorTypeNotFound, err.Type)
	assert.Contains(t, err.Message, "TEST_PROJECT")
	assert.Contains(t, err.Message, "2023-12-01")
	assert.Nil(t, err.Cause)
	assert.Contains(t, err.UserMessage, "No time logged")
	assert.Contains(t, err.UserMessage, "TEST_PROJECT")
	assert.Contains(t, err.UserMessage, "2023-12-01")
}

func TestErrorTypeCheckers(t *testing.T) {
	tests := []struct {
		name      string
		errorType appErrors.ErrorType
		checker   func(error) bool
	}{
		{"config error", appErrors.ErrorTypeConfig, appErrors.IsConfigError},
		{"connection error", appErrors.ErrorTypeConnection, appErrors.IsConnectionError},
		{"auth error", appErrors.ErrorTypeAuth, appErrors.IsAuthError},
		{"permission error", appErrors.ErrorTypePermission, appErrors.IsPermissionError},
		{"not found error", appErrors.ErrorTypeNotFound, appErrors.IsNotFoundError},
		{"rate limit error", appErrors.ErrorTypeRateLimit, appErrors.IsRateLimitError},
		{"validation error", appErrors.ErrorTypeValidation, appErrors.IsValidationError},
		{"timezone error", appErrors.ErrorTypeTimezone, appErrors.IsTimezoneError},
		{"processing error", appErrors.ErrorTypeProcessing, appErrors.IsProcessingError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Test positive case
			err := appErrors.NewAppError(tt.errorType, "test message", nil)
			assert.True(t, tt.checker(err), "should return true for correct error type")

			// Test negative case with different error type
			wrongErr := appErrors.NewAppError(appErrors.ErrorTypeUnknown, "test message", nil)
			assert.False(t, tt.checker(wrongErr), "should return false for wrong error type")

			// Test negative case with non-AppError
			genericErr := errors.New("generic error")
			assert.False(t, tt.checker(genericErr), "should return false for non-AppError")
		})
	}
}

func TestIsRetryableError(t *testing.T) {
	tests := []struct {
		name      string
		error     error
		retryable bool
	}{
		{
			name:      "retryable AppError",
			error:     appErrors.NewAppError(appErrors.ErrorTypeConnection, "test", nil).WithRetryable(true),
			retryable: true,
		},
		{
			name:      "non-retryable AppError",
			error:     appErrors.NewAppError(appErrors.ErrorTypeConfig, "test", nil).WithRetryable(false),
			retryable: false,
		},
		{
			name:      "generic error",
			error:     errors.New("generic error"),
			retryable: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.retryable, appErrors.IsRetryableError(tt.error))
		})
	}
}

func TestGetUserMessage(t *testing.T) {
	tests := []struct {
		name     string
		error    error
		expected string
	}{
		{
			name:     "AppError with user message",
			error:    appErrors.NewAppError(appErrors.ErrorTypeConfig, "technical", nil).WithUserMessage("user friendly"),
			expected: "user friendly",
		},
		{
			name:     "AppError without user message",
			error:    appErrors.NewAppError(appErrors.ErrorTypeConfig, "technical", nil),
			expected: "technical",
		},
		{
			name:     "generic error",
			error:    errors.New("generic error message"),
			expected: "generic error message",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, appErrors.GetUserMessage(tt.error))
		})
	}
}

func TestGetErrorType(t *testing.T) {
	tests := []struct {
		name         string
		error        error
		expectedType appErrors.ErrorType
	}{
		{
			name:         "AppError",
			error:        appErrors.NewAppError(appErrors.ErrorTypeConfig, "test", nil),
			expectedType: appErrors.ErrorTypeConfig,
		},
		{
			name:         "generic error",
			error:        errors.New("generic error"),
			expectedType: appErrors.ErrorTypeUnknown,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expectedType, appErrors.GetErrorType(tt.error))
		})
	}
}

func TestErrorChaining(t *testing.T) {
	originalErr := errors.New("original error")
	wrappedErr := fmt.Errorf("wrapped: %w", originalErr)
	appErr := appErrors.NewConfigError("config error", wrappedErr)

	// Test that we can unwrap through the chain
	assert.Equal(t, wrappedErr, appErr.Unwrap())
	assert.True(t, errors.Is(appErr, wrappedErr))
	assert.True(t, errors.Is(appErr, originalErr))
}

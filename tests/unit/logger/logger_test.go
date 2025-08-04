package logger

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/artembykov/jira_day_tracking/internal/logger"
)

func TestNew(t *testing.T) {
	log := logger.New()
	assert.NotNil(t, log)
}

func TestNewWithWriters(t *testing.T) {
	var errorBuf, infoBuf bytes.Buffer
	log := logger.NewWithWriters(&errorBuf, &infoBuf)
	assert.NotNil(t, log)

	// Test that writers are used correctly
	log.Error("test error")
	log.Info("test info")

	assert.Contains(t, errorBuf.String(), "test error")
	assert.Contains(t, infoBuf.String(), "test info")
}

func TestLogger_Error(t *testing.T) {
	var errorBuf, infoBuf bytes.Buffer
	log := logger.NewWithWriters(&errorBuf, &infoBuf)

	log.Error("error message")

	output := errorBuf.String()
	assert.Contains(t, output, "error message")
	assert.Empty(t, infoBuf.String(), "error should not go to info writer")
}

func TestLogger_Errorf(t *testing.T) {
	var errorBuf, infoBuf bytes.Buffer
	log := logger.NewWithWriters(&errorBuf, &infoBuf)

	log.Errorf("error %s with number %d", "message", 42)

	output := errorBuf.String()
	assert.Contains(t, output, "error message with number 42")
}

func TestLogger_ErrorWithCause(t *testing.T) {
	var errorBuf, infoBuf bytes.Buffer
	log := logger.NewWithWriters(&errorBuf, &infoBuf)

	tests := []struct {
		name     string
		message  string
		cause    error
		expected string
	}{
		{
			name:     "with cause",
			message:  "operation failed",
			cause:    errors.New("underlying error"),
			expected: "operation failed: underlying error",
		},
		{
			name:     "without cause",
			message:  "operation failed",
			cause:    nil,
			expected: "operation failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errorBuf.Reset()
			log.ErrorWithCause(tt.message, tt.cause)

			output := errorBuf.String()
			assert.Contains(t, output, "ERROR:")
			assert.Contains(t, output, tt.expected)
		})
	}
}

func TestLogger_Info(t *testing.T) {
	var errorBuf, infoBuf bytes.Buffer
	log := logger.NewWithWriters(&errorBuf, &infoBuf)

	log.Info("info message")

	output := infoBuf.String()
	assert.Contains(t, output, "info message")
	assert.Empty(t, errorBuf.String(), "info should not go to error writer")
}

func TestLogger_Warn(t *testing.T) {
	var errorBuf, infoBuf bytes.Buffer
	log := logger.NewWithWriters(&errorBuf, &infoBuf)

	log.Warn("warning message")

	output := errorBuf.String()
	assert.Contains(t, output, "WARN: warning message")
	assert.Empty(t, infoBuf.String(), "warnings should go to error writer")
}

func TestLogger_Debug(t *testing.T) {
	var errorBuf, infoBuf bytes.Buffer
	log := logger.NewWithWriters(&errorBuf, &infoBuf)

	// Debug should be no-op in current implementation
	log.Debug("debug message")

	assert.Empty(t, errorBuf.String(), "debug should be no-op")
	assert.Empty(t, infoBuf.String(), "debug should be no-op")
}

func TestGlobalLoggerFunctions(t *testing.T) {
	var errorBuf, infoBuf bytes.Buffer
	originalLogger := logger.GetDefaultLogger()
	defer logger.SetDefaultLogger(originalLogger)

	// Set custom logger for testing
	testLogger := logger.NewWithWriters(&errorBuf, &infoBuf)
	logger.SetDefaultLogger(testLogger)

	// Test global functions
	logger.Error("global error")
	logger.Errorf("global error %d", 123)
	logger.ErrorWithCause("global error with cause", errors.New("cause"))
	logger.Info("global info")
	logger.Warn("global warning")
	logger.Debug("global debug")

	errorOutput := errorBuf.String()
	infoOutput := infoBuf.String()

	// Check error messages
	assert.Contains(t, errorOutput, "global error")
	assert.Contains(t, errorOutput, "global error 123")
	assert.Contains(t, errorOutput, "global error with cause: cause")
	assert.Contains(t, errorOutput, "WARN: global warning")

	// Check info messages
	assert.Contains(t, infoOutput, "global info")

	// Debug should be no-op
	assert.NotContains(t, errorOutput, "global debug")
	assert.NotContains(t, infoOutput, "global debug")
}

func TestSetAndGetDefaultLogger(t *testing.T) {
	originalLogger := logger.GetDefaultLogger()
	assert.NotNil(t, originalLogger)

	newLogger := logger.New()
	logger.SetDefaultLogger(newLogger)

	assert.Equal(t, newLogger, logger.GetDefaultLogger())

	// Restore original logger
	logger.SetDefaultLogger(originalLogger)
}

func TestLogRetryAttempt(t *testing.T) {
	var errorBuf, infoBuf bytes.Buffer
	originalLogger := logger.GetDefaultLogger()
	defer logger.SetDefaultLogger(originalLogger)

	testLogger := logger.NewWithWriters(&errorBuf, &infoBuf)
	logger.SetDefaultLogger(testLogger)

	err := errors.New("test error")
	logger.LogRetryAttempt(2, 5, err, "test operation")

	output := errorBuf.String()
	assert.Contains(t, output, "WARN: Retry attempt 2/5 for test operation failed: test error")
}

func TestLogTimezoneWarning(t *testing.T) {
	var errorBuf, infoBuf bytes.Buffer
	originalLogger := logger.GetDefaultLogger()
	defer logger.SetDefaultLogger(originalLogger)

	testLogger := logger.NewWithWriters(&errorBuf, &infoBuf)
	logger.SetDefaultLogger(testLogger)

	logger.LogTimezoneWarning("timezone error", "UTC")

	output := errorBuf.String()
	assert.Contains(t, output, "WARN: timezone error, falling back to UTC")
}

func TestLogAPIError(t *testing.T) {
	var errorBuf, infoBuf bytes.Buffer
	originalLogger := logger.GetDefaultLogger()
	defer logger.SetDefaultLogger(originalLogger)

	testLogger := logger.NewWithWriters(&errorBuf, &infoBuf)
	logger.SetDefaultLogger(testLogger)

	err := errors.New("API error")
	logger.LogAPIError("search issues", 404, err)

	output := errorBuf.String()
	assert.Contains(t, output, "API operation 'search issues' failed with status 404: API error")
}

func TestLogConfigWarning(t *testing.T) {
	var errorBuf, infoBuf bytes.Buffer
	originalLogger := logger.GetDefaultLogger()
	defer logger.SetDefaultLogger(originalLogger)

	testLogger := logger.NewWithWriters(&errorBuf, &infoBuf)
	logger.SetDefaultLogger(testLogger)

	logger.LogConfigWarning("timeout", "30s")

	output := errorBuf.String()
	assert.Contains(t, output, "WARN: Configuration field 'timeout' not set, using default: 30s")
}

func TestLogRateLimitHit(t *testing.T) {
	var errorBuf, infoBuf bytes.Buffer
	originalLogger := logger.GetDefaultLogger()
	defer logger.SetDefaultLogger(originalLogger)

	testLogger := logger.NewWithWriters(&errorBuf, &infoBuf)
	logger.SetDefaultLogger(testLogger)

	logger.LogRateLimitHit("60 seconds")

	output := errorBuf.String()
	assert.Contains(t, output, "WARN: Rate limit hit, retrying after: 60 seconds")
}

func TestLogConnectionIssue(t *testing.T) {
	var errorBuf, infoBuf bytes.Buffer
	originalLogger := logger.GetDefaultLogger()
	defer logger.SetDefaultLogger(originalLogger)

	testLogger := logger.NewWithWriters(&errorBuf, &infoBuf)
	logger.SetDefaultLogger(testLogger)

	err := errors.New("connection timeout")
	logger.LogConnectionIssue("/rest/api/3/search", err)

	output := errorBuf.String()
	assert.Contains(t, output, "Connection issue with endpoint '/rest/api/3/search': connection timeout")
}

func TestLogDataProcessingError(t *testing.T) {
	var errorBuf, infoBuf bytes.Buffer
	originalLogger := logger.GetDefaultLogger()
	defer logger.SetDefaultLogger(originalLogger)

	testLogger := logger.NewWithWriters(&errorBuf, &infoBuf)
	logger.SetDefaultLogger(testLogger)

	err := errors.New("parsing failed")
	logger.LogDataProcessingError("worklog parsing", err)

	output := errorBuf.String()
	assert.Contains(t, output, "Data processing error at stage 'worklog parsing': parsing failed")
}

func TestLogNoDataFound(t *testing.T) {
	// We can't easily test this without redirecting stdout, so we'll test the format
	// This is more of an integration test pattern, but we can verify the function exists
	// and doesn't panic
	assert.NotPanics(t, func() {
		logger.LogNoDataFound("TEST", "2023-12-01")
	})
}

func TestLogSuccessfulOperation(t *testing.T) {
	var errorBuf, infoBuf bytes.Buffer
	originalLogger := logger.GetDefaultLogger()
	defer logger.SetDefaultLogger(originalLogger)

	testLogger := logger.NewWithWriters(&errorBuf, &infoBuf)
	logger.SetDefaultLogger(testLogger)

	logger.LogSuccessfulOperation("data retrieval")

	// Since debug is no-op, there should be no output
	assert.Empty(t, errorBuf.String(), "success logging should be debug level (no-op)")
	assert.Empty(t, infoBuf.String(), "success logging should be debug level (no-op)")
}

func TestLoggerContainsTimestamp(t *testing.T) {
	var errorBuf, infoBuf bytes.Buffer
	log := logger.NewWithWriters(&errorBuf, &infoBuf)

	log.Error("test message")

	output := errorBuf.String()

	// Check that output contains timestamp format (basic check)
	// The exact format depends on log.LstdFlags
	lines := strings.Split(strings.TrimSpace(output), "\n")
	assert.Len(t, lines, 1, "should have exactly one log line")

	// Should contain ERROR prefix and message
	assert.Contains(t, output, "ERROR:")
	assert.Contains(t, output, "test message")

	// Should contain some timestamp-like content (numbers and colons)
	assert.Regexp(t, `\d{4}/\d{2}/\d{2} \d{2}:\d{2}:\d{2}`, output)
}

func TestLoggerContainsFileInfo(t *testing.T) {
	var errorBuf, infoBuf bytes.Buffer
	log := logger.NewWithWriters(&errorBuf, &infoBuf)

	log.Error("test message")

	output := errorBuf.String()

	// Error logger should contain file info (log.Lshortfile)
	// Should contain filename and line number
	assert.Contains(t, output, "logger.go")
}

func TestInfoLoggerNoFileInfo(t *testing.T) {
	var errorBuf, infoBuf bytes.Buffer
	log := logger.NewWithWriters(&errorBuf, &infoBuf)

	log.Info("test message")

	output := infoBuf.String()

	// Info logger should NOT contain file info
	assert.NotContains(t, output, "logger_test.go")
	assert.Contains(t, output, "INFO:")
	assert.Contains(t, output, "test message")
}

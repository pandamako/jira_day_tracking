package logger

import (
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

// Logger represents a simple logger for the application
type Logger struct {
	errorLogger    *log.Logger
	infoLogger     *log.Logger
	debugEnabled   bool
	verboseEnabled bool
}

// New creates a new logger instance
func New() *Logger {
	return &Logger{
		errorLogger:    log.New(os.Stderr, "ERROR: ", log.LstdFlags|log.Lshortfile),
		infoLogger:     log.New(os.Stdout, "INFO: ", log.LstdFlags),
		debugEnabled:   isDebugEnabled(),
		verboseEnabled: isVerboseEnabled(),
	}
}

// NewWithWriters creates a logger with custom writers
func NewWithWriters(errorWriter, infoWriter io.Writer) *Logger {
	return &Logger{
		errorLogger:    log.New(errorWriter, "ERROR: ", log.LstdFlags|log.Lshortfile),
		infoLogger:     log.New(infoWriter, "INFO: ", log.LstdFlags),
		debugEnabled:   isDebugEnabled(),
		verboseEnabled: isVerboseEnabled(),
	}
}

// Error logs an error message to stderr
func (l *Logger) Error(format string, args ...interface{}) {
	l.errorLogger.Printf(format, args...)
}

// Errorf logs a formatted error message to stderr
func (l *Logger) Errorf(format string, args ...interface{}) {
	l.errorLogger.Printf(format, args...)
}

// ErrorWithCause logs an error with its cause
func (l *Logger) ErrorWithCause(message string, cause error) {
	if cause != nil {
		l.errorLogger.Printf("%s: %v", message, cause)
	} else {
		l.errorLogger.Printf("%s", message)
	}
}

// Info logs an info message to stdout (only used for important information)
func (l *Logger) Info(format string, args ...interface{}) {
	l.infoLogger.Printf(format, args...)
}

// Warn logs a warning message to stderr
func (l *Logger) Warn(format string, args ...interface{}) {
	// Use stderr for warnings as they are important
	l.errorLogger.Printf("WARN: "+format, args...)
}

// Debug logs debug information (enabled by JIRA_DEBUG=true environment variable)
func (l *Logger) Debug(format string, args ...interface{}) {
	if l.debugEnabled {
		l.infoLogger.Printf("DEBUG: "+format, args...)
	}
}

// Verbose logs verbose information (enabled by JIRA_VERBOSE=true environment variable)
func (l *Logger) Verbose(format string, args ...interface{}) {
	if l.verboseEnabled {
		l.infoLogger.Printf("VERBOSE: "+format, args...)
	}
}

// Fatal logs an error and exits the program
func (l *Logger) Fatal(format string, args ...interface{}) {
	l.errorLogger.Printf(format, args...)
	os.Exit(1)
}

// Default logger instance
var defaultLogger = New()

// Global logging functions using the default logger

// Error logs an error message using the default logger
func Error(format string, args ...interface{}) {
	defaultLogger.Error(format, args...)
}

// Errorf logs a formatted error message using the default logger
func Errorf(format string, args ...interface{}) {
	defaultLogger.Errorf(format, args...)
}

// ErrorWithCause logs an error with its cause using the default logger
func ErrorWithCause(message string, cause error) {
	defaultLogger.ErrorWithCause(message, cause)
}

// Info logs an info message using the default logger
func Info(format string, args ...interface{}) {
	defaultLogger.Info(format, args...)
}

// Warn logs a warning message using the default logger
func Warn(format string, args ...interface{}) {
	defaultLogger.Warn(format, args...)
}

// Debug logs debug information using the default logger
func Debug(format string, args ...interface{}) {
	defaultLogger.Debug(format, args...)
}

// Verbose logs verbose information using the default logger
func Verbose(format string, args ...interface{}) {
	defaultLogger.Verbose(format, args...)
}

// isDebugEnabled checks environment variables for debug mode
func isDebugEnabled() bool {
	debug := os.Getenv("JIRA_DEBUG")
	return strings.ToLower(debug) == "true" || debug == "1"
}

// isVerboseEnabled checks environment variables for verbose mode
func isVerboseEnabled() bool {
	verbose := os.Getenv("JIRA_VERBOSE")
	return strings.ToLower(verbose) == "true" || verbose == "1"
}

// EnableDebug enables debug logging
func EnableDebug() {
	defaultLogger.debugEnabled = true
}

// DisableDebug disables debug logging
func DisableDebug() {
	defaultLogger.debugEnabled = false
}

// EnableVerbose enables verbose logging
func EnableVerbose() {
	defaultLogger.verboseEnabled = true
}

// DisableVerbose disables verbose logging
func DisableVerbose() {
	defaultLogger.verboseEnabled = false
}

// Fatal logs an error and exits using the default logger
func Fatal(format string, args ...interface{}) {
	defaultLogger.Fatal(format, args...)
}

// SetDefaultLogger sets a new default logger
func SetDefaultLogger(logger *Logger) {
	defaultLogger = logger
}

// GetDefaultLogger returns the current default logger
func GetDefaultLogger() *Logger {
	return defaultLogger
}

// Helper functions for common logging patterns

// LogRetryAttempt logs retry attempts with context
func LogRetryAttempt(attempt int, maxAttempts int, err error, operation string) {
	Warn("Retry attempt %d/%d for %s failed: %v", attempt, maxAttempts, operation, err)
}

// LogTimezoneWarning logs timezone-related warnings
func LogTimezoneWarning(message string, fallback string) {
	Warn("%s, falling back to %s", message, fallback)
}

// LogAPIError logs API-related errors with HTTP status
func LogAPIError(operation string, status int, err error) {
	Error("API operation '%s' failed with status %d: %v", operation, status, err)
}

// LogConfigWarning logs configuration warnings
func LogConfigWarning(field string, defaultValue string) {
	Warn("Configuration field '%s' not set, using default: %s", field, defaultValue)
}

// LogRateLimitHit logs when rate limits are encountered
func LogRateLimitHit(retryAfter string) {
	Warn("Rate limit hit, retrying after: %s", retryAfter)
}

// LogConnectionIssue logs connection-related problems
func LogConnectionIssue(endpoint string, err error) {
	Error("Connection issue with endpoint '%s': %v", endpoint, err)
}

// LogDataProcessingError logs data processing errors
func LogDataProcessingError(stage string, err error) {
	Error("Data processing error at stage '%s': %v", stage, err)
}

// LogNoDataFound logs when no data is found (info level as it's not an error)
func LogNoDataFound(project string, date string) {
	// This is logged as info because it's not an error condition
	fmt.Printf("No time logged for project '%s' on %s\n", project, date)
}

// LogSuccessfulOperation logs successful operations (minimal logging)
func LogSuccessfulOperation(operation string) {
	// Only log success for important operations
	Debug("Successfully completed: %s", operation)
}

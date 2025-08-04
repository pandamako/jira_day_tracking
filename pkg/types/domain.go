package types

import (
	"fmt"
	"time"
)

// UserTimeEntry represents time tracking data for a single user
type UserTimeEntry struct {
	UserEmail    string `json:"userEmail"`
	UserName     string `json:"userName"`
	TotalTime    string `json:"totalTime"`
	TotalSeconds int    `json:"totalSeconds"`
}

// IssueTimeEntry represents time spent on a specific issue
type IssueTimeEntry struct {
	IssueKey     string `json:"issueKey"`
	IssueSummary string `json:"issueSummary"`
	TotalTime    string `json:"totalTime"`
	TotalSeconds int    `json:"totalSeconds"`
}

// DetailedUserEntry represents detailed time tracking data for a user with issue breakdown
type DetailedUserEntry struct {
	UserEmail    string           `json:"userEmail"`
	UserName     string           `json:"userName"`
	TotalTime    string           `json:"totalTime"`
	TotalSeconds int              `json:"totalSeconds"`
	Issues       []IssueTimeEntry `json:"issues"`
}

// TimeTrackingSummary represents summary time tracking data without issue breakdown
type TimeTrackingSummary struct {
	Project      string          `json:"project"`
	Date         string          `json:"date"`
	Timezone     string          `json:"timezone"`
	TotalTime    string          `json:"totalTime"`
	TotalSeconds int             `json:"totalSeconds"`
	Users        []UserTimeEntry `json:"users"`
	NoDataFound  bool            `json:"noDataFound"`
}

// DetailedTimeTracking represents detailed time tracking data with issue breakdown
type DetailedTimeTracking struct {
	Project      string              `json:"project"`
	Date         string              `json:"date"`
	Timezone     string              `json:"timezone"`
	TotalTime    string              `json:"totalTime"`
	TotalSeconds int                 `json:"totalSeconds"`
	Users        []DetailedUserEntry `json:"users"`
	NoDataFound  bool                `json:"noDataFound"`
}

// IssueTime represents time spent on a specific issue (legacy)
type IssueTime struct {
	Key     string `json:"key"`
	Summary string `json:"summary"`
	Time    string `json:"time"`
	Seconds int    `json:"seconds"`
}

// UserStatistics represents statistics for a user (alias for UserTimeEntry)
type UserStatistics = UserTimeEntry

// IssueStatistics represents statistics for an issue (alias for IssueTimeEntry)
type IssueStatistics = IssueTimeEntry

// ProjectSummary represents the complete time tracking summary for a project (legacy)
type ProjectSummary struct {
	Project      string          `json:"project"`
	Date         string          `json:"date"`
	Users        []UserTimeEntry `json:"users"`
	TotalTime    string          `json:"totalTime"`
	TotalSeconds int             `json:"totalSeconds"`
	TotalIssues  int             `json:"totalIssues"`
}

// Config represents application configuration
type Config struct {
	// Jira settings
	BaseURL  string `json:"baseUrl"`
	APIKey   string `json:"apiKey"`
	Email    string `json:"email"`
	Project  string `json:"project"`
	Date     string `json:"date"`
	Timezone string `json:"timezone,omitempty"`

	// Output settings
	Format   string `json:"format"`
	Detailed bool   `json:"detailed"`

	// HTTP settings
	Timeout      time.Duration `json:"timeout"`
	RetryCount   int           `json:"retryCount"`
	MaxRetryWait time.Duration `json:"maxRetryWait"`
}

// OutputFormat represents supported output formats
type OutputFormat string

const (
	OutputFormatTable OutputFormat = "table"
	OutputFormatJSON  OutputFormat = "json"
)

// ValidateOutputFormat checks if the format is supported
func (f OutputFormat) IsValid() bool {
	switch f {
	case OutputFormatTable, OutputFormatJSON:
		return true
	default:
		return false
	}
}

// String returns string representation of OutputFormat
func (f OutputFormat) String() string {
	return string(f)
}

// FormatTime formats seconds into human-readable time format (e.g., "8h 30m")
func FormatTime(seconds int) string {
	if seconds <= 0 {
		return "0m"
	}

	hours := seconds / 3600
	minutes := (seconds % 3600) / 60

	if hours > 0 && minutes > 0 {
		return fmt.Sprintf("%dh %dm", hours, minutes)
	} else if hours > 0 {
		return fmt.Sprintf("%dh", hours)
	} else {
		return fmt.Sprintf("%dm", minutes)
	}
}

// ParseTimeToSeconds converts human-readable time format to seconds
// Supports formats like "8h 30m", "2h", "45m"
func ParseTimeToSeconds(timeStr string) (int, error) {
	if timeStr == "" {
		return 0, fmt.Errorf("empty time string")
	}

	var totalSeconds int
	var hours, minutes int

	// Try to parse "8h 30m" format first
	if n, _ := fmt.Sscanf(timeStr, "%dh %dm", &hours, &minutes); n == 2 &&
		fmt.Sprintf("%dh %dm", hours, minutes) == timeStr {
		if hours < 0 || minutes < 0 {
			return 0, fmt.Errorf("negative time not allowed: %s", timeStr)
		}
		totalSeconds = hours*3600 + minutes*60
	} else if n, _ := fmt.Sscanf(timeStr, "%dh", &hours); n == 1 &&
		fmt.Sprintf("%dh", hours) == timeStr {
		if hours < 0 {
			return 0, fmt.Errorf("negative time not allowed: %s", timeStr)
		}
		totalSeconds = hours * 3600
	} else if n, _ := fmt.Sscanf(timeStr, "%dm", &minutes); n == 1 &&
		fmt.Sprintf("%dm", minutes) == timeStr {
		if minutes < 0 {
			return 0, fmt.Errorf("negative time not allowed: %s", timeStr)
		}
		totalSeconds = minutes * 60
	} else {
		return 0, fmt.Errorf("invalid time format: %s", timeStr)
	}

	return totalSeconds, nil
}

// ValidateDate checks if the date string is in YYYY-MM-DD format
func ValidateDate(dateStr string) error {
	if dateStr == "" {
		return fmt.Errorf("date cannot be empty")
	}

	_, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return fmt.Errorf("invalid date format, expected YYYY-MM-DD: %s", dateStr)
	}

	return nil
}

// ValidateEmail performs basic email validation
func ValidateEmail(email string) error {
	if email == "" {
		return fmt.Errorf("email cannot be empty")
	}

	// Basic email format check
	atIndex := indexOf(email, "@")
	if atIndex <= 0 || atIndex >= len(email)-1 {
		return fmt.Errorf("invalid email format: %s", email)
	}

	// Check for dot after @
	domainPart := email[atIndex+1:]
	if len(domainPart) < 3 || !contains(domainPart, ".") {
		return fmt.Errorf("invalid email format: %s", email)
	}

	return nil
}

// ValidateProjectKey checks if project key is valid
func ValidateProjectKey(projectKey string) error {
	if projectKey == "" {
		return fmt.Errorf("project key cannot be empty")
	}

	// Project keys are typically uppercase letters and numbers
	if len(projectKey) < 2 || len(projectKey) > 20 {
		return fmt.Errorf("project key must be between 2 and 20 characters: %s", projectKey)
	}

	return nil
}

// ValidateBaseURL checks if the base URL is valid
func ValidateBaseURL(baseURL string) error {
	if baseURL == "" {
		return fmt.Errorf("base URL cannot be empty")
	}

	if !hasPrefix(baseURL, "https://") && !hasPrefix(baseURL, "http://") {
		return fmt.Errorf("base URL must start with http:// or https://: %s", baseURL)
	}

	if !contains(baseURL, "atlassian.net") {
		return fmt.Errorf("base URL must contain 'atlassian.net' for Jira Cloud: %s", baseURL)
	}

	return nil
}

// Helper functions for string operations (avoiding external dependencies)
func contains(s, substr string) bool {
	return len(s) >= len(substr) && indexOf(s, substr) >= 0
}

func hasPrefix(s, prefix string) bool {
	return len(s) >= len(prefix) && s[:len(prefix)] == prefix
}

func indexOf(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

// Error types for better error handling
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error in field '%s': %s", e.Field, e.Message)
}

// NewValidationError creates a new validation error
func NewValidationError(field, message string) *ValidationError {
	return &ValidationError{
		Field:   field,
		Message: message,
	}
}

// SortOrder represents sorting options
type SortOrder string

const (
	SortByEmail    SortOrder = "email"
	SortByName     SortOrder = "name"
	SortByTime     SortOrder = "time"
	SortByTimeDesc SortOrder = "time_desc"
)

// IsValid checks if sort order is supported
func (s SortOrder) IsValid() bool {
	switch s {
	case SortByEmail, SortByName, SortByTime, SortByTimeDesc:
		return true
	default:
		return false
	}
}

// String returns string representation of SortOrder
func (s SortOrder) String() string {
	return string(s)
}

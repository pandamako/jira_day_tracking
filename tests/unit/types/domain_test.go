package types

import (
	"testing"

	"github.com/artembykov/jira_day_tracking/pkg/types"
)

func TestFormatTime(t *testing.T) {
	tests := []struct {
		name     string
		seconds  int
		expected string
	}{
		{
			name:     "zero seconds",
			seconds:  0,
			expected: "0m",
		},
		{
			name:     "negative seconds",
			seconds:  -100,
			expected: "0m",
		},
		{
			name:     "only minutes",
			seconds:  1800, // 30 minutes
			expected: "30m",
		},
		{
			name:     "only hours",
			seconds:  7200, // 2 hours
			expected: "2h",
		},
		{
			name:     "hours and minutes",
			seconds:  30600, // 8h 30m
			expected: "8h 30m",
		},
		{
			name:     "full day",
			seconds:  86400, // 24 hours
			expected: "24h",
		},
		{
			name:     "more than day",
			seconds:  90000, // 25h
			expected: "25h",
		},
		{
			name:     "1 minute",
			seconds:  60,
			expected: "1m",
		},
		{
			name:     "59 minutes",
			seconds:  3540,
			expected: "59m",
		},
		{
			name:     "1 hour 1 minute",
			seconds:  3660,
			expected: "1h 1m",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := types.FormatTime(tt.seconds)
			if result != tt.expected {
				t.Errorf("FormatTime(%d) = %s, want %s", tt.seconds, result, tt.expected)
			}
		})
	}
}

func TestParseTimeToSeconds(t *testing.T) {
	tests := []struct {
		name        string
		timeStr     string
		expected    int
		expectError bool
	}{
		{
			name:     "hours and minutes",
			timeStr:  "8h 30m",
			expected: 30600,
		},
		{
			name:     "only hours",
			timeStr:  "2h",
			expected: 7200,
		},
		{
			name:     "only minutes",
			timeStr:  "45m",
			expected: 2700,
		},
		{
			name:     "zero hours",
			timeStr:  "0h",
			expected: 0,
		},
		{
			name:     "zero minutes",
			timeStr:  "0m",
			expected: 0,
		},
		{
			name:        "empty string",
			timeStr:     "",
			expectError: true,
		},
		{
			name:        "invalid format",
			timeStr:     "invalid",
			expectError: true,
		},
		{
			name:        "negative hours",
			timeStr:     "-2h",
			expectError: true,
		},
		{
			name:        "negative minutes",
			timeStr:     "-30m",
			expectError: true,
		},
		{
			name:        "mixed format",
			timeStr:     "2h30m",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := types.ParseTimeToSeconds(tt.timeStr)

			if tt.expectError {
				if err == nil {
					t.Errorf("ParseTimeToSeconds(%s) expected error, but got none", tt.timeStr)
				}
				return
			}

			if err != nil {
				t.Errorf("ParseTimeToSeconds(%s) unexpected error: %v", tt.timeStr, err)
				return
			}

			if result != tt.expected {
				t.Errorf("ParseTimeToSeconds(%s) = %d, want %d", tt.timeStr, result, tt.expected)
			}
		})
	}
}

func TestValidateDate(t *testing.T) {
	tests := []struct {
		name        string
		date        string
		expectError bool
	}{
		{
			name: "valid date",
			date: "2023-12-01",
		},
		{
			name: "valid leap year date",
			date: "2024-02-29",
		},
		{
			name: "valid date start of year",
			date: "2023-01-01",
		},
		{
			name: "valid date end of year",
			date: "2023-12-31",
		},
		{
			name:        "empty date",
			date:        "",
			expectError: true,
		},
		{
			name:        "invalid format - missing day",
			date:        "2023-12",
			expectError: true,
		},
		{
			name:        "invalid format - extra characters",
			date:        "2023-12-01 10:30",
			expectError: true,
		},
		{
			name:        "invalid month",
			date:        "2023-13-01",
			expectError: true,
		},
		{
			name:        "invalid day",
			date:        "2023-12-32",
			expectError: true,
		},
		{
			name:        "invalid leap year",
			date:        "2023-02-29",
			expectError: true,
		},
		{
			name:        "wrong format",
			date:        "01-12-2023",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := types.ValidateDate(tt.date)

			if tt.expectError {
				if err == nil {
					t.Errorf("ValidateDate(%s) expected error, but got none", tt.date)
				}
			} else {
				if err != nil {
					t.Errorf("ValidateDate(%s) unexpected error: %v", tt.date, err)
				}
			}
		})
	}
}

func TestValidateEmail(t *testing.T) {
	tests := []struct {
		name        string
		email       string
		expectError bool
	}{
		{
			name:  "valid email",
			email: "user@company.com",
		},
		{
			name:  "valid email with subdomain",
			email: "user@mail.company.com",
		},
		{
			name:  "valid email with numbers",
			email: "user123@company.com",
		},
		{
			name:  "valid email with dots",
			email: "first.last@company.com",
		},
		{
			name:        "empty email",
			email:       "",
			expectError: true,
		},
		{
			name:        "no @ symbol",
			email:       "usercompany.com",
			expectError: true,
		},
		{
			name:        "no domain",
			email:       "user@",
			expectError: true,
		},
		{
			name:        "no user part",
			email:       "@company.com",
			expectError: true,
		},
		{
			name:        "no dot in domain",
			email:       "user@company",
			expectError: true,
		},
		{
			name:        "too short",
			email:       "a@b",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := types.ValidateEmail(tt.email)

			if tt.expectError {
				if err == nil {
					t.Errorf("ValidateEmail(%s) expected error, but got none", tt.email)
				}
			} else {
				if err != nil {
					t.Errorf("ValidateEmail(%s) unexpected error: %v", tt.email, err)
				}
			}
		})
	}
}

func TestValidateProjectKey(t *testing.T) {
	tests := []struct {
		name        string
		projectKey  string
		expectError bool
	}{
		{
			name:       "valid project key",
			projectKey: "BACKEND",
		},
		{
			name:       "valid short key",
			projectKey: "BE",
		},
		{
			name:       "valid key with numbers",
			projectKey: "PROJ123",
		},
		{
			name:       "valid long key",
			projectKey: "VERYLONGPROJECTNAME1",
		},
		{
			name:        "empty project key",
			projectKey:  "",
			expectError: true,
		},
		{
			name:        "too short",
			projectKey:  "A",
			expectError: true,
		},
		{
			name:        "too long",
			projectKey:  "VERYLONGPROJECTNAMETHATEXCEEDSLIMIT",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := types.ValidateProjectKey(tt.projectKey)

			if tt.expectError {
				if err == nil {
					t.Errorf("ValidateProjectKey(%s) expected error, but got none", tt.projectKey)
				}
			} else {
				if err != nil {
					t.Errorf("ValidateProjectKey(%s) unexpected error: %v", tt.projectKey, err)
				}
			}
		})
	}
}

func TestValidateBaseURL(t *testing.T) {
	tests := []struct {
		name        string
		baseURL     string
		expectError bool
	}{
		{
			name:    "valid https URL",
			baseURL: "https://company.atlassian.net",
		},
		{
			name:    "valid http URL",
			baseURL: "http://company.atlassian.net",
		},
		{
			name:    "valid URL with path",
			baseURL: "https://company.atlassian.net/",
		},
		{
			name:        "empty URL",
			baseURL:     "",
			expectError: true,
		},
		{
			name:        "no protocol",
			baseURL:     "company.atlassian.net",
			expectError: true,
		},
		{
			name:        "wrong protocol",
			baseURL:     "ftp://company.atlassian.net",
			expectError: true,
		},
		{
			name:        "not atlassian domain",
			baseURL:     "https://company.com",
			expectError: true,
		},
		{
			name:        "invalid domain",
			baseURL:     "https://company.jira.com",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := types.ValidateBaseURL(tt.baseURL)

			if tt.expectError {
				if err == nil {
					t.Errorf("ValidateBaseURL(%s) expected error, but got none", tt.baseURL)
				}
			} else {
				if err != nil {
					t.Errorf("ValidateBaseURL(%s) unexpected error: %v", tt.baseURL, err)
				}
			}
		})
	}
}

func TestOutputFormat(t *testing.T) {
	tests := []struct {
		name     string
		format   types.OutputFormat
		isValid  bool
		expected string
	}{
		{
			name:     "table format",
			format:   types.OutputFormatTable,
			isValid:  true,
			expected: "table",
		},
		{
			name:     "json format",
			format:   types.OutputFormatJSON,
			isValid:  true,
			expected: "json",
		},
		{
			name:     "invalid format",
			format:   types.OutputFormat("invalid"),
			isValid:  false,
			expected: "invalid",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.format.IsValid() != tt.isValid {
				t.Errorf("OutputFormat(%s).IsValid() = %v, want %v", tt.format, tt.format.IsValid(), tt.isValid)
			}

			if tt.format.String() != tt.expected {
				t.Errorf("OutputFormat(%s).String() = %s, want %s", tt.format, tt.format.String(), tt.expected)
			}
		})
	}
}

func TestSortOrder(t *testing.T) {
	tests := []struct {
		name     string
		order    types.SortOrder
		isValid  bool
		expected string
	}{
		{
			name:     "sort by email",
			order:    types.SortByEmail,
			isValid:  true,
			expected: "email",
		},
		{
			name:     "sort by name",
			order:    types.SortByName,
			isValid:  true,
			expected: "name",
		},
		{
			name:     "sort by time",
			order:    types.SortByTime,
			isValid:  true,
			expected: "time",
		},
		{
			name:     "sort by time desc",
			order:    types.SortByTimeDesc,
			isValid:  true,
			expected: "time_desc",
		},
		{
			name:     "invalid order",
			order:    types.SortOrder("invalid"),
			isValid:  false,
			expected: "invalid",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.order.IsValid() != tt.isValid {
				t.Errorf("SortOrder(%s).IsValid() = %v, want %v", tt.order, tt.order.IsValid(), tt.isValid)
			}

			if tt.order.String() != tt.expected {
				t.Errorf("SortOrder(%s).String() = %s, want %s", tt.order, tt.order.String(), tt.expected)
			}
		})
	}
}

func TestValidationError(t *testing.T) {
	field := "email"
	message := "invalid format"

	err := types.NewValidationError(field, message)

	if err.Field != field {
		t.Errorf("ValidationError.Field = %s, want %s", err.Field, field)
	}

	if err.Message != message {
		t.Errorf("ValidationError.Message = %s, want %s", err.Message, message)
	}

	expectedErrorMsg := "validation error in field 'email': invalid format"
	if err.Error() != expectedErrorMsg {
		t.Errorf("ValidationError.Error() = %s, want %s", err.Error(), expectedErrorMsg)
	}
}

// Benchmark tests for performance-critical functions
func BenchmarkFormatTime(b *testing.B) {
	for i := 0; i < b.N; i++ {
		types.FormatTime(30600) // 8h 30m
	}
}

func BenchmarkParseTimeToSeconds(b *testing.B) {
	for i := 0; i < b.N; i++ {
		types.ParseTimeToSeconds("8h 30m")
	}
}

func BenchmarkValidateDate(b *testing.B) {
	for i := 0; i < b.N; i++ {
		types.ValidateDate("2023-12-01")
	}
}

func BenchmarkValidateEmail(b *testing.B) {
	for i := 0; i < b.N; i++ {
		types.ValidateEmail("user@company.com")
	}
}

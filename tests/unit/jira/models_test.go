package jira

import (
	"testing"
	"time"

	"github.com/artembykov/jira_day_tracking/internal/jira"
)

func TestNewTimezoneHandler(t *testing.T) {
	tests := []struct {
		name        string
		timezone    string
		expectUTC   bool
		expectError bool
	}{
		{
			name:      "valid timezone UTC",
			timezone:  "UTC",
			expectUTC: false,
		},
		{
			name:      "valid timezone Europe/Moscow",
			timezone:  "Europe/Moscow",
			expectUTC: false,
		},
		{
			name:      "valid timezone America/New_York",
			timezone:  "America/New_York",
			expectUTC: false,
		},
		{
			name:      "empty timezone defaults to UTC",
			timezone:  "",
			expectUTC: false,
		},
		{
			name:      "invalid timezone falls back to UTC",
			timezone:  "Invalid/Timezone",
			expectUTC: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler, err := jira.NewTimezoneHandler(tt.timezone)

			if err != nil {
				t.Errorf("NewTimezoneHandler(%s) unexpected error: %v", tt.timezone, err)
				return
			}

			if handler == nil {
				t.Errorf("NewTimezoneHandler(%s) returned nil handler", tt.timezone)
				return
			}

			if handler.IsFallbackUTC() != tt.expectUTC {
				t.Errorf("NewTimezoneHandler(%s).IsFallbackUTC() = %v, want %v",
					tt.timezone, handler.IsFallbackUTC(), tt.expectUTC)
			}
		})
	}
}

func TestTimezoneHandler_GetDayBounds(t *testing.T) {
	tests := []struct {
		name        string
		timezone    string
		date        string
		expectError bool
	}{
		{
			name:     "valid date in UTC",
			timezone: "UTC",
			date:     "2023-12-01",
		},
		{
			name:     "valid date in Moscow",
			timezone: "Europe/Moscow",
			date:     "2023-12-01",
		},
		{
			name:     "valid date in New York",
			timezone: "America/New_York",
			date:     "2023-06-15",
		},
		{
			name:        "invalid date format",
			timezone:    "UTC",
			date:        "2023/12/01",
			expectError: true,
		},
		{
			name:        "empty date",
			timezone:    "UTC",
			date:        "",
			expectError: true,
		},
		{
			name:        "invalid date",
			timezone:    "UTC",
			date:        "2023-13-01",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler, err := jira.NewTimezoneHandler(tt.timezone)
			if err != nil {
				t.Fatalf("Failed to create timezone handler: %v", err)
			}

			start, end, err := handler.GetDayBounds(tt.date)

			if tt.expectError {
				if err == nil {
					t.Errorf("GetDayBounds(%s) expected error, but got none", tt.date)
				}
				return
			}

			if err != nil {
				t.Errorf("GetDayBounds(%s) unexpected error: %v", tt.date, err)
				return
			}

			// Verify that end is after start
			if !end.After(start) {
				t.Errorf("GetDayBounds(%s) end time %v should be after start time %v",
					tt.date, end, start)
			}

			// Verify that the difference is approximately 24 hours
			duration := end.Sub(start)
			expectedDuration := 24*time.Hour - time.Second // 23:59:59
			if duration != expectedDuration {
				t.Errorf("GetDayBounds(%s) duration = %v, want %v",
					tt.date, duration, expectedDuration)
			}
		})
	}
}

func TestTimezoneHandler_IsWorklogInDay(t *testing.T) {
	handler, err := jira.NewTimezoneHandler("UTC")
	if err != nil {
		t.Fatalf("Failed to create timezone handler: %v", err)
	}

	// Test date: 2023-12-01
	testDate := "2023-12-01"

	tests := []struct {
		name        string
		worklogTime time.Time
		expected    bool
		expectError bool
	}{
		{
			name:        "worklog at start of day",
			worklogTime: time.Date(2023, 12, 1, 0, 0, 0, 0, time.UTC),
			expected:    true,
		},
		{
			name:        "worklog at end of day",
			worklogTime: time.Date(2023, 12, 1, 23, 59, 59, 0, time.UTC),
			expected:    true,
		},
		{
			name:        "worklog in middle of day",
			worklogTime: time.Date(2023, 12, 1, 12, 30, 0, 0, time.UTC),
			expected:    true,
		},
		{
			name:        "worklog before day",
			worklogTime: time.Date(2023, 11, 30, 23, 59, 59, 0, time.UTC),
			expected:    false,
		},
		{
			name:        "worklog after day",
			worklogTime: time.Date(2023, 12, 2, 0, 0, 1, 0, time.UTC),
			expected:    false,
		},
		{
			name:        "worklog exactly at midnight next day",
			worklogTime: time.Date(2023, 12, 2, 0, 0, 0, 0, time.UTC),
			expected:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := handler.IsWorklogInDay(tt.worklogTime, testDate)

			if tt.expectError {
				if err == nil {
					t.Errorf("IsWorklogInDay() expected error, but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("IsWorklogInDay() unexpected error: %v", err)
				return
			}

			if result != tt.expected {
				t.Errorf("IsWorklogInDay(%v, %s) = %v, want %v",
					tt.worklogTime, testDate, result, tt.expected)
			}
		})
	}
}

func TestTimezoneHandler_FormatForJQL(t *testing.T) {
	handler, err := jira.NewTimezoneHandler("Europe/Moscow")
	if err != nil {
		t.Fatalf("Failed to create timezone handler: %v", err)
	}

	testTime := time.Date(2023, 12, 1, 15, 30, 0, 0, time.UTC)
	result := handler.FormatForJQL(testTime)

	expected := "2023-12-01 15:30"
	if result != expected {
		t.Errorf("FormatForJQL(%v) = %s, want %s", testTime, result, expected)
	}
}

func TestDefaultRetryConfig(t *testing.T) {
	config := jira.DefaultRetryConfig()

	if config.MaxAttempts != 5 {
		t.Errorf("DefaultRetryConfig().MaxAttempts = %d, want 5", config.MaxAttempts)
	}

	if config.BaseDelay != time.Second {
		t.Errorf("DefaultRetryConfig().BaseDelay = %v, want %v", config.BaseDelay, time.Second)
	}

	if config.MaxDelay != 16*time.Second {
		t.Errorf("DefaultRetryConfig().MaxDelay = %v, want %v", config.MaxDelay, 16*time.Second)
	}
}

func TestRetryConfig_CalculateBackoffDelay(t *testing.T) {
	config := jira.DefaultRetryConfig()

	tests := []struct {
		name     string
		attempt  int
		expected time.Duration
	}{
		{
			name:     "attempt 0",
			attempt:  0,
			expected: 1 * time.Second,
		},
		{
			name:     "attempt 1",
			attempt:  1,
			expected: 1 * time.Second,
		},
		{
			name:     "attempt 2",
			attempt:  2,
			expected: 2 * time.Second,
		},
		{
			name:     "attempt 3",
			attempt:  3,
			expected: 4 * time.Second,
		},
		{
			name:     "attempt 4",
			attempt:  4,
			expected: 8 * time.Second,
		},
		{
			name:     "attempt 5",
			attempt:  5,
			expected: 16 * time.Second,
		},
		{
			name:     "attempt 6 - capped at max",
			attempt:  6,
			expected: 16 * time.Second,
		},
		{
			name:     "attempt 10 - capped at max",
			attempt:  10,
			expected: 16 * time.Second,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := config.CalculateBackoffDelay(tt.attempt)
			if result != tt.expected {
				t.Errorf("CalculateBackoffDelay(%d) = %v, want %v",
					tt.attempt, result, tt.expected)
			}
		})
	}
}

func TestTimezoneHandler_GetTimezone(t *testing.T) {
	tests := []struct {
		name     string
		timezone string
		expected string
	}{
		{
			name:     "UTC timezone",
			timezone: "UTC",
			expected: "UTC",
		},
		{
			name:     "Europe/Moscow timezone",
			timezone: "Europe/Moscow",
			expected: "Europe/Moscow",
		},
		{
			name:     "America/New_York timezone",
			timezone: "America/New_York",
			expected: "America/New_York",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler, err := jira.NewTimezoneHandler(tt.timezone)
			if err != nil {
				t.Fatalf("Failed to create timezone handler: %v", err)
			}

			result := handler.GetTimezone()
			if result != tt.expected {
				t.Errorf("GetTimezone() = %s, want %s", result, tt.expected)
			}
		})
	}
}

// Test with different timezones to ensure correct day boundary calculation
func TestTimezoneHandler_DifferentTimezones(t *testing.T) {
	testDate := "2023-12-01"

	tests := []struct {
		name     string
		timezone string
		// Expected start time in UTC
		expectedStartUTC string
		// Expected end time in UTC
		expectedEndUTC string
	}{
		{
			name:             "UTC timezone",
			timezone:         "UTC",
			expectedStartUTC: "2023-12-01T00:00:00Z",
			expectedEndUTC:   "2023-12-01T23:59:59Z",
		},
		{
			name:             "Europe/Moscow timezone (+3)",
			timezone:         "Europe/Moscow",
			expectedStartUTC: "2023-11-30T21:00:00Z", // 00:00 Moscow = 21:00 UTC prev day
			expectedEndUTC:   "2023-12-01T20:59:59Z", // 23:59 Moscow = 20:59 UTC next day
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler, err := jira.NewTimezoneHandler(tt.timezone)
			if err != nil {
				t.Fatalf("Failed to create timezone handler: %v", err)
			}

			start, end, err := handler.GetDayBounds(testDate)
			if err != nil {
				t.Fatalf("GetDayBounds failed: %v", err)
			}

			startUTC := start.UTC().Format(time.RFC3339)
			endUTC := end.UTC().Format(time.RFC3339)

			if startUTC != tt.expectedStartUTC {
				t.Errorf("Start time in UTC = %s, want %s", startUTC, tt.expectedStartUTC)
			}

			if endUTC != tt.expectedEndUTC {
				t.Errorf("End time in UTC = %s, want %s", endUTC, tt.expectedEndUTC)
			}
		})
	}
}

// Benchmark tests for performance-critical functions
func BenchmarkTimezoneHandler_GetDayBounds(b *testing.B) {
	handler, _ := jira.NewTimezoneHandler("Europe/Moscow")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		handler.GetDayBounds("2023-12-01")
	}
}

func BenchmarkTimezoneHandler_IsWorklogInDay(b *testing.B) {
	handler, _ := jira.NewTimezoneHandler("UTC")
	worklogTime := time.Date(2023, 12, 1, 12, 30, 0, 0, time.UTC)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		handler.IsWorklogInDay(worklogTime, "2023-12-01")
	}
}

func BenchmarkRetryConfig_CalculateBackoffDelay(b *testing.B) {
	config := jira.DefaultRetryConfig()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		config.CalculateBackoffDelay(3)
	}
}

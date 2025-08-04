package formatter

import (
	"testing"

	"github.com/artembykov/jira_day_tracking/pkg/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewTableFormatter(t *testing.T) {
	tests := []struct {
		name     string
		options  *FormatterOptions
		expected *FormatterOptions
	}{
		{
			name:     "with nil options",
			options:  nil,
			expected: DefaultFormatterOptions(),
		},
		{
			name: "with custom options",
			options: &FormatterOptions{
				PrettyPrint:    false,
				ShowEmptyUsers: true,
				MaxTableWidth:  100,
				ColorOutput:    true,
			},
			expected: &FormatterOptions{
				PrettyPrint:    false,
				ShowEmptyUsers: true,
				MaxTableWidth:  100,
				ColorOutput:    true,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			formatter := NewTableFormatter(tt.options)
			assert.NotNil(t, formatter)
			assert.Equal(t, tt.expected, formatter.options)
		})
	}
}

func TestTableFormatter_FormatSummary(t *testing.T) {
	formatter := NewTableFormatter(nil)

	tests := []struct {
		name        string
		summary     *types.TimeTrackingSummary
		expectError bool
		contains    []string
		notContains []string
	}{
		{
			name:        "nil summary",
			summary:     nil,
			expectError: true,
		},
		{
			name: "no data found",
			summary: &types.TimeTrackingSummary{
				Project:     "TEST",
				Date:        "2023-12-01",
				Timezone:    "UTC",
				TotalTime:   "0m",
				NoDataFound: true,
				Users:       []types.UserTimeEntry{},
			},
			expectError: false,
			contains:    []string{"No time tracking data found", "TEST", "2023-12-01"},
		},
		{
			name: "empty users list",
			summary: &types.TimeTrackingSummary{
				Project:   "TEST",
				Date:      "2023-12-01",
				Timezone:  "UTC",
				TotalTime: "0m",
				Users:     []types.UserTimeEntry{},
			},
			expectError: false,
			contains:    []string{"No time tracking data found", "TEST", "2023-12-01"},
		},
		{
			name: "single user",
			summary: &types.TimeTrackingSummary{
				Project:   "TEST",
				Date:      "2023-12-01",
				Timezone:  "UTC",
				TotalTime: "4h 30m",
				Users: []types.UserTimeEntry{
					{
						UserEmail:    "john.doe@example.com",
						UserName:     "John Doe",
						TotalTime:    "4h 30m",
						TotalSeconds: 16200,
					},
				},
			},
			expectError: false,
			contains: []string{
				"TEST", "2023-12-01", "UTC", "4h 30m",
				"john.doe@example.com", "John Doe",
				"User Email", "User Name", "Total Time",
				"TOTAL",
			},
		},
		{
			name: "multiple users sorted by email",
			summary: &types.TimeTrackingSummary{
				Project:   "BACKEND",
				Date:      "2023-12-01",
				Timezone:  "Europe/London",
				TotalTime: "8h",
				Users: []types.UserTimeEntry{
					{
						UserEmail:    "zoe.smith@example.com",
						UserName:     "Zoe Smith",
						TotalTime:    "3h",
						TotalSeconds: 10800,
					},
					{
						UserEmail:    "alice.johnson@example.com",
						UserName:     "Alice Johnson",
						TotalTime:    "5h",
						TotalSeconds: 18000,
					},
				},
			},
			expectError: false,
			contains: []string{
				"BACKEND", "2023-12-01", "Europe/London", "8h",
				"alice.johnson@example.com", "Alice Johnson", "5h",
				"zoe.smith@example.com", "Zoe Smith", "3h",
				"TOTAL",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := formatter.FormatSummary(tt.summary)

			if tt.expectError {
				assert.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.NotEmpty(t, result)

			for _, contain := range tt.contains {
				assert.Contains(t, result, contain, "Expected result to contain: %s", contain)
			}

			for _, notContain := range tt.notContains {
				assert.NotContains(t, result, notContain, "Expected result to NOT contain: %s", notContain)
			}
		})
	}
}

func TestTableFormatter_FormatDetailed(t *testing.T) {
	formatter := NewTableFormatter(nil)

	tests := []struct {
		name        string
		detailed    *types.DetailedTimeTracking
		expectError bool
		contains    []string
		notContains []string
	}{
		{
			name:        "nil detailed",
			detailed:    nil,
			expectError: true,
		},
		{
			name: "no data found",
			detailed: &types.DetailedTimeTracking{
				Project:     "TEST",
				Date:        "2023-12-01",
				Timezone:    "UTC",
				TotalTime:   "0m",
				NoDataFound: true,
				Users:       []types.DetailedUserEntry{},
			},
			expectError: false,
			contains:    []string{"No time tracking data found", "TEST", "2023-12-01"},
		},
		{
			name: "user with no issues",
			detailed: &types.DetailedTimeTracking{
				Project:   "TEST",
				Date:      "2023-12-01",
				Timezone:  "UTC",
				TotalTime: "4h",
				Users: []types.DetailedUserEntry{
					{
						UserEmail:    "john.doe@example.com",
						UserName:     "John Doe",
						TotalTime:    "4h",
						TotalSeconds: 14400,
						Issues:       []types.IssueTimeEntry{},
					},
				},
			},
			expectError: false,
			contains: []string{
				"TEST", "2023-12-01",
				"John Doe", "john.doe@example.com",
				"No issues logged for this user",
				"Project Total: 4h",
			},
		},
		{
			name: "user with multiple issues",
			detailed: &types.DetailedTimeTracking{
				Project:   "BACKEND",
				Date:      "2023-12-01",
				Timezone:  "UTC",
				TotalTime: "6h 30m",
				Users: []types.DetailedUserEntry{
					{
						UserEmail:    "alice.johnson@example.com",
						UserName:     "Alice Johnson",
						TotalTime:    "6h 30m",
						TotalSeconds: 23400,
						Issues: []types.IssueTimeEntry{
							{
								IssueKey:     "BACKEND-123",
								IssueSummary: "Fix authentication bug",
								TotalTime:    "4h",
								TotalSeconds: 14400,
							},
							{
								IssueKey:     "BACKEND-456",
								IssueSummary: "Add new API endpoint",
								TotalTime:    "2h 30m",
								TotalSeconds: 9000,
							},
						},
					},
				},
			},
			expectError: false,
			contains: []string{
				"BACKEND", "2023-12-01",
				"Alice Johnson", "alice.johnson@example.com", "6h 30m",
				"BACKEND-123", "Fix authentication bug", "4h",
				"BACKEND-456", "Add new API endpoint", "2h 30m",
				"Issue Key", "Issue Summary", "Time Spent",
				"SUBTOTAL", "6h 30m",
				"Project Total: 6h 30m",
			},
		},
		{
			name: "multiple users with sorted issues",
			detailed: &types.DetailedTimeTracking{
				Project:   "FRONTEND",
				Date:      "2023-12-01",
				Timezone:  "America/New_York",
				TotalTime: "10h",
				Users: []types.DetailedUserEntry{
					{
						UserEmail:    "zoe.smith@example.com",
						UserName:     "Zoe Smith",
						TotalTime:    "3h",
						TotalSeconds: 10800,
						Issues: []types.IssueTimeEntry{
							{
								IssueKey:     "FRONTEND-789",
								IssueSummary: "Update UI components",
								TotalTime:    "3h",
								TotalSeconds: 10800,
							},
						},
					},
					{
						UserEmail:    "bob.wilson@example.com",
						UserName:     "Bob Wilson",
						TotalTime:    "7h",
						TotalSeconds: 25200,
						Issues: []types.IssueTimeEntry{
							{
								IssueKey:     "FRONTEND-456",
								IssueSummary: "Implement new feature",
								TotalTime:    "4h",
								TotalSeconds: 14400,
							},
							{
								IssueKey:     "FRONTEND-123",
								IssueSummary: "Fix CSS styling",
								TotalTime:    "3h",
								TotalSeconds: 10800,
							},
						},
					},
				},
			},
			expectError: false,
			contains: []string{
				"FRONTEND", "2023-12-01", "America/New_York",
				"Bob Wilson", "bob.wilson@example.com", "7h",
				"Zoe Smith", "zoe.smith@example.com", "3h",
				"FRONTEND-123", "Fix CSS styling",
				"FRONTEND-456", "Implement new feature",
				"FRONTEND-789", "Update UI components",
				"Project Total: 10h",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := formatter.FormatDetailed(tt.detailed)

			if tt.expectError {
				assert.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.NotEmpty(t, result)

			for _, contain := range tt.contains {
				assert.Contains(t, result, contain, "Expected result to contain: %s", contain)
			}

			for _, notContain := range tt.notContains {
				assert.NotContains(t, result, notContain, "Expected result to NOT contain: %s", notContain)
			}
		})
	}
}

func TestTableFormatter_TruncateText(t *testing.T) {
	formatter := NewTableFormatter(nil)

	tests := []struct {
		name      string
		text      string
		maxLength int
		expected  string
	}{
		{
			name:      "text shorter than limit",
			text:      "Short text",
			maxLength: 20,
			expected:  "Short text",
		},
		{
			name:      "text equal to limit",
			text:      "Exactly twenty chars",
			maxLength: 20,
			expected:  "Exactly twenty chars",
		},
		{
			name:      "text longer than limit",
			text:      "This is a very long text that should be truncated",
			maxLength: 20,
			expected:  "This is a very lo...",
		},
		{
			name:      "very short limit",
			text:      "Hello",
			maxLength: 3,
			expected:  "Hel",
		},
		{
			name:      "empty text",
			text:      "",
			maxLength: 10,
			expected:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := formatter.truncateText(tt.text, tt.maxLength)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestTableFormatter_FormatError(t *testing.T) {
	formatter := NewTableFormatter(nil)

	tests := []struct {
		name     string
		err      error
		expected string
	}{
		{
			name:     "nil error",
			err:      nil,
			expected: "",
		},
		{
			name:     "simple error",
			err:      assert.AnError,
			expected: "❌ Error: assert.AnError general error for testing",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := formatter.FormatError(tt.err)
			if tt.expected == "" {
				assert.Empty(t, result)
			} else {
				assert.Contains(t, result, "❌ Error:")
			}
		})
	}
}

func TestTableFormatter_FormatWarning(t *testing.T) {
	formatter := NewTableFormatter(nil)

	tests := []struct {
		name     string
		message  string
		expected string
	}{
		{
			name:     "empty message",
			message:  "",
			expected: "",
		},
		{
			name:     "warning message",
			message:  "This is a warning",
			expected: "⚠️  Warning: This is a warning\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := formatter.FormatWarning(tt.message)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestTableFormatter_FormatInfo(t *testing.T) {
	formatter := NewTableFormatter(nil)

	tests := []struct {
		name     string
		message  string
		expected string
	}{
		{
			name:     "empty message",
			message:  "",
			expected: "",
		},
		{
			name:     "info message",
			message:  "This is information",
			expected: "ℹ️  Info: This is information\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := formatter.FormatInfo(tt.message)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestTableFormatter_ShowEmptyUsers(t *testing.T) {
	tests := []struct {
		name           string
		showEmptyUsers bool
		summary        *types.TimeTrackingSummary
		shouldContain  string
	}{
		{
			name:           "show empty users enabled",
			showEmptyUsers: true,
			summary: &types.TimeTrackingSummary{
				Project:   "TEST",
				Date:      "2023-12-01",
				TotalTime: "0m",
				Users: []types.UserTimeEntry{
					{
						UserEmail:    "empty.user@example.com",
						UserName:     "Empty User",
						TotalTime:    "0m",
						TotalSeconds: 0,
					},
				},
			},
			shouldContain: "empty.user@example.com",
		},
		{
			name:           "show empty users disabled",
			showEmptyUsers: false,
			summary: &types.TimeTrackingSummary{
				Project:   "TEST",
				Date:      "2023-12-01",
				TotalTime: "0m",
				Users: []types.UserTimeEntry{
					{
						UserEmail:    "empty.user@example.com",
						UserName:     "Empty User",
						TotalTime:    "0m",
						TotalSeconds: 0,
					},
				},
			},
			shouldContain: "", // Should not contain user data
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			options := &FormatterOptions{
				ShowEmptyUsers: tt.showEmptyUsers,
			}
			formatter := NewTableFormatter(options)

			result, err := formatter.FormatSummary(tt.summary)
			require.NoError(t, err)

			if tt.shouldContain != "" {
				assert.Contains(t, result, tt.shouldContain)
			} else {
				// When not showing empty users, result should not contain user table structure
				assert.NotContains(t, result, "empty.user@example.com")
			}
		})
	}
}

func TestTableFormatter_WithTimezone(t *testing.T) {
	formatter := NewTableFormatter(nil)

	summary := &types.TimeTrackingSummary{
		Project:   "TEST",
		Date:      "2023-12-01",
		Timezone:  "Europe/London",
		TotalTime: "8h",
		Users: []types.UserTimeEntry{
			{
				UserEmail:    "user@example.com",
				UserName:     "Test User",
				TotalTime:    "8h",
				TotalSeconds: 28800,
			},
		},
	}

	result, err := formatter.FormatSummary(summary)
	require.NoError(t, err)

	assert.Contains(t, result, "2023-12-01 (Europe/London)")
}

func TestTableFormatter_WithoutTimezone(t *testing.T) {
	formatter := NewTableFormatter(nil)

	summary := &types.TimeTrackingSummary{
		Project:   "TEST",
		Date:      "2023-12-01",
		Timezone:  "",
		TotalTime: "8h",
		Users: []types.UserTimeEntry{
			{
				UserEmail:    "user@example.com",
				UserName:     "Test User",
				TotalTime:    "8h",
				TotalSeconds: 28800,
			},
		},
	}

	result, err := formatter.FormatSummary(summary)
	require.NoError(t, err)

	assert.Contains(t, result, "2023-12-01")
	assert.NotContains(t, result, "()")
}

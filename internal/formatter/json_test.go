package formatter

import (
	"encoding/json"
	"testing"

	"github.com/artembykov/jira_day_tracking/pkg/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewJSONFormatter(t *testing.T) {
	tests := []struct {
		name     string
		options  *FormatterOptions
		expected *FormatterOptions
	}{
		{
			name:     "nil options",
			options:  nil,
			expected: DefaultFormatterOptions(),
		},
		{
			name: "custom options",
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
			formatter := NewJSONFormatter(tt.options)
			assert.NotNil(t, formatter)
			assert.Equal(t, tt.expected, formatter.options)
		})
	}
}

func TestJSONFormatter_FormatSummary(t *testing.T) {
	tests := []struct {
		name        string
		summary     *types.TimeTrackingSummary
		prettyPrint bool
		expectError bool
		validateFn  func(t *testing.T, result string)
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
			prettyPrint: true,
			expectError: false,
			validateFn: func(t *testing.T, result string) {
				var output JSONSummaryOutput
				err := json.Unmarshal([]byte(result), &output)
				require.NoError(t, err)

				assert.Equal(t, "no_data", output.Status)
				assert.Contains(t, output.Message, "No time tracking data found")
				assert.Equal(t, "TEST", output.Data.Project)
				assert.Equal(t, "2023-12-01", output.Data.Date)
				assert.Equal(t, "UTC", output.Data.Timezone)
				assert.True(t, output.Data.NoDataFound)
			},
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
			prettyPrint: false,
			expectError: false,
			validateFn: func(t *testing.T, result string) {
				var output JSONSummaryOutput
				err := json.Unmarshal([]byte(result), &output)
				require.NoError(t, err)

				assert.Equal(t, "no_data", output.Status)
				assert.Empty(t, output.Data.Users)
			},
		},
		{
			name: "single user",
			summary: &types.TimeTrackingSummary{
				Project:   "BACKEND",
				Date:      "2023-12-01",
				Timezone:  "America/New_York",
				TotalTime: "8h 30m",
				Users: []types.UserTimeEntry{
					{
						UserEmail:    "john.doe@example.com",
						UserName:     "John Doe",
						TotalTime:    "8h 30m",
						TotalSeconds: 30600,
					},
				},
				TotalSeconds: 30600,
			},
			prettyPrint: true,
			expectError: false,
			validateFn: func(t *testing.T, result string) {
				var output JSONSummaryOutput
				err := json.Unmarshal([]byte(result), &output)
				require.NoError(t, err)

				assert.Equal(t, "success", output.Status)
				assert.Contains(t, output.Message, "successfully")
				assert.Equal(t, "BACKEND", output.Data.Project)
				assert.Equal(t, "2023-12-01", output.Data.Date)
				assert.Equal(t, "America/New_York", output.Data.Timezone)
				assert.Equal(t, "8h 30m", output.Data.TotalTime)
				assert.Equal(t, 30600, output.Data.TotalSeconds)
				assert.Len(t, output.Data.Users, 1)

				user := output.Data.Users[0]
				assert.Equal(t, "john.doe@example.com", user.UserEmail)
				assert.Equal(t, "John Doe", user.UserName)
				assert.Equal(t, "8h 30m", user.TotalTime)
				assert.Equal(t, 30600, user.TotalSeconds)
			},
		},
		{
			name: "multiple users",
			summary: &types.TimeTrackingSummary{
				Project:   "FRONTEND",
				Date:      "2023-12-01",
				Timezone:  "Europe/London",
				TotalTime: "15h",
				Users: []types.UserTimeEntry{
					{
						UserEmail:    "alice.johnson@example.com",
						UserName:     "Alice Johnson",
						TotalTime:    "7h",
						TotalSeconds: 25200,
					},
					{
						UserEmail:    "bob.smith@example.com",
						UserName:     "Bob Smith",
						TotalTime:    "8h",
						TotalSeconds: 28800,
					},
				},
				TotalSeconds: 54000,
			},
			prettyPrint: false,
			expectError: false,
			validateFn: func(t *testing.T, result string) {
				var output JSONSummaryOutput
				err := json.Unmarshal([]byte(result), &output)
				require.NoError(t, err)

				assert.Equal(t, "success", output.Status)
				assert.Equal(t, "FRONTEND", output.Data.Project)
				assert.Len(t, output.Data.Users, 2)

				// Verify both users are present
				emails := make([]string, len(output.Data.Users))
				for i, user := range output.Data.Users {
					emails[i] = user.UserEmail
				}
				assert.Contains(t, emails, "alice.johnson@example.com")
				assert.Contains(t, emails, "bob.smith@example.com")
			},
		},
		{
			name: "missing project name",
			summary: &types.TimeTrackingSummary{
				Project:   "",
				Date:      "2023-12-01",
				TotalTime: "8h",
				Users:     []types.UserTimeEntry{},
			},
			expectError: true,
		},
		{
			name: "missing date",
			summary: &types.TimeTrackingSummary{
				Project:   "TEST",
				Date:      "",
				TotalTime: "8h",
				Users:     []types.UserTimeEntry{},
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			options := &FormatterOptions{
				PrettyPrint: tt.prettyPrint,
			}
			formatter := NewJSONFormatter(options)

			result, err := formatter.FormatSummary(tt.summary)

			if tt.expectError {
				assert.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.NotEmpty(t, result)

			// Validate JSON is well-formed
			var temp interface{}
			err = json.Unmarshal([]byte(result), &temp)
			require.NoError(t, err, "Result should be valid JSON")

			if tt.validateFn != nil {
				tt.validateFn(t, result)
			}
		})
	}
}

func TestJSONFormatter_FormatDetailed(t *testing.T) {
	tests := []struct {
		name        string
		detailed    *types.DetailedTimeTracking
		prettyPrint bool
		expectError bool
		validateFn  func(t *testing.T, result string)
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
			prettyPrint: true,
			expectError: false,
			validateFn: func(t *testing.T, result string) {
				var output JSONDetailedOutput
				err := json.Unmarshal([]byte(result), &output)
				require.NoError(t, err)

				assert.Equal(t, "no_data", output.Status)
				assert.Contains(t, output.Message, "No time tracking data found")
				assert.True(t, output.Data.NoDataFound)
			},
		},
		{
			name: "user with no issues",
			detailed: &types.DetailedTimeTracking{
				Project:   "TEST",
				Date:      "2023-12-01",
				Timezone:  "UTC",
				TotalTime: "0m",
				Users: []types.DetailedUserEntry{
					{
						UserEmail:    "john.doe@example.com",
						UserName:     "John Doe",
						TotalTime:    "0m",
						TotalSeconds: 0,
						Issues:       []types.IssueTimeEntry{},
					},
				},
			},
			prettyPrint: false,
			expectError: false,
			validateFn: func(t *testing.T, result string) {
				var output JSONDetailedOutput
				err := json.Unmarshal([]byte(result), &output)
				require.NoError(t, err)

				assert.Equal(t, "success", output.Status)
				assert.Len(t, output.Data.Users, 1)
				assert.Empty(t, output.Data.Users[0].Issues)
			},
		},
		{
			name: "user with multiple issues",
			detailed: &types.DetailedTimeTracking{
				Project:   "BACKEND",
				Date:      "2023-12-01",
				Timezone:  "America/New_York",
				TotalTime: "12h 30m",
				Users: []types.DetailedUserEntry{
					{
						UserEmail:    "alice.johnson@example.com",
						UserName:     "Alice Johnson",
						TotalTime:    "12h 30m",
						TotalSeconds: 45000,
						Issues: []types.IssueTimeEntry{
							{
								IssueKey:     "BACKEND-123",
								IssueSummary: "Fix authentication bug",
								TotalTime:    "8h",
								TotalSeconds: 28800,
							},
							{
								IssueKey:     "BACKEND-456",
								IssueSummary: "Implement new API endpoint",
								TotalTime:    "4h 30m",
								TotalSeconds: 16200,
							},
						},
					},
				},
				TotalSeconds: 45000,
			},
			prettyPrint: true,
			expectError: false,
			validateFn: func(t *testing.T, result string) {
				var output JSONDetailedOutput
				err := json.Unmarshal([]byte(result), &output)
				require.NoError(t, err)

				assert.Equal(t, "success", output.Status)
				assert.Equal(t, "BACKEND", output.Data.Project)
				assert.Equal(t, "2023-12-01", output.Data.Date)
				assert.Equal(t, "America/New_York", output.Data.Timezone)
				assert.Equal(t, "12h 30m", output.Data.TotalTime)
				assert.Equal(t, 45000, output.Data.TotalSeconds)

				require.Len(t, output.Data.Users, 1)
				user := output.Data.Users[0]
				assert.Equal(t, "alice.johnson@example.com", user.UserEmail)
				assert.Equal(t, "Alice Johnson", user.UserName)
				assert.Equal(t, "12h 30m", user.TotalTime)
				assert.Equal(t, 45000, user.TotalSeconds)

				require.Len(t, user.Issues, 2)
				assert.Equal(t, "BACKEND-123", user.Issues[0].IssueKey)
				assert.Equal(t, "Fix authentication bug", user.Issues[0].IssueSummary)
				assert.Equal(t, "8h", user.Issues[0].TotalTime)
				assert.Equal(t, 28800, user.Issues[0].TotalSeconds)

				assert.Equal(t, "BACKEND-456", user.Issues[1].IssueKey)
				assert.Equal(t, "Implement new API endpoint", user.Issues[1].IssueSummary)
				assert.Equal(t, "4h 30m", user.Issues[1].TotalTime)
				assert.Equal(t, 16200, user.Issues[1].TotalSeconds)
			},
		},
		{
			name: "multiple users with mixed issues",
			detailed: &types.DetailedTimeTracking{
				Project:   "FRONTEND",
				Date:      "2023-12-01",
				Timezone:  "Europe/London",
				TotalTime: "16h",
				Users: []types.DetailedUserEntry{
					{
						UserEmail:    "bob.smith@example.com",
						UserName:     "Bob Smith",
						TotalTime:    "8h",
						TotalSeconds: 28800,
						Issues: []types.IssueTimeEntry{
							{
								IssueKey:     "FRONTEND-789",
								IssueSummary: "Update UI components",
								TotalTime:    "8h",
								TotalSeconds: 28800,
							},
						},
					},
					{
						UserEmail:    "carol.jones@example.com",
						UserName:     "Carol Jones",
						TotalTime:    "8h",
						TotalSeconds: 28800,
						Issues: []types.IssueTimeEntry{
							{
								IssueKey:     "FRONTEND-456",
								IssueSummary: "Implement responsive design",
								TotalTime:    "5h",
								TotalSeconds: 18000,
							},
							{
								IssueKey:     "FRONTEND-123",
								IssueSummary: "Fix CSS styling issues",
								TotalTime:    "3h",
								TotalSeconds: 10800,
							},
						},
					},
				},
				TotalSeconds: 57600,
			},
			prettyPrint: false,
			expectError: false,
			validateFn: func(t *testing.T, result string) {
				var output JSONDetailedOutput
				err := json.Unmarshal([]byte(result), &output)
				require.NoError(t, err)

				assert.Equal(t, "success", output.Status)
				assert.Equal(t, "FRONTEND", output.Data.Project)
				assert.Len(t, output.Data.Users, 2)

				// Verify users are present
				userEmails := make([]string, len(output.Data.Users))
				for i, user := range output.Data.Users {
					userEmails[i] = user.UserEmail
				}
				assert.Contains(t, userEmails, "bob.smith@example.com")
				assert.Contains(t, userEmails, "carol.jones@example.com")

				// Find Bob's entry and verify
				var bobUser *types.DetailedUserEntry
				for _, user := range output.Data.Users {
					if user.UserEmail == "bob.smith@example.com" {
						bobUser = &user
						break
					}
				}
				require.NotNil(t, bobUser)
				assert.Len(t, bobUser.Issues, 1)

				// Find Carol's entry and verify
				var carolUser *types.DetailedUserEntry
				for _, user := range output.Data.Users {
					if user.UserEmail == "carol.jones@example.com" {
						carolUser = &user
						break
					}
				}
				require.NotNil(t, carolUser)
				assert.Len(t, carolUser.Issues, 2)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			options := &FormatterOptions{
				PrettyPrint: tt.prettyPrint,
			}
			formatter := NewJSONFormatter(options)

			result, err := formatter.FormatDetailed(tt.detailed)

			if tt.expectError {
				assert.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.NotEmpty(t, result)

			// Validate JSON is well-formed
			var temp interface{}
			err = json.Unmarshal([]byte(result), &temp)
			require.NoError(t, err, "Result should be valid JSON")

			if tt.validateFn != nil {
				tt.validateFn(t, result)
			}
		})
	}
}

func TestJSONFormatter_FormatError(t *testing.T) {
	formatter := NewJSONFormatter(nil)

	tests := []struct {
		name        string
		err         error
		expectError bool
	}{
		{
			name:        "nil error",
			err:         nil,
			expectError: true,
		},
		{
			name:        "simple error",
			err:         assert.AnError,
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := formatter.FormatError(tt.err)

			if tt.expectError {
				assert.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.NotEmpty(t, result)

			var output JSONErrorOutput
			err = json.Unmarshal([]byte(result), &output)
			require.NoError(t, err)

			assert.Equal(t, "error", output.Status)
			assert.NotEmpty(t, output.Message)
			assert.NotEmpty(t, output.Error)
		})
	}
}

func TestJSONFormatter_PrettyPrint(t *testing.T) {
	summary := &types.TimeTrackingSummary{
		Project:   "TEST",
		Date:      "2023-12-01",
		TotalTime: "8h",
		Users: []types.UserTimeEntry{
			{
				UserEmail:    "test@example.com",
				UserName:     "Test User",
				TotalTime:    "8h",
				TotalSeconds: 28800,
			},
		},
	}

	t.Run("pretty print enabled", func(t *testing.T) {
		options := &FormatterOptions{PrettyPrint: true}
		formatter := NewJSONFormatter(options)

		result, err := formatter.FormatSummary(summary)
		require.NoError(t, err)

		// Pretty printed JSON should contain newlines and indentation
		assert.Contains(t, result, "\n")
		assert.Contains(t, result, "  ")
	})

	t.Run("pretty print disabled", func(t *testing.T) {
		options := &FormatterOptions{PrettyPrint: false}
		formatter := NewJSONFormatter(options)

		result, err := formatter.FormatSummary(summary)
		require.NoError(t, err)

		// Compact JSON should not contain extra whitespace
		assert.NotContains(t, result, "\n  ")
	})
}

func TestJSONFormatter_ValidateJSON(t *testing.T) {
	formatter := NewJSONFormatter(nil)

	tests := []struct {
		name        string
		jsonStr     string
		expectError bool
	}{
		{
			name:        "valid JSON",
			jsonStr:     `{"key": "value"}`,
			expectError: false,
		},
		{
			name:        "invalid JSON",
			jsonStr:     `{"key": "value"`,
			expectError: true,
		},
		{
			name:        "empty string",
			jsonStr:     "",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := formatter.ValidateJSON(tt.jsonStr)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestJSONFormatter_CompactJSON(t *testing.T) {
	formatter := NewJSONFormatter(nil)

	tests := []struct {
		name        string
		jsonStr     string
		expected    string
		expectError bool
	}{
		{
			name:        "pretty JSON to compact",
			jsonStr:     "{\n  \"key\": \"value\",\n  \"number\": 42\n}",
			expected:    `{"key":"value","number":42}`,
			expectError: false,
		},
		{
			name:        "already compact JSON",
			jsonStr:     `{"key":"value"}`,
			expected:    `{"key":"value"}`,
			expectError: false,
		},
		{
			name:        "invalid JSON",
			jsonStr:     `{"key": "value"`,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := formatter.CompactJSON(tt.jsonStr)

			if tt.expectError {
				assert.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestJSONFormatter_PrettyJSON(t *testing.T) {
	formatter := NewJSONFormatter(nil)

	tests := []struct {
		name        string
		jsonStr     string
		expectError bool
		shouldHave  []string
	}{
		{
			name:        "compact to pretty",
			jsonStr:     `{"key":"value","number":42}`,
			expectError: false,
			shouldHave:  []string{"\n", "  "},
		},
		{
			name:        "already pretty JSON",
			jsonStr:     "{\n  \"key\": \"value\"\n}",
			expectError: false,
			shouldHave:  []string{"\n", "  "},
		},
		{
			name:        "invalid JSON",
			jsonStr:     `{"key": "value"`,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := formatter.PrettyJSON(tt.jsonStr)

			if tt.expectError {
				assert.Error(t, err)
				return
			}

			require.NoError(t, err)
			for _, should := range tt.shouldHave {
				assert.Contains(t, result, should)
			}
		})
	}
}

func TestJSONFormatter_GetFormatterType(t *testing.T) {
	formatter := NewJSONFormatter(nil)
	assert.Equal(t, JSONFormatterType, formatter.GetFormatterType())
}

func TestJSONFormatter_IsCompact(t *testing.T) {
	tests := []struct {
		name        string
		prettyPrint bool
		expected    bool
	}{
		{
			name:        "pretty print enabled",
			prettyPrint: true,
			expected:    false,
		},
		{
			name:        "pretty print disabled",
			prettyPrint: false,
			expected:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			options := &FormatterOptions{PrettyPrint: tt.prettyPrint}
			formatter := NewJSONFormatter(options)

			assert.Equal(t, tt.expected, formatter.IsCompact())
		})
	}
}

func TestJSONFormatter_SetPrettyPrint(t *testing.T) {
	formatter := NewJSONFormatter(nil)

	// Initially should be pretty print (default)
	assert.True(t, formatter.options.PrettyPrint)

	// Set to false
	formatter.SetPrettyPrint(false)
	assert.False(t, formatter.options.PrettyPrint)

	// Set back to true
	formatter.SetPrettyPrint(true)
	assert.True(t, formatter.options.PrettyPrint)
}

func TestJSONFormatter_SetPrettyPrint_NilOptions(t *testing.T) {
	formatter := &JSONFormatter{options: nil}

	// Should create default options when nil
	formatter.SetPrettyPrint(false)
	require.NotNil(t, formatter.options)
	assert.False(t, formatter.options.PrettyPrint)
}

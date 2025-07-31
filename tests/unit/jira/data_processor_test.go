package jira

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/artembykov/jira_day_tracking/internal/jira"
	"github.com/artembykov/jira_day_tracking/pkg/types"
)

func TestNewDataProcessor(t *testing.T) {
	tests := []struct {
		name     string
		timezone string
		wantErr  bool
	}{
		{
			name:     "valid timezone UTC",
			timezone: "UTC",
			wantErr:  false,
		},
		{
			name:     "valid timezone Europe/Moscow",
			timezone: "Europe/Moscow",
			wantErr:  false,
		},
		{
			name:     "invalid timezone falls back to UTC",
			timezone: "Invalid/Timezone",
			wantErr:  false,
		},
		{
			name:     "empty timezone defaults to UTC",
			timezone: "",
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			processor, err := jira.NewDataProcessor(tt.timezone)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, processor)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, processor)
			}
		})
	}
}

func TestDefaultProcessingOptions(t *testing.T) {
	options := jira.DefaultProcessingOptions()

	assert.Equal(t, types.SortByEmail, options.SortBy)
	assert.False(t, options.IncludeEmpty)
	assert.Equal(t, time.Duration(0), options.MinTime)
	assert.Equal(t, 24*time.Hour, options.MaxTime)
	assert.Equal(t, "", options.UserFilter)
}

func TestDataProcessor_AggregateUserData(t *testing.T) {
	processor, err := jira.NewDataProcessor("UTC")
	require.NoError(t, err)

	// Create test worklogs
	worklogTime, _ := time.Parse(time.RFC3339, "2023-12-01T10:00:00Z")
	worklogs := []jira.Worklog{
		{
			ID:               "1",
			IssueID:          "10001",
			TimeSpent:        "2h",
			TimeSpentSeconds: 7200,
			Started:          jira.JiraTime(worklogTime),
			Author: jira.Author{
				AccountID:    "user1",
				EmailAddress: "user1@example.com",
				DisplayName:  "User One",
			},
		},
		{
			ID:               "2",
			IssueID:          "10001",
			TimeSpent:        "1h",
			TimeSpentSeconds: 3600,
			Started:          jira.JiraTime(worklogTime.Add(2 * time.Hour)),
			Author: jira.Author{
				AccountID:    "user2",
				EmailAddress: "user2@example.com",
				DisplayName:  "User Two",
			},
		},
		{
			ID:               "3",
			IssueID:          "10002",
			TimeSpent:        "30m",
			TimeSpentSeconds: 1800,
			Started:          jira.JiraTime(worklogTime.Add(4 * time.Hour)),
			Author: jira.Author{
				AccountID:    "user1",
				EmailAddress: "user1@example.com",
				DisplayName:  "User One",
			},
		},
	}

	// Create test issues
	issues := map[string]jira.Issue{
		"10001": {
			ID:  "10001",
			Key: "TEST-1",
			Fields: jira.Fields{
				Summary: "Test issue 1",
			},
		},
		"10002": {
			ID:  "10002",
			Key: "TEST-2",
			Fields: jira.Fields{
				Summary: "Test issue 2",
			},
		},
	}

	users, err := processor.AggregateUserData(worklogs, issues, "2023-12-01", false)

	assert.NoError(t, err)
	assert.Len(t, users, 2)

	// Check user1 (should have 2h + 30m = 2h30m)
	var user1, user2 *jira.UserTimeEntry
	for i := range users {
		if users[i].User.AccountID == "user1" {
			user1 = &users[i]
		} else if users[i].User.AccountID == "user2" {
			user2 = &users[i]
		}
	}

	require.NotNil(t, user1)
	require.NotNil(t, user2)

	assert.Equal(t, "2h 30m", user1.Formatted)
	assert.Equal(t, 9000, user1.TotalSeconds)

	assert.Equal(t, "1h", user2.Formatted)
	assert.Equal(t, 3600, user2.TotalSeconds)
}

func TestDataProcessor_AggregateUserData_DetailedMode(t *testing.T) {
	processor, err := jira.NewDataProcessor("UTC")
	require.NoError(t, err)

	worklogTime, _ := time.Parse(time.RFC3339, "2023-12-01T10:00:00Z")
	worklogs := []jira.Worklog{
		{
			ID:               "1",
			IssueID:          "10001",
			TimeSpent:        "2h",
			TimeSpentSeconds: 7200,
			Started:          jira.JiraTime(worklogTime),
			Author: jira.Author{
				AccountID:    "user1",
				EmailAddress: "user1@example.com",
				DisplayName:  "User One",
			},
		},
		{
			ID:               "2",
			IssueID:          "10002",
			TimeSpent:        "1h",
			TimeSpentSeconds: 3600,
			Started:          jira.JiraTime(worklogTime.Add(2 * time.Hour)),
			Author: jira.Author{
				AccountID:    "user1",
				EmailAddress: "user1@example.com",
				DisplayName:  "User One",
			},
		},
	}

	issues := map[string]jira.Issue{
		"10001": {
			ID:  "10001",
			Key: "TEST-1",
			Fields: jira.Fields{
				Summary: "Test issue 1",
			},
		},
		"10002": {
			ID:  "10002",
			Key: "TEST-2",
			Fields: jira.Fields{
				Summary: "Test issue 2",
			},
		},
	}

	users, err := processor.AggregateUserData(worklogs, issues, "2023-12-01", true)

	assert.NoError(t, err)
	assert.Len(t, users, 1)

	user := users[0]
	assert.Equal(t, "3h", user.Formatted)
	assert.Len(t, user.Issues, 2)

	// Issues should be sorted by key
	assert.Equal(t, "TEST-1", user.Issues[0].Issue.Key)
	assert.Equal(t, "TEST-2", user.Issues[1].Issue.Key)

	assert.Equal(t, "2h", user.Issues[0].Formatted)
	assert.Equal(t, "1h", user.Issues[1].Formatted)
}

func TestDataProcessor_SortUsers(t *testing.T) {
	processor, err := jira.NewDataProcessor("UTC")
	require.NoError(t, err)

	users := []jira.UserTimeEntry{
		{
			User: jira.User{
				EmailAddress: "charlie@example.com",
				DisplayName:  "Charlie",
			},
			TotalTime: 2 * time.Hour,
		},
		{
			User: jira.User{
				EmailAddress: "alice@example.com",
				DisplayName:  "Alice",
			},
			TotalTime: 4 * time.Hour,
		},
		{
			User: jira.User{
				EmailAddress: "bob@example.com",
				DisplayName:  "Bob",
			},
			TotalTime: 1 * time.Hour,
		},
	}

	tests := []struct {
		name           string
		sortBy         types.SortOrder
		expectedEmails []string
	}{
		{
			name:           "sort by email",
			sortBy:         types.SortByEmail,
			expectedEmails: []string{"alice@example.com", "bob@example.com", "charlie@example.com"},
		},
		{
			name:           "sort by name",
			sortBy:         types.SortByName,
			expectedEmails: []string{"alice@example.com", "bob@example.com", "charlie@example.com"},
		},
		{
			name:           "sort by time ascending",
			sortBy:         types.SortByTime,
			expectedEmails: []string{"bob@example.com", "charlie@example.com", "alice@example.com"},
		},
		{
			name:           "sort by time descending",
			sortBy:         types.SortByTimeDesc,
			expectedEmails: []string{"alice@example.com", "charlie@example.com", "bob@example.com"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Make a copy to avoid modifying the original
			usersCopy := make([]jira.UserTimeEntry, len(users))
			copy(usersCopy, users)

			processor.SortUsers(usersCopy, tt.sortBy)

			for i, expectedEmail := range tt.expectedEmails {
				assert.Equal(t, expectedEmail, usersCopy[i].User.EmailAddress)
			}
		})
	}
}

func TestDataProcessor_FilterUsers(t *testing.T) {
	processor, err := jira.NewDataProcessor("UTC")
	require.NoError(t, err)

	users := []jira.UserTimeEntry{
		{
			User: jira.User{
				EmailAddress: "john.doe@example.com",
				DisplayName:  "John Doe",
				AccountID:    "user1",
			},
			TotalTime: 2 * time.Hour,
		},
		{
			User: jira.User{
				EmailAddress: "jane.smith@example.com",
				DisplayName:  "Jane Smith",
				AccountID:    "user2",
			},
			TotalTime: 0,
		},
		{
			User: jira.User{
				EmailAddress: "admin@company.com",
				DisplayName:  "Admin User",
				AccountID:    "admin",
			},
			TotalTime: 8 * time.Hour,
		},
	}

	tests := []struct {
		name          string
		options       jira.ProcessingOptions
		expectedCount int
		expectedUsers []string
	}{
		{
			name: "include all users",
			options: jira.ProcessingOptions{
				IncludeEmpty: true,
				MinTime:      0,
				MaxTime:      24 * time.Hour,
				UserFilter:   "",
			},
			expectedCount: 3,
			expectedUsers: []string{"john.doe@example.com", "jane.smith@example.com", "admin@company.com"},
		},
		{
			name: "exclude empty time",
			options: jira.ProcessingOptions{
				IncludeEmpty: false,
				MinTime:      0,
				MaxTime:      24 * time.Hour,
				UserFilter:   "",
			},
			expectedCount: 2,
			expectedUsers: []string{"john.doe@example.com", "admin@company.com"},
		},
		{
			name: "filter by time range",
			options: jira.ProcessingOptions{
				IncludeEmpty: true,
				MinTime:      1 * time.Hour,
				MaxTime:      4 * time.Hour,
				UserFilter:   "",
			},
			expectedCount: 1,
			expectedUsers: []string{"john.doe@example.com"},
		},
		{
			name: "filter by user pattern",
			options: jira.ProcessingOptions{
				IncludeEmpty: true,
				MinTime:      0,
				MaxTime:      24 * time.Hour,
				UserFilter:   "john",
			},
			expectedCount: 1,
			expectedUsers: []string{"john.doe@example.com"},
		},
		{
			name: "filter by email domain",
			options: jira.ProcessingOptions{
				IncludeEmpty: true,
				MinTime:      0,
				MaxTime:      24 * time.Hour,
				UserFilter:   "company.com",
			},
			expectedCount: 1,
			expectedUsers: []string{"admin@company.com"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filtered := processor.FilterUsers(users, tt.options)

			assert.Equal(t, tt.expectedCount, len(filtered))

			for i, expectedUser := range tt.expectedUsers {
				if i < len(filtered) {
					assert.Equal(t, expectedUser, filtered[i].User.EmailAddress)
				}
			}
		})
	}
}

func TestDataProcessor_CalculateTotals(t *testing.T) {
	processor, err := jira.NewDataProcessor("UTC")
	require.NoError(t, err)

	users := []jira.UserTimeEntry{
		{
			TotalTime:    2 * time.Hour,
			TotalSeconds: 7200,
		},
		{
			TotalTime:    1*time.Hour + 30*time.Minute,
			TotalSeconds: 5400,
		},
		{
			TotalTime:    30 * time.Minute,
			TotalSeconds: 1800,
		},
	}

	totalTime, totalSeconds := processor.CalculateTotals(users)

	expectedTime := 4 * time.Hour
	expectedSeconds := 14400

	assert.Equal(t, expectedTime, totalTime)
	assert.Equal(t, expectedSeconds, totalSeconds)
}

func TestDataProcessor_ValidateTimeRange(t *testing.T) {
	processor, err := jira.NewDataProcessor("UTC")
	require.NoError(t, err)

	tests := []struct {
		name     string
		duration time.Duration
		wantErr  bool
		errMsg   string
	}{
		{
			name:     "valid duration",
			duration: 8 * time.Hour,
			wantErr:  false,
		},
		{
			name:     "zero duration",
			duration: 0,
			wantErr:  false,
		},
		{
			name:     "negative duration",
			duration: -1 * time.Hour,
			wantErr:  true,
			errMsg:   "negative time duration not allowed",
		},
		{
			name:     "exceeds maximum",
			duration: 25 * time.Hour,
			wantErr:  true,
			errMsg:   "time duration exceeds maximum allowed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := processor.ValidateTimeRange(tt.duration)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestDataProcessor_NormalizeEmailAddress(t *testing.T) {
	processor, err := jira.NewDataProcessor("UTC")
	require.NoError(t, err)

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "normal email",
			input:    "user@example.com",
			expected: "user@example.com",
		},
		{
			name:     "uppercase email",
			input:    "USER@EXAMPLE.COM",
			expected: "user@example.com",
		},
		{
			name:     "email with spaces",
			input:    "  user@example.com  ",
			expected: "user@example.com",
		},
		{
			name:     "mixed case with spaces",
			input:    "  User@Example.Com  ",
			expected: "user@example.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := processor.NormalizeEmailAddress(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestDataProcessor_GetUserStatistics(t *testing.T) {
	processor, err := jira.NewDataProcessor("UTC")
	require.NoError(t, err)

	tests := []struct {
		name  string
		users []jira.UserTimeEntry
		want  jira.UserStatistics
	}{
		{
			name:  "empty users",
			users: []jira.UserTimeEntry{},
			want:  jira.UserStatistics{},
		},
		{
			name: "single user",
			users: []jira.UserTimeEntry{
				{TotalTime: 2 * time.Hour, TotalSeconds: 7200},
			},
			want: jira.UserStatistics{
				TotalUsers:   1,
				TotalTime:    2 * time.Hour,
				TotalSeconds: 7200,
				AverageTime:  2 * time.Hour,
				MinTime:      2 * time.Hour,
				MaxTime:      2 * time.Hour,
			},
		},
		{
			name: "multiple users",
			users: []jira.UserTimeEntry{
				{TotalTime: 1 * time.Hour, TotalSeconds: 3600},
				{TotalTime: 3 * time.Hour, TotalSeconds: 10800},
				{TotalTime: 2 * time.Hour, TotalSeconds: 7200},
			},
			want: jira.UserStatistics{
				TotalUsers:   3,
				TotalTime:    6 * time.Hour,
				TotalSeconds: 21600,
				AverageTime:  2 * time.Hour,
				MinTime:      1 * time.Hour,
				MaxTime:      3 * time.Hour,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stats := processor.GetUserStatistics(tt.users)

			assert.Equal(t, tt.want.TotalUsers, stats.TotalUsers)
			assert.Equal(t, tt.want.TotalTime, stats.TotalTime)
			assert.Equal(t, tt.want.TotalSeconds, stats.TotalSeconds)
			assert.Equal(t, tt.want.AverageTime, stats.AverageTime)
			assert.Equal(t, tt.want.MinTime, stats.MinTime)
			assert.Equal(t, tt.want.MaxTime, stats.MaxTime)

			// Check formatted fields are not empty for non-empty users
			if len(tt.users) > 0 {
				assert.NotEmpty(t, stats.Formatted.TotalTime)
				assert.NotEmpty(t, stats.Formatted.AverageTime)
				assert.NotEmpty(t, stats.Formatted.MinTime)
				assert.NotEmpty(t, stats.Formatted.MaxTime)
			}
		})
	}
}

func TestDataProcessor_GroupUsersByTime(t *testing.T) {
	processor, err := jira.NewDataProcessor("UTC")
	require.NoError(t, err)

	users := []jira.UserTimeEntry{
		{
			User:      jira.User{EmailAddress: "user0@example.com"},
			TotalTime: 0,
		},
		{
			User:      jira.User{EmailAddress: "user1@example.com"},
			TotalTime: 1*time.Hour + 30*time.Minute,
		},
		{
			User:      jira.User{EmailAddress: "user3@example.com"},
			TotalTime: 3 * time.Hour,
		},
		{
			User:      jira.User{EmailAddress: "user8@example.com"},
			TotalTime: 8 * time.Hour,
		},
		{
			User:      jira.User{EmailAddress: "user10@example.com"},
			TotalTime: 10 * time.Hour,
		},
	}

	groups := processor.GroupUsersByTime(users)

	assert.Contains(t, groups, "0h")
	assert.Contains(t, groups, "1-2h")
	assert.Contains(t, groups, "3-4h")
	assert.Contains(t, groups, "7-8h")
	assert.Contains(t, groups, "8h+")

	assert.Len(t, groups["0h"], 1)
	assert.Len(t, groups["1-2h"], 1)
	assert.Len(t, groups["3-4h"], 1)
	assert.Len(t, groups["7-8h"], 1)
	assert.Len(t, groups["8h+"], 1)

	assert.Equal(t, "user0@example.com", groups["0h"][0].User.EmailAddress)
	assert.Equal(t, "user1@example.com", groups["1-2h"][0].User.EmailAddress)
	assert.Equal(t, "user3@example.com", groups["3-4h"][0].User.EmailAddress)
	assert.Equal(t, "user8@example.com", groups["7-8h"][0].User.EmailAddress)
	assert.Equal(t, "user10@example.com", groups["8h+"][0].User.EmailAddress)
}

func TestDataProcessor_SanitizeUserData(t *testing.T) {
	processor, err := jira.NewDataProcessor("UTC")
	require.NoError(t, err)

	users := []jira.UserTimeEntry{
		{
			User: jira.User{
				EmailAddress: "  USER@EXAMPLE.COM  ",
				DisplayName:  "  John Doe  ",
			},
			TotalTime: 2*time.Hour + 30*time.Minute,
			Issues: []jira.IssueTimeEntry{
				{
					Issue: jira.Issue{
						Fields: jira.Fields{
							Summary: "  Test issue  ",
						},
					},
					TotalTime: 2 * time.Hour,
				},
			},
		},
	}

	processor.SanitizeUserData(users)

	assert.Equal(t, "user@example.com", users[0].User.EmailAddress)
	assert.Equal(t, "John Doe", users[0].User.DisplayName)
	assert.Equal(t, "2h 30m", users[0].Formatted)
	assert.Equal(t, "Test issue", users[0].Issues[0].Issue.Fields.Summary)
	assert.Equal(t, "2h", users[0].Issues[0].Formatted)
}

func TestDataProcessor_HandleEmptyResult(t *testing.T) {
	processor, err := jira.NewDataProcessor("UTC")
	require.NoError(t, err)

	result := processor.HandleEmptyResult("TEST", "2023-12-01", "UTC")

	assert.Equal(t, "TEST", result.Project)
	assert.Equal(t, "2023-12-01", result.Date)
	assert.Equal(t, "UTC", result.Timezone)
	assert.Equal(t, time.Duration(0), result.TotalTime)
	assert.Equal(t, 0, result.TotalSeconds)
	assert.Empty(t, result.Users)
	assert.Equal(t, "0m", result.Formatted)
	assert.True(t, result.NoDataFound)
}

func TestDataProcessor_HandleProcessingError(t *testing.T) {
	processor, err := jira.NewDataProcessor("UTC")
	require.NoError(t, err)

	originalErr := assert.AnError
	wrappedErr := processor.HandleProcessingError("TEST", "2023-12-01", "UTC", originalErr)

	assert.Error(t, wrappedErr)
	assert.Contains(t, wrappedErr.Error(), "data processing failed")
	assert.Contains(t, wrappedErr.Error(), "TEST")
	assert.Contains(t, wrappedErr.Error(), "2023-12-01")
	assert.Contains(t, wrappedErr.Error(), "UTC")
}

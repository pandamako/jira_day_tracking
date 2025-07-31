package jira

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/artembykov/jira_day_tracking/internal/jira"
)

// MockAPIClient is a mock implementation of APIClient
type MockAPIClient struct {
	mock.Mock
}

func (m *MockAPIClient) GetUserInfo(ctx context.Context) (*jira.UserInfo, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*jira.UserInfo), args.Error(1)
}

func (m *MockAPIClient) GetJiraConfiguration(ctx context.Context) (*jira.JiraConfiguration, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*jira.JiraConfiguration), args.Error(1)
}

func (m *MockAPIClient) SearchIssues(ctx context.Context, jql string, startAt, maxResults int) (*jira.SearchResponse, error) {
	args := m.Called(ctx, jql, startAt, maxResults)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*jira.SearchResponse), args.Error(1)
}

func (m *MockAPIClient) GetIssueWorklogs(ctx context.Context, issueKey string, startAt, maxResults int) (*jira.WorklogResponse, error) {
	args := m.Called(ctx, issueKey, startAt, maxResults)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*jira.WorklogResponse), args.Error(1)
}

// Mock for SearchAllIssues and GetAllIssueWorklogs
func (m *MockAPIClient) SearchAllIssues(ctx context.Context, jql string) ([]jira.Issue, error) {
	args := m.Called(ctx, jql)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]jira.Issue), args.Error(1)
}

func (m *MockAPIClient) GetAllIssueWorklogs(ctx context.Context, issueKey string) ([]jira.Worklog, error) {
	args := m.Called(ctx, issueKey)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]jira.Worklog), args.Error(1)
}

func TestNewTimeTrackingService(t *testing.T) {
	mockAPI := &MockAPIClient{}
	service := jira.NewTimeTrackingService(mockAPI)

	assert.NotNil(t, service)
}

func TestTimeTrackingService_GetProjectTimeTracking_InvalidInputs(t *testing.T) {
	mockAPI := &MockAPIClient{}
	service := jira.NewTimeTrackingService(mockAPI)
	ctx := context.Background()

	tests := []struct {
		name        string
		projectKey  string
		date        string
		detailed    bool
		wantErr     bool
		errContains string
	}{
		{
			name:        "empty project key",
			projectKey:  "",
			date:        "2023-12-01",
			detailed:    false,
			wantErr:     true,
			errContains: "invalid project key",
		},
		{
			name:        "invalid project key",
			projectKey:  "test",
			date:        "2023-12-01",
			detailed:    false,
			wantErr:     true,
			errContains: "invalid project key",
		},
		{
			name:        "invalid date format",
			projectKey:  "TEST",
			date:        "2023/12/01",
			detailed:    false,
			wantErr:     true,
			errContains: "invalid date format",
		},
		{
			name:        "empty date",
			projectKey:  "TEST",
			date:        "",
			detailed:    false,
			wantErr:     true,
			errContains: "invalid date format",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := service.GetProjectTimeTracking(ctx, tt.projectKey, tt.date, tt.detailed)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errContains)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
			}
		})
	}
}

func TestTimeTrackingService_GetProjectTimeTracking_NoDataFound(t *testing.T) {
	mockAPI := &MockAPIClient{}
	service := jira.NewTimeTrackingService(mockAPI)
	ctx := context.Background()

	// Mock user timezone
	mockAPI.On("GetUserInfo", ctx).Return(&jira.UserInfo{
		TimeZone: "UTC",
	}, nil)

	// Mock empty search results
	mockAPI.On("SearchAllIssues", ctx, "project = TEST AND timespent > 0").Return([]jira.Issue{}, nil)

	result, err := service.GetProjectTimeTracking(ctx, "TEST", "2023-12-01", false)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.True(t, result.NoDataFound)
	assert.Equal(t, "TEST", result.Project)
	assert.Equal(t, "2023-12-01", result.Date)
	assert.Equal(t, "UTC", result.Timezone)
	assert.Equal(t, "0m", result.Formatted)
	assert.Empty(t, result.Users)

	mockAPI.AssertExpectations(t)
}

func TestTimeTrackingService_GetProjectTimeTracking_WithData(t *testing.T) {
	mockAPI := &MockAPIClient{}
	service := jira.NewTimeTrackingService(mockAPI)
	ctx := context.Background()

	// Mock user timezone
	mockAPI.On("GetUserInfo", ctx).Return(&jira.UserInfo{
		TimeZone: "UTC",
	}, nil)

	// Mock issues
	issues := []jira.Issue{
		{
			ID:  "10001",
			Key: "TEST-1",
			Fields: jira.Fields{
				Summary: "Test issue 1",
			},
		},
		{
			ID:  "10002",
			Key: "TEST-2",
			Fields: jira.Fields{
				Summary: "Test issue 2",
			},
		},
	}

	mockAPI.On("SearchAllIssues", ctx, "project = TEST AND timespent > 0").Return(issues, nil)

	// Mock worklogs for TEST-1
	worklog1Time, _ := time.Parse(time.RFC3339, "2023-12-01T10:00:00Z")
	worklogs1 := []jira.Worklog{
		{
			ID:               "1",
			IssueID:          "10001",
			TimeSpent:        "2h",
			TimeSpentSeconds: 7200,
			Started:          jira.JiraTime(worklog1Time),
			Author: jira.Author{
				AccountID:    "user1",
				EmailAddress: "user1@example.com",
				DisplayName:  "User One",
			},
		},
	}

	mockAPI.On("GetAllIssueWorklogs", ctx, "TEST-1").Return(worklogs1, nil)

	// Mock worklogs for TEST-2
	worklog2Time, _ := time.Parse(time.RFC3339, "2023-12-01T14:00:00Z")
	worklogs2 := []jira.Worklog{
		{
			ID:               "2",
			IssueID:          "10002",
			TimeSpent:        "1h 30m",
			TimeSpentSeconds: 5400,
			Started:          jira.JiraTime(worklog2Time),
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
			Started:          jira.JiraTime(worklog2Time.Add(2 * time.Hour)),
			Author: jira.Author{
				AccountID:    "user1",
				EmailAddress: "user1@example.com",
				DisplayName:  "User One",
			},
		},
	}

	mockAPI.On("GetAllIssueWorklogs", ctx, "TEST-2").Return(worklogs2, nil)

	result, err := service.GetProjectTimeTracking(ctx, "TEST", "2023-12-01", false)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.False(t, result.NoDataFound)
	assert.Equal(t, "TEST", result.Project)
	assert.Equal(t, "2023-12-01", result.Date)
	assert.Equal(t, "UTC", result.Timezone)
	assert.Equal(t, "4h", result.Formatted) // 2h + 1h30m + 30m = 4h
	assert.Len(t, result.Users, 2)

	// Users should be sorted by email
	assert.Equal(t, "user1@example.com", result.Users[0].User.EmailAddress)
	assert.Equal(t, "user2@example.com", result.Users[1].User.EmailAddress)

	// Check user1 total (2h + 30m = 2h30m)
	assert.Equal(t, "2h 30m", result.Users[0].Formatted)
	assert.Equal(t, 9000, result.Users[0].TotalSeconds)

	// Check user2 total (1h30m)
	assert.Equal(t, "1h 30m", result.Users[1].Formatted)
	assert.Equal(t, 5400, result.Users[1].TotalSeconds)

	mockAPI.AssertExpectations(t)
}

func TestTimeTrackingService_GetProjectTimeTracking_DetailedMode(t *testing.T) {
	mockAPI := &MockAPIClient{}
	service := jira.NewTimeTrackingService(mockAPI)
	ctx := context.Background()

	// Mock user timezone
	mockAPI.On("GetUserInfo", ctx).Return(&jira.UserInfo{
		TimeZone: "UTC",
	}, nil)

	// Mock issues
	issues := []jira.Issue{
		{
			ID:  "10001",
			Key: "TEST-1",
			Fields: jira.Fields{
				Summary: "Test issue 1",
			},
		},
	}

	mockAPI.On("SearchAllIssues", ctx, "project = TEST AND timespent > 0").Return(issues, nil)

	// Mock worklogs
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
	}

	mockAPI.On("GetAllIssueWorklogs", ctx, "TEST-1").Return(worklogs, nil)

	result, err := service.GetProjectTimeTracking(ctx, "TEST", "2023-12-01", true)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.False(t, result.NoDataFound)
	assert.Len(t, result.Users, 1)

	// Check detailed breakdown
	user := result.Users[0]
	assert.Len(t, user.Issues, 1)
	assert.Equal(t, "TEST-1", user.Issues[0].Issue.Key)
	assert.Equal(t, "Test issue 1", user.Issues[0].Issue.Fields.Summary)
	assert.Equal(t, "2h", user.Issues[0].Formatted)
	assert.Equal(t, 7200, user.Issues[0].TotalSeconds)
	assert.Len(t, user.Issues[0].Worklogs, 1)

	mockAPI.AssertExpectations(t)
}

func TestTimeTrackingService_GetProjectTimeTracking_WorklogOutsideDate(t *testing.T) {
	mockAPI := &MockAPIClient{}
	service := jira.NewTimeTrackingService(mockAPI)
	ctx := context.Background()

	// Mock user timezone
	mockAPI.On("GetUserInfo", ctx).Return(&jira.UserInfo{
		TimeZone: "UTC",
	}, nil)

	// Mock issues
	issues := []jira.Issue{
		{
			ID:  "10001",
			Key: "TEST-1",
			Fields: jira.Fields{
				Summary: "Test issue 1",
			},
		},
	}

	mockAPI.On("SearchAllIssues", ctx, "project = TEST AND timespent > 0").Return(issues, nil)

	// Mock worklogs outside the target date
	worklogTime, _ := time.Parse(time.RFC3339, "2023-11-30T10:00:00Z") // Previous day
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
	}

	mockAPI.On("GetAllIssueWorklogs", ctx, "TEST-1").Return(worklogs, nil)

	result, err := service.GetProjectTimeTracking(ctx, "TEST", "2023-12-01", false)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.True(t, result.NoDataFound) // No worklogs for the target date
	assert.Empty(t, result.Users)
	assert.Equal(t, "0m", result.Formatted)

	mockAPI.AssertExpectations(t)
}

func TestTimeTrackingService_GetUserTimezone(t *testing.T) {
	mockAPI := &MockAPIClient{}
	service := jira.NewTimeTrackingService(mockAPI)
	ctx := context.Background()

	tests := []struct {
		name             string
		userInfoResult   *jira.UserInfo
		userInfoError    error
		configResult     *jira.JiraConfiguration
		configError      error
		expectedTimezone string
	}{
		{
			name: "user timezone available",
			userInfoResult: &jira.UserInfo{
				TimeZone: "Europe/Moscow",
			},
			userInfoError:    nil,
			expectedTimezone: "Europe/Moscow",
		},
		{
			name: "user timezone empty, use config",
			userInfoResult: &jira.UserInfo{
				TimeZone: "",
			},
			userInfoError: nil,
			configResult: &jira.JiraConfiguration{
				TimeTrackingConfiguration: struct {
					WorkingHoursPerDay float64 `json:"workingHoursPerDay"`
					WorkingDaysPerWeek float64 `json:"workingDaysPerWeek"`
					TimeFormat         string  `json:"timeFormat"`
					DefaultUnit        string  `json:"defaultUnit"`
					TimeZone           string  `json:"timeZone"`
				}{
					TimeZone: "America/New_York",
				},
			},
			configError:      nil,
			expectedTimezone: "America/New_York",
		},
		{
			name:             "both fail, fallback to UTC",
			userInfoResult:   nil,
			userInfoError:    &jira.APIError{StatusCode: 403},
			configResult:     nil,
			configError:      &jira.APIError{StatusCode: 403},
			expectedTimezone: "UTC",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Reset mock
			mockAPI.ExpectedCalls = nil

			mockAPI.On("GetUserInfo", ctx).Return(tt.userInfoResult, tt.userInfoError)

			if tt.userInfoError != nil || (tt.userInfoResult != nil && tt.userInfoResult.TimeZone == "") {
				mockAPI.On("GetJiraConfiguration", ctx).Return(tt.configResult, tt.configError)
			}

			// Mock other required calls for GetProjectTimeTracking
			mockAPI.On("SearchAllIssues", ctx, "project = TEST AND timespent > 0").Return([]jira.Issue{}, nil)

			result, err := service.GetProjectTimeTracking(ctx, "TEST", "2023-12-01", false)

			assert.NoError(t, err)
			assert.NotNil(t, result)
			assert.Equal(t, tt.expectedTimezone, result.Timezone)

			mockAPI.AssertExpectations(t)
		})
	}
}

func TestTimeTrackingService_HandleAPIError(t *testing.T) {
	mockAPI := &MockAPIClient{}
	service := jira.NewTimeTrackingService(mockAPI)
	ctx := context.Background()

	tests := []struct {
		name        string
		apiError    error
		projectKey  string
		errContains string
	}{
		{
			name:        "project not found",
			apiError:    &jira.APIError{StatusCode: 404},
			projectKey:  "NOTFOUND",
			errContains: "project 'NOTFOUND' not found or you don't have access to it",
		},
		{
			name:        "access denied",
			apiError:    &jira.APIError{StatusCode: 403},
			projectKey:  "SECRET",
			errContains: "access denied to project 'SECRET'",
		},
		{
			name:        "unauthorized",
			apiError:    &jira.APIError{StatusCode: 401},
			projectKey:  "TEST",
			errContains: "authentication failed - please check your API credentials",
		},
		{
			name:        "rate limited",
			apiError:    &jira.APIError{StatusCode: 429},
			projectKey:  "TEST",
			errContains: "Jira API rate limit exceeded - please try again later",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Reset mock
			mockAPI.ExpectedCalls = nil

			mockAPI.On("GetUserInfo", ctx).Return(&jira.UserInfo{TimeZone: "UTC"}, nil)
			mockAPI.On("SearchAllIssues", ctx, "project = "+tt.projectKey+" AND timespent > 0").Return(nil, tt.apiError)

			result, err := service.GetProjectTimeTracking(ctx, tt.projectKey, "2023-12-01", false)

			assert.Error(t, err)
			assert.Contains(t, err.Error(), tt.errContains)
			assert.Nil(t, result)

			mockAPI.AssertExpectations(t)
		})
	}
}

func TestTimeTrackingService_GetTimeTrackingSummary(t *testing.T) {
	mockAPI := &MockAPIClient{}
	service := jira.NewTimeTrackingService(mockAPI)
	ctx := context.Background()

	// Mock user timezone
	mockAPI.On("GetUserInfo", ctx).Return(&jira.UserInfo{
		TimeZone: "UTC",
	}, nil)

	// Mock issues
	issues := []jira.Issue{
		{
			ID:  "10001",
			Key: "TEST-1",
			Fields: jira.Fields{
				Summary: "Test issue 1",
			},
		},
	}

	mockAPI.On("SearchAllIssues", ctx, "project = TEST AND timespent > 0").Return(issues, nil)

	// Mock worklogs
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
	}

	mockAPI.On("GetAllIssueWorklogs", ctx, "TEST-1").Return(worklogs, nil)

	result, err := service.GetTimeTrackingSummary(ctx, "TEST", "2023-12-01")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "TEST", result.Project)
	assert.Equal(t, "2023-12-01", result.Date)
	assert.Equal(t, "UTC", result.Timezone)
	assert.Equal(t, "2h", result.TotalTime)
	assert.Equal(t, 7200, result.TotalSeconds)
	assert.False(t, result.NoDataFound)
	assert.Len(t, result.Users, 1)

	user := result.Users[0]
	assert.Equal(t, "user1@example.com", user.UserEmail)
	assert.Equal(t, "User One", user.UserName)
	assert.Equal(t, "2h", user.TotalTime)
	assert.Equal(t, 7200, user.TotalSeconds)

	mockAPI.AssertExpectations(t)
}

func TestTimeTrackingService_GetDetailedTimeTracking(t *testing.T) {
	mockAPI := &MockAPIClient{}
	service := jira.NewTimeTrackingService(mockAPI)
	ctx := context.Background()

	// Mock user timezone
	mockAPI.On("GetUserInfo", ctx).Return(&jira.UserInfo{
		TimeZone: "UTC",
	}, nil)

	// Mock issues
	issues := []jira.Issue{
		{
			ID:  "10001",
			Key: "TEST-1",
			Fields: jira.Fields{
				Summary: "Test issue 1",
			},
		},
	}

	mockAPI.On("SearchAllIssues", ctx, "project = TEST AND timespent > 0").Return(issues, nil)

	// Mock worklogs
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
	}

	mockAPI.On("GetAllIssueWorklogs", ctx, "TEST-1").Return(worklogs, nil)

	result, err := service.GetDetailedTimeTracking(ctx, "TEST", "2023-12-01")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "TEST", result.Project)
	assert.Equal(t, "2023-12-01", result.Date)
	assert.False(t, result.NoDataFound)
	assert.Len(t, result.Users, 1)

	user := result.Users[0]
	assert.Equal(t, "user1@example.com", user.UserEmail)
	assert.Equal(t, "User One", user.UserName)
	assert.Equal(t, "2h", user.TotalTime)
	assert.Equal(t, 7200, user.TotalSeconds)
	assert.Len(t, user.Issues, 1)

	issue := user.Issues[0]
	assert.Equal(t, "TEST-1", issue.IssueKey)
	assert.Equal(t, "Test issue 1", issue.IssueSummary)
	assert.Equal(t, "2h", issue.TotalTime)
	assert.Equal(t, 7200, issue.TotalSeconds)

	mockAPI.AssertExpectations(t)
}

func TestTimeTrackingService_FilterUsersByEmailPattern(t *testing.T) {
	mockAPI := &MockAPIClient{}
	service := jira.NewTimeTrackingService(mockAPI)

	// Create test result
	result := &jira.ProjectTimeTrackingResult{
		Project:      "TEST",
		Date:         "2023-12-01",
		Timezone:     "UTC",
		TotalTime:    4 * time.Hour,
		TotalSeconds: 14400,
		Users: []jira.UserTimeEntry{
			{
				User: jira.User{
					EmailAddress: "john.doe@example.com",
					DisplayName:  "John Doe",
				},
				TotalTime:    2 * time.Hour,
				TotalSeconds: 7200,
				Formatted:    "2h",
			},
			{
				User: jira.User{
					EmailAddress: "jane.smith@example.com",
					DisplayName:  "Jane Smith",
				},
				TotalTime:    2 * time.Hour,
				TotalSeconds: 7200,
				Formatted:    "2h",
			},
		},
		Formatted: "4h",
	}

	tests := []struct {
		name           string
		pattern        string
		expectedUsers  int
		expectedEmails []string
		expectedTotal  string
	}{
		{
			name:           "no filter",
			pattern:        "",
			expectedUsers:  2,
			expectedEmails: []string{"john.doe@example.com", "jane.smith@example.com"},
			expectedTotal:  "4h",
		},
		{
			name:           "filter by john",
			pattern:        "john",
			expectedUsers:  1,
			expectedEmails: []string{"john.doe@example.com"},
			expectedTotal:  "2h",
		},
		{
			name:           "filter by Smith",
			pattern:        "Smith",
			expectedUsers:  1,
			expectedEmails: []string{"jane.smith@example.com"},
			expectedTotal:  "2h",
		},
		{
			name:           "no matches",
			pattern:        "nonexistent",
			expectedUsers:  0,
			expectedEmails: []string{},
			expectedTotal:  "0m",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filtered := service.FilterUsersByEmailPattern(result, tt.pattern)

			assert.Equal(t, tt.expectedUsers, len(filtered.Users))
			assert.Equal(t, tt.expectedTotal, filtered.Formatted)

			for i, expectedEmail := range tt.expectedEmails {
				assert.Equal(t, expectedEmail, filtered.Users[i].User.EmailAddress)
			}

			if len(filtered.Users) == 0 {
				assert.True(t, filtered.NoDataFound)
			}
		})
	}
}

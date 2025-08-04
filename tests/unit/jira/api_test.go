package jira

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/artembykov/jira_day_tracking/internal/jira"
)

func TestNewJiraAPI(t *testing.T) {
	client, err := jira.NewClient(jira.ClientConfig{
		BaseURL:  "https://example.atlassian.net",
		Email:    "test@example.com",
		APIToken: "token123",
	})
	require.NoError(t, err)

	api := jira.NewJiraAPI(client)
	assert.NotNil(t, api)
}

func TestJiraAPI_GetUserInfo(t *testing.T) {
	tests := []struct {
		name           string
		responseStatus int
		responseBody   interface{}
		wantErr        bool
		errContains    string
	}{
		{
			name:           "successful response",
			responseStatus: http.StatusOK,
			responseBody: map[string]interface{}{
				"accountId":    "user123",
				"emailAddress": "test@example.com",
				"displayName":  "Test User",
				"timeZone":     "Europe/Moscow",
				"locale":       "en_US",
			},
			wantErr: false,
		},
		{
			name:           "unauthorized",
			responseStatus: http.StatusUnauthorized,
			responseBody: map[string]interface{}{
				"errorMessages": []string{"Invalid credentials"},
			},
			wantErr:     true,
			errContains: "user info request failed",
		},
		{
			name:           "invalid JSON response",
			responseStatus: http.StatusOK,
			responseBody:   "invalid json",
			wantErr:        true,
			errContains:    "failed to decode user profile",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "/rest/api/3/myself", r.URL.Path)

				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.responseStatus)

				if bodyStr, ok := tt.responseBody.(string); ok {
					w.Write([]byte(bodyStr))
				} else {
					json.NewEncoder(w).Encode(tt.responseBody)
				}
			}))
			defer server.Close()

			client, err := jira.NewClient(jira.ClientConfig{
				BaseURL:  server.URL,
				Email:    "test@example.com",
				APIToken: "token123",
			})
			require.NoError(t, err)

			api := jira.NewJiraAPI(client)
			ctx := context.Background()

			userInfo, err := api.GetUserInfo(ctx)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errContains)
				assert.Nil(t, userInfo)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, userInfo)
				assert.Equal(t, "user123", userInfo.AccountID)
				assert.Equal(t, "test@example.com", userInfo.EmailAddress)
				assert.Equal(t, "Test User", userInfo.DisplayName)
				assert.Equal(t, "Europe/Moscow", userInfo.TimeZone)
				assert.Equal(t, "en_US", userInfo.Locale)
			}
		})
	}
}

func TestJiraAPI_GetJiraConfiguration(t *testing.T) {
	tests := []struct {
		name           string
		responseStatus int
		responseBody   interface{}
		wantErr        bool
		errContains    string
	}{
		{
			name:           "successful response",
			responseStatus: http.StatusOK,
			responseBody: map[string]interface{}{
				"timeTrackingConfiguration": map[string]interface{}{
					"workingHoursPerDay": 8.0,
					"workingDaysPerWeek": 5.0,
					"timeFormat":         "pretty",
					"defaultUnit":        "hour",
					"timeZone":           "UTC",
				},
			},
			wantErr: false,
		},
		{
			name:           "forbidden",
			responseStatus: http.StatusForbidden,
			responseBody: map[string]interface{}{
				"errorMessages": []string{"Access denied"},
			},
			wantErr:     true,
			errContains: "configuration request failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "/rest/api/3/configuration", r.URL.Path)

				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.responseStatus)
				json.NewEncoder(w).Encode(tt.responseBody)
			}))
			defer server.Close()

			client, err := jira.NewClient(jira.ClientConfig{
				BaseURL:  server.URL,
				Email:    "test@example.com",
				APIToken: "token123",
			})
			require.NoError(t, err)

			api := jira.NewJiraAPI(client)
			ctx := context.Background()

			config, err := api.GetJiraConfiguration(ctx)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errContains)
				assert.Nil(t, config)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, config)
				assert.Equal(t, 8.0, config.TimeTrackingConfiguration.WorkingHoursPerDay)
				assert.Equal(t, 5.0, config.TimeTrackingConfiguration.WorkingDaysPerWeek)
				assert.Equal(t, "pretty", config.TimeTrackingConfiguration.TimeFormat)
				assert.Equal(t, "hour", config.TimeTrackingConfiguration.DefaultUnit)
				assert.Equal(t, "UTC", config.TimeTrackingConfiguration.TimeZone)
			}
		})
	}
}

func TestJiraAPI_SearchIssues(t *testing.T) {
	tests := []struct {
		name           string
		responseStatus int
		responseBody   interface{}
		jql            string
		startAt        int
		maxResults     int
		wantErr        bool
		errContains    string
	}{
		{
			name:           "successful search",
			responseStatus: http.StatusOK,
			responseBody: map[string]interface{}{
				"startAt":    0,
				"maxResults": 50,
				"total":      2,
				"issues": []map[string]interface{}{
					{
						"id":  "10001",
						"key": "TEST-1",
						"fields": map[string]interface{}{
							"summary": "Test issue 1",
							"status": map[string]interface{}{
								"id":   "10000",
								"name": "Open",
							},
							"project": map[string]interface{}{
								"id":   "10000",
								"key":  "TEST",
								"name": "Test Project",
							},
							"issuetype": map[string]interface{}{
								"id":   "10001",
								"name": "Task",
							},
							"timetracking": map[string]interface{}{
								"timeSpent":         "2h 30m",
								"timeSpentSeconds":  9000,
								"originalEstimate":  "4h",
								"remainingEstimate": "1h 30m",
							},
						},
					},
				},
			},
			jql:        "project = \"TEST\"",
			startAt:    0,
			maxResults: 50,
			wantErr:    false,
		},
		{
			name:           "project not found",
			responseStatus: http.StatusNotFound,
			responseBody: map[string]interface{}{
				"errorMessages": []string{"Project not found"},
			},
			jql:         "project = \"NOTFOUND\"",
			startAt:     0,
			maxResults:  50,
			wantErr:     true,
			errContains: "project not found or access denied",
		},
		{
			name:           "access denied",
			responseStatus: http.StatusForbidden,
			responseBody: map[string]interface{}{
				"errorMessages": []string{"Access denied"},
			},
			jql:         "project = \"SECRET\"",
			startAt:     0,
			maxResults:  50,
			wantErr:     true,
			errContains: "access denied to project",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "/rest/api/3/search", r.URL.Path)

				// Verify query parameters
				query := r.URL.Query()
				assert.Equal(t, tt.jql, query.Get("jql"))
				assert.Equal(t, "0", query.Get("startAt"))
				assert.Equal(t, "50", query.Get("maxResults"))
				assert.Contains(t, query.Get("fields"), "id,key,summary")

				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.responseStatus)
				json.NewEncoder(w).Encode(tt.responseBody)
			}))
			defer server.Close()

			client, err := jira.NewClient(jira.ClientConfig{
				BaseURL:  server.URL,
				Email:    "test@example.com",
				APIToken: "token123",
			})
			require.NoError(t, err)

			api := jira.NewJiraAPI(client)
			ctx := context.Background()

			result, err := api.SearchIssues(ctx, tt.jql, tt.startAt, tt.maxResults)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errContains)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, 0, result.StartAt)
				assert.Equal(t, 50, result.MaxResults)
				assert.Equal(t, 2, result.Total)
				assert.Len(t, result.Issues, 1)

				issue := result.Issues[0]
				assert.Equal(t, "10001", issue.ID)
				assert.Equal(t, "TEST-1", issue.Key)
				assert.Equal(t, "Test issue 1", issue.Fields.Summary)
				assert.Equal(t, "Open", issue.Fields.Status.Name)
				assert.Equal(t, "TEST", issue.Fields.Project.Key)
				if issue.Fields.TimeTracking != nil {
					assert.Equal(t, "2h 30m", issue.Fields.TimeTracking.TimeSpent)
					assert.Equal(t, 9000, issue.Fields.TimeTracking.TimeSpentSeconds)
				}
			}
		})
	}
}

func TestJiraAPI_GetIssueWorklogs(t *testing.T) {
	tests := []struct {
		name           string
		responseStatus int
		responseBody   interface{}
		issueKey       string
		startAt        int
		maxResults     int
		wantErr        bool
		errContains    string
	}{
		{
			name:           "successful worklog retrieval",
			responseStatus: http.StatusOK,
			responseBody: map[string]interface{}{
				"startAt":    0,
				"maxResults": 50,
				"total":      1,
				"worklogs": []map[string]interface{}{
					{
						"id":      "10000",
						"issueId": "10001",
						"author": map[string]interface{}{
							"accountId":    "user123",
							"emailAddress": "test@example.com",
							"displayName":  "Test User",
						},
						"updateAuthor": map[string]interface{}{
							"accountId":    "user123",
							"emailAddress": "test@example.com",
							"displayName":  "Test User",
						},
						"comment":          "Fixed the bug",
						"created":          "2023-12-01T10:00:00.000+0000",
						"updated":          "2023-12-01T10:00:00.000+0000",
						"started":          "2023-12-01T09:00:00.000+0000",
						"timeSpent":        "2h",
						"timeSpentSeconds": 7200,
					},
				},
			},
			issueKey:   "TEST-1",
			startAt:    0,
			maxResults: 50,
			wantErr:    false,
		},
		{
			name:           "issue not found",
			responseStatus: http.StatusNotFound,
			responseBody: map[string]interface{}{
				"errorMessages": []string{"Issue not found"},
			},
			issueKey:    "NOTFOUND-1",
			startAt:     0,
			maxResults:  50,
			wantErr:     true,
			errContains: "issue NOTFOUND-1 not found or access denied",
		},
		{
			name:           "access denied to issue",
			responseStatus: http.StatusForbidden,
			responseBody: map[string]interface{}{
				"errorMessages": []string{"Access denied"},
			},
			issueKey:    "SECRET-1",
			startAt:     0,
			maxResults:  50,
			wantErr:     true,
			errContains: "access denied to issue SECRET-1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				expectedPath := "/rest/api/3/issue/" + tt.issueKey + "/worklog"
				assert.Equal(t, expectedPath, r.URL.Path)

				// Verify query parameters
				query := r.URL.Query()
				assert.Equal(t, "0", query.Get("startAt"))
				assert.Equal(t, "50", query.Get("maxResults"))

				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.responseStatus)
				json.NewEncoder(w).Encode(tt.responseBody)
			}))
			defer server.Close()

			client, err := jira.NewClient(jira.ClientConfig{
				BaseURL:  server.URL,
				Email:    "test@example.com",
				APIToken: "token123",
			})
			require.NoError(t, err)

			api := jira.NewJiraAPI(client)
			ctx := context.Background()

			result, err := api.GetIssueWorklogs(ctx, tt.issueKey, tt.startAt, tt.maxResults)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errContains)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, 0, result.StartAt)
				assert.Equal(t, 50, result.MaxResults)
				assert.Equal(t, 1, result.Total)
				assert.Len(t, result.Worklogs, 1)

				worklog := result.Worklogs[0]
				assert.Equal(t, "10000", worklog.ID)
				assert.Equal(t, "10001", worklog.IssueID)
				assert.Equal(t, "user123", worklog.Author.AccountID)
				assert.Equal(t, "test@example.com", worklog.Author.EmailAddress)
				assert.Equal(t, "Test User", worklog.Author.DisplayName)
				assert.Equal(t, "Fixed the bug", worklog.Comment.String())
				assert.Equal(t, "2h", worklog.TimeSpent)
				assert.Equal(t, 7200, worklog.TimeSpentSeconds)

				// Check that times were parsed correctly
				expectedTime := time.Date(2023, 12, 1, 10, 0, 0, 0, time.UTC)
				assert.Equal(t, expectedTime, worklog.Created.Time())
				assert.Equal(t, expectedTime, worklog.Updated.Time())

				expectedStartTime := time.Date(2023, 12, 1, 9, 0, 0, 0, time.UTC)
				assert.Equal(t, expectedStartTime, worklog.Started.Time())
			}
		})
	}
}

func TestBuildProjectJQL(t *testing.T) {
	tests := []struct {
		name       string
		projectKey string
		expected   string
	}{
		{
			name:       "simple project key",
			projectKey: "TEST",
			expected:   "project = \"TEST\"",
		},
		{
			name:       "project key with numbers",
			projectKey: "PROJ123",
			expected:   "project = \"PROJ123\"",
		},
		{
			name:       "reserved JQL word",
			projectKey: "AS",
			expected:   "project = \"AS\"",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := jira.BuildProjectJQL(tt.projectKey)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestBuildProjectWithTimeTrackingJQL(t *testing.T) {
	tests := []struct {
		name       string
		projectKey string
		expected   string
	}{
		{
			name:       "project with time tracking",
			projectKey: "TEST",
			expected:   "project = \"TEST\" AND timespent > 0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := jira.BuildProjectWithTimeTrackingJQL(tt.projectKey)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestBuildProjectWorklogUpdatedJQL(t *testing.T) {
	startDate := time.Date(2023, 12, 1, 0, 0, 0, 0, time.UTC)
	endDate := time.Date(2023, 12, 1, 23, 59, 59, 0, time.UTC)

	result := jira.BuildProjectWorklogUpdatedJQL("TEST", startDate, endDate)
	expected := "project = \"TEST\" AND worklogDate >= 2023-12-01 AND worklogDate <= 2023-12-01"
	assert.Equal(t, expected, result)
}

func TestValidateProjectKey(t *testing.T) {
	tests := []struct {
		name       string
		projectKey string
		wantErr    bool
		errMsg     string
	}{
		{
			name:       "valid project key",
			projectKey: "TEST",
			wantErr:    false,
		},
		{
			name:       "valid project key with numbers",
			projectKey: "PROJ123",
			wantErr:    false,
		},
		{
			name:       "valid project key with underscore",
			projectKey: "PROJ_TEST",
			wantErr:    false,
		},
		{
			name:       "empty project key",
			projectKey: "",
			wantErr:    true,
			errMsg:     "project key cannot be empty",
		},
		{
			name:       "too short project key",
			projectKey: "T",
			wantErr:    true,
			errMsg:     "project key must be between 2-10 characters",
		},
		{
			name:       "too long project key",
			projectKey: "TOOLONGNAME",
			wantErr:    true,
			errMsg:     "project key must be between 2-10 characters",
		},
		{
			name:       "lowercase project key",
			projectKey: "test",
			wantErr:    true,
			errMsg:     "project key can only contain uppercase letters, numbers, and underscores",
		},
		{
			name:       "project key with special characters",
			projectKey: "TEST-123",
			wantErr:    true,
			errMsg:     "project key can only contain uppercase letters, numbers, and underscores",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := jira.ValidateProjectKey(tt.projectKey)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestParseTimeSpent(t *testing.T) {
	tests := []struct {
		name      string
		timeSpent string
		expected  time.Duration
		wantErr   bool
	}{
		{
			name:      "empty string",
			timeSpent: "",
			expected:  0,
			wantErr:   false,
		},
		{
			name:      "minutes only",
			timeSpent: "30m",
			expected:  30 * time.Minute,
			wantErr:   false,
		},
		{
			name:      "hours only",
			timeSpent: "2h",
			expected:  2 * time.Hour,
			wantErr:   false,
		},
		{
			name:      "hours and minutes",
			timeSpent: "2h 30m",
			expected:  2*time.Hour + 30*time.Minute,
			wantErr:   false,
		},
		{
			name:      "days only",
			timeSpent: "1d",
			expected:  8 * time.Hour, // 1 day = 8 hours
			wantErr:   false,
		},
		{
			name:      "days, hours and minutes",
			timeSpent: "1d 2h 30m",
			expected:  10*time.Hour + 30*time.Minute, // 8h + 2h + 30m
			wantErr:   false,
		},
		{
			name:      "mixed case",
			timeSpent: "2H 30M",
			expected:  2*time.Hour + 30*time.Minute,
			wantErr:   false,
		},
		{
			name:      "extra spaces",
			timeSpent: "  2h   30m  ",
			expected:  2*time.Hour + 30*time.Minute,
			wantErr:   false,
		},
		{
			name:      "invalid format",
			timeSpent: "2x",
			expected:  0,
			wantErr:   true,
		},
		{
			name:      "invalid number",
			timeSpent: "abch",
			expected:  0,
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := jira.ParseTimeSpent(tt.timeSpent)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}

func TestFormatDuration(t *testing.T) {
	tests := []struct {
		name     string
		duration time.Duration
		expected string
	}{
		{
			name:     "zero duration",
			duration: 0,
			expected: "0m",
		},
		{
			name:     "minutes only",
			duration: 30 * time.Minute,
			expected: "30m",
		},
		{
			name:     "hours only",
			duration: 2 * time.Hour,
			expected: "2h",
		},
		{
			name:     "hours and minutes",
			duration: 2*time.Hour + 30*time.Minute,
			expected: "2h 30m",
		},
		{
			name:     "1 minute",
			duration: 1 * time.Minute,
			expected: "1m",
		},
		{
			name:     "1 hour",
			duration: 1 * time.Hour,
			expected: "1h",
		},
		{
			name:     "complex duration",
			duration: 8*time.Hour + 45*time.Minute,
			expected: "8h 45m",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := jira.FormatDuration(tt.duration)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestJiraAPI_GetAllIssueWorklogs(t *testing.T) {
	callCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++

		query := r.URL.Query()
		startAt := query.Get("startAt")

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		var response map[string]interface{}
		if startAt == "0" {
			// First page
			response = map[string]interface{}{
				"startAt":    0,
				"maxResults": 2,
				"total":      3,
				"worklogs": []map[string]interface{}{
					{
						"id":               "1",
						"issueId":          "10001",
						"timeSpent":        "1h",
						"timeSpentSeconds": 3600,
						"author": map[string]interface{}{
							"accountId":    "user1",
							"emailAddress": "user1@example.com",
							"displayName":  "User 1",
						},
					},
					{
						"id":               "2",
						"issueId":          "10001",
						"timeSpent":        "2h",
						"timeSpentSeconds": 7200,
						"author": map[string]interface{}{
							"accountId":    "user2",
							"emailAddress": "user2@example.com",
							"displayName":  "User 2",
						},
					},
				},
			}
		} else {
			// Second page
			response = map[string]interface{}{
				"startAt":    2,
				"maxResults": 2,
				"total":      3,
				"worklogs": []map[string]interface{}{
					{
						"id":               "3",
						"issueId":          "10001",
						"timeSpent":        "30m",
						"timeSpentSeconds": 1800,
						"author": map[string]interface{}{
							"accountId":    "user3",
							"emailAddress": "user3@example.com",
							"displayName":  "User 3",
						},
					},
				},
			}
		}

		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client, err := jira.NewClient(jira.ClientConfig{
		BaseURL:  server.URL,
		Email:    "test@example.com",
		APIToken: "token123",
	})
	require.NoError(t, err)

	api := jira.NewJiraAPI(client)
	ctx := context.Background()

	worklogs, err := api.GetAllIssueWorklogs(ctx, "TEST-1")

	assert.NoError(t, err)
	assert.Len(t, worklogs, 3)
	assert.Equal(t, 2, callCount) // Should make 2 API calls for pagination

	// Verify all worklogs are retrieved
	assert.Equal(t, "1", worklogs[0].ID)
	assert.Equal(t, "2", worklogs[1].ID)
	assert.Equal(t, "3", worklogs[2].ID)
}

func TestJiraAPI_SearchAllIssues(t *testing.T) {
	callCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++

		query := r.URL.Query()
		startAt := query.Get("startAt")

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		var response map[string]interface{}
		if startAt == "0" {
			// First page
			response = map[string]interface{}{
				"startAt":    0,
				"maxResults": 1,
				"total":      2,
				"issues": []map[string]interface{}{
					{
						"id":  "10001",
						"key": "TEST-1",
						"fields": map[string]interface{}{
							"summary": "First issue",
						},
					},
				},
			}
		} else {
			// Second page
			response = map[string]interface{}{
				"startAt":    1,
				"maxResults": 1,
				"total":      2,
				"issues": []map[string]interface{}{
					{
						"id":  "10002",
						"key": "TEST-2",
						"fields": map[string]interface{}{
							"summary": "Second issue",
						},
					},
				},
			}
		}

		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client, err := jira.NewClient(jira.ClientConfig{
		BaseURL:  server.URL,
		Email:    "test@example.com",
		APIToken: "token123",
	})
	require.NoError(t, err)

	api := jira.NewJiraAPI(client)
	ctx := context.Background()

	issues, err := api.SearchAllIssues(ctx, "project = TEST")

	assert.NoError(t, err)
	assert.Len(t, issues, 2)
	assert.Equal(t, 2, callCount) // Should make 2 API calls for pagination

	// Verify all issues are retrieved
	assert.Equal(t, "TEST-1", issues[0].Key)
	assert.Equal(t, "TEST-2", issues[1].Key)
}

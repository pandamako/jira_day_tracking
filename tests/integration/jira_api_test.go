//go:build integration
// +build integration

package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/artembykov/jira_day_tracking/internal/jira"
	"github.com/artembykov/jira_day_tracking/internal/logger"
)

// Mock responses for different API endpoints
var (
	mockUserInfoResponse = jira.UserInfo{
		AccountID:    "123456:abcd-efgh-ijkl",
		EmailAddress: "test@company.com",
		DisplayName:  "Test User",
		TimeZone:     "Europe/Moscow",
		Locale:       "en_US",
	}

	mockSearchResponse = jira.SearchResponse{
		Issues: []jira.Issue{
			{
				ID:  "10001",
				Key: "TEST-1",
				Fields: jira.Fields{
					Summary: "Test issue 1",
					Project: jira.Project{
						Key:  "TEST",
						Name: "Test Project",
					},
				},
			},
			{
				ID:  "10002",
				Key: "TEST-2",
				Fields: jira.Fields{
					Summary: "Test issue 2",
					Project: jira.Project{
						Key:  "TEST",
						Name: "Test Project",
					},
				},
			},
		},
		StartAt:    0,
		MaxResults: 50,
		Total:      2,
	}

	mockWorklogResponse = jira.WorklogResponse{
		StartAt:    0,
		MaxResults: 1000,
		Total:      2,
		Worklogs: []jira.Worklog{
			{
				Self:             "https://test.atlassian.net/rest/api/3/issue/10001/worklog/12345",
				Author:           mockUser1,
				Comment:          jira.NewWorklogComment("Working on feature"),
				Started:          "2023-12-01T09:00:00.000+0300",
				TimeSpent:        "4h",
				TimeSpentSeconds: 14400,
				ID:               "12345",
			},
			{
				Self:             "https://test.atlassian.net/rest/api/3/issue/10001/worklog/12346",
				Author:           mockUser2,
				Comment:          jira.NewWorklogComment("Code review"),
				Started:          "2023-12-01T14:00:00.000+0300",
				TimeSpent:        "2h",
				TimeSpentSeconds: 7200,
				ID:               "12346",
			},
		},
	}

	mockUser1 = jira.User{
		AccountID:    "111111:aaaa-bbbb-cccc",
		EmailAddress: "alice@company.com",
		DisplayName:  "Alice Smith",
		TimeZone:     "Europe/Moscow",
	}

	mockUser2 = jira.User{
		AccountID:    "222222:dddd-eeee-ffff",
		EmailAddress: "bob@company.com",
		DisplayName:  "Bob Johnson",
		TimeZone:     "Europe/Moscow",
	}
)

func TestJiraAPIIntegration(t *testing.T) {
	// Setup mock server
	server := setupMockJiraServer(t)
	defer server.Close()

	// Initialize logger for testing
	logger := logger.New()

	// Create Jira client pointing to mock server
	client := jira.NewClient(jira.Config{
		BaseURL:      server.URL,
		APIKey:       "test-api-key",
		Email:        "test@company.com",
		Timeout:      30 * time.Second,
		RetryCount:   3,
		MaxRetryWait: 5 * time.Second,
	}, logger)

	ctx := context.Background()

	t.Run("Full API Integration Flow", func(t *testing.T) {
		// Test 1: Get user info (timezone detection)
		userInfo, err := client.GetUserInfo(ctx)
		require.NoError(t, err)
		assert.Equal(t, "test@company.com", userInfo.EmailAddress)
		assert.Equal(t, "Europe/Moscow", userInfo.TimeZone)
		assert.Equal(t, "Test User", userInfo.DisplayName)

		// Test 2: Search issues for project
		issues, err := client.SearchIssues(ctx, "TEST", "2023-12-01")
		require.NoError(t, err)
		assert.Len(t, issues, 2)
		assert.Equal(t, "TEST-1", issues[0].Key)
		assert.Equal(t, "Test issue 1", issues[0].Fields.Summary)

		// Test 3: Get worklogs for each issue
		worklogs1, err := client.GetIssueWorklogs(ctx, "TEST-1")
		require.NoError(t, err)
		assert.Len(t, worklogs1, 2)
		assert.Equal(t, "alice@company.com", worklogs1[0].Author.EmailAddress)
		assert.Equal(t, 14400, worklogs1[0].TimeSpentSeconds)

		worklogs2, err := client.GetIssueWorklogs(ctx, "TEST-2")
		require.NoError(t, err)
		assert.Len(t, worklogs2, 2) // Mock returns same data for all issues
	})

	t.Run("Timezone Handling Integration", func(t *testing.T) {
		// Test timezone detection and handling
		userInfo, err := client.GetUserInfo(ctx)
		require.NoError(t, err)

		// Create timezone handler
		tzHandler, err := jira.NewTimezoneHandler(userInfo.TimeZone)
		require.NoError(t, err)

		// Test day bounds calculation
		start, end, err := tzHandler.GetDayBounds("2023-12-01")
		require.NoError(t, err)

		// Verify bounds are in correct timezone
		moscowLocation, _ := time.LoadLocation("Europe/Moscow")
		expectedStart := time.Date(2023, 12, 1, 0, 0, 0, 0, moscowLocation)
		expectedEnd := time.Date(2023, 12, 1, 23, 59, 59, 999999999, moscowLocation)

		assert.True(t, start.Equal(expectedStart))
		assert.True(t, end.Equal(expectedEnd))
	})

	t.Run("Error Handling Integration", func(t *testing.T) {
		// Test API error handling with different status codes
		errorServer := setupErrorJiraServer(t)
		defer errorServer.Close()

		errorClient := jira.NewClient(jira.Config{
			BaseURL:      errorServer.URL,
			APIKey:       "invalid-key",
			Email:        "test@company.com",
			Timeout:      5 * time.Second,
			RetryCount:   2,
			MaxRetryWait: 1 * time.Second,
		}, logger)

		// Test unauthorized error
		_, err := errorClient.GetUserInfo(ctx)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "401")

		// Test project not found
		_, err = errorClient.SearchIssues(ctx, "NOTFOUND", "2023-12-01")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "404")
	})

	t.Run("Performance Integration", func(t *testing.T) {
		// Test performance with multiple concurrent requests
		start := time.Now()

		// Simulate multiple API calls
		for i := 0; i < 5; i++ {
			_, err := client.GetUserInfo(ctx)
			require.NoError(t, err)

			_, err = client.SearchIssues(ctx, "TEST", "2023-12-01")
			require.NoError(t, err)
		}

		duration := time.Since(start)
		// Should complete within reasonable time (accounting for mock server delays)
		assert.Less(t, duration, 10*time.Second)
	})
}

func TestTimeTrackingServiceIntegration(t *testing.T) {
	// Setup mock server
	server := setupMockJiraServer(t)
	defer server.Close()

	// Initialize logger
	logger := logger.New()

	// Create service with mock client
	client := jira.NewClient(jira.Config{
		BaseURL:      server.URL,
		APIKey:       "test-api-key",
		Email:        "test@company.com",
		Timeout:      30 * time.Second,
		RetryCount:   3,
		MaxRetryWait: 5 * time.Second,
	}, logger)

	service := jira.NewTimeTrackingService(client, logger)
	ctx := context.Background()

	t.Run("Complete Time Tracking Flow", func(t *testing.T) {
		// Test complete flow from project query to aggregated results
		result, err := service.GetProjectTimeTracking(ctx, "TEST", "2023-12-01", false)
		require.NoError(t, err)

		assert.Equal(t, "TEST", result.Project)
		assert.Equal(t, "2023-12-01", result.Date)
		assert.NotEmpty(t, result.Timezone)
		assert.Len(t, result.Users, 2) // Should have 2 users from mock data

		// Verify users are sorted by email
		assert.Equal(t, "alice@company.com", result.Users[0].User.EmailAddress)
		assert.Equal(t, "bob@company.com", result.Users[1].User.EmailAddress)

		// Verify time formatting
		assert.Regexp(t, `^\d+h( \d+m)?$`, result.Users[0].Formatted)
		assert.Greater(t, result.Users[0].TotalSeconds, 0)
	})

	t.Run("Summary vs Detailed Mode", func(t *testing.T) {
		// Test summary mode
		summary, err := service.GetTimeTrackingSummary(ctx, "TEST", "2023-12-01")
		require.NoError(t, err)
		assert.NotNil(t, summary)
		assert.Len(t, summary.Users, 2)

		// Test detailed mode
		detailed, err := service.GetDetailedTimeTracking(ctx, "TEST", "2023-12-01")
		require.NoError(t, err)
		assert.NotNil(t, detailed)
		assert.Len(t, detailed.Users, 2)

		// Detailed should have issue breakdown
		for _, user := range detailed.Users {
			assert.NotEmpty(t, user.Issues)
		}
	})

	t.Run("No Data Scenarios", func(t *testing.T) {
		// Setup server that returns no issues
		emptyServer := setupEmptyJiraServer(t)
		defer emptyServer.Close()

		emptyClient := jira.NewClient(jira.Config{
			BaseURL:      emptyServer.URL,
			APIKey:       "test-api-key",
			Email:        "test@company.com",
			Timeout:      30 * time.Second,
			RetryCount:   3,
			MaxRetryWait: 5 * time.Second,
		}, logger)

		emptyService := jira.NewTimeTrackingService(emptyClient, logger)

		result, err := emptyService.GetProjectTimeTracking(ctx, "EMPTY", "2023-12-01", false)
		require.NoError(t, err)
		assert.True(t, result.NoDataFound)
		assert.Empty(t, result.Users)
	})
}

// Helper functions for setting up mock servers

func setupMockJiraServer(t *testing.T) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Basic auth check
		if auth := r.Header.Get("Authorization"); auth == "" {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"errorMessages":["Authentication required"]}`))
			return
		}

		w.Header().Set("Content-Type", "application/json")

		switch {
		case strings.Contains(r.URL.Path, "/rest/api/3/myself"):
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(mockUserInfoResponse)

		case strings.Contains(r.URL.Path, "/rest/api/3/search"):
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(mockSearchResponse)

		case strings.Contains(r.URL.Path, "/worklog"):
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(mockWorklogResponse)

		case strings.Contains(r.URL.Path, "/rest/api/3/configuration"):
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"timeTrackingConfiguration":{"workingHoursPerDay":8.0,"workingDaysPerWeek":5.0}}`))

		default:
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(`{"errorMessages":["Not Found"]}`))
		}
	}))
}

func setupErrorJiraServer(t *testing.T) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		switch {
		case strings.Contains(r.URL.Path, "/rest/api/3/myself"):
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"errorMessages":["Invalid credentials"]}`))

		case strings.Contains(r.URL.Path, "/rest/api/3/search"):
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(`{"errorMessages":["Project not found"]}`))

		case strings.Contains(r.URL.Path, "/worklog"):
			w.WriteHeader(http.StatusForbidden)
			w.Write([]byte(`{"errorMessages":["Access denied"]}`))

		default:
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(`{"errorMessages":["Internal server error"]}`))
		}
	}))
}

func setupEmptyJiraServer(t *testing.T) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		switch {
		case strings.Contains(r.URL.Path, "/rest/api/3/myself"):
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(mockUserInfoResponse)

		case strings.Contains(r.URL.Path, "/rest/api/3/search"):
			w.WriteHeader(http.StatusOK)
			emptyResponse := jira.SearchResponse{
				Issues:     []jira.Issue{},
				StartAt:    0,
				MaxResults: 50,
				Total:      0,
			}
			json.NewEncoder(w).Encode(emptyResponse)

		default:
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(`{"errorMessages":["Not Found"]}`))
		}
	}))
}

// Benchmark tests for integration performance
func BenchmarkJiraAPIIntegration(b *testing.B) {
	server := setupMockJiraServer(nil)
	defer server.Close()

	logger := logger.New()
	client := jira.NewClient(jira.Config{
		BaseURL:      server.URL,
		APIKey:       "test-api-key",
		Email:        "test@company.com",
		Timeout:      30 * time.Second,
		RetryCount:   3,
		MaxRetryWait: 5 * time.Second,
	}, logger)

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := client.GetUserInfo(ctx)
		if err != nil {
			b.Fatal(err)
		}

		_, err = client.SearchIssues(ctx, "TEST", "2023-12-01")
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkTimeTrackingServiceIntegration(b *testing.B) {
	server := setupMockJiraServer(nil)
	defer server.Close()

	logger := logger.New()
	client := jira.NewClient(jira.Config{
		BaseURL:      server.URL,
		APIKey:       "test-api-key",
		Email:        "test@company.com",
		Timeout:      30 * time.Second,
		RetryCount:   3,
		MaxRetryWait: 5 * time.Second,
	}, logger)

	service := jira.NewTimeTrackingService(client, logger)
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := service.GetProjectTimeTracking(ctx, "TEST", "2023-12-01", false)
		if err != nil {
			b.Fatal(err)
		}
	}
}

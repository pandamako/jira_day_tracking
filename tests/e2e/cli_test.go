//go:build e2e
// +build e2e

package e2e

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/artembykov/jira_day_tracking/internal/jira"
	"github.com/artembykov/jira_day_tracking/pkg/types"
)

const (
	testBinaryName = "jira-tracker-test"
	testAPIKey     = "ATATT3xFfGF0T-test-key"
	testEmail      = "test@company.com"
	testProject    = "TEST"
	testDate       = "2023-12-01"
)

var (
	mockUserInfo = jira.UserInfo{
		AccountID:    "123456:abcd-efgh-ijkl",
		EmailAddress: testEmail,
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
					Summary: "Implement user authentication",
					Project: jira.Project{
						Key:  testProject,
						Name: "Test Project",
					},
				},
			},
			{
				ID:  "10002",
				Key: "TEST-2",
				Fields: jira.Fields{
					Summary: "Fix database connection issue",
					Project: jira.Project{
						Key:  testProject,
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
		Total:      3,
		Worklogs: []jira.Worklog{
			{
				Self:             "https://test.atlassian.net/rest/api/3/issue/10001/worklog/12345",
				Author:           mockUser1,
				Comment:          jira.NewWorklogComment("Working on authentication logic"),
				Started:          "2023-12-01T09:00:00.000+0300",
				TimeSpent:        "4h",
				TimeSpentSeconds: 14400,
				ID:               "12345",
			},
			{
				Self:             "https://test.atlassian.net/rest/api/3/issue/10001/worklog/12346",
				Author:           mockUser2,
				Comment:          jira.NewWorklogComment("Code review and testing"),
				Started:          "2023-12-01T14:00:00.000+0300",
				TimeSpent:        "2h 30m",
				TimeSpentSeconds: 9000,
				ID:               "12346",
			},
			{
				Self:             "https://test.atlassian.net/rest/api/3/issue/10002/worklog/12347",
				Author:           mockUser1,
				Comment:          jira.NewWorklogComment("Database troubleshooting"),
				Started:          "2023-12-01T16:00:00.000+0300",
				TimeSpent:        "1h 30m",
				TimeSpentSeconds: 5400,
				ID:               "12347",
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

func TestMain(m *testing.M) {
	// Build the CLI binary for testing
	err := buildTestBinary()
	if err != nil {
		fmt.Printf("Failed to build test binary: %v\n", err)
		os.Exit(1)
	}

	// Run tests
	code := m.Run()

	// Clean up
	cleanupTestBinary()

	os.Exit(code)
}

func TestCLI_BasicUsage(t *testing.T) {
	server := setupMockJiraServer(t)
	defer server.Close()

	tests := []struct {
		name           string
		args           []string
		expectedOutput []string
		expectedError  bool
	}{
		{
			name: "help command",
			args: []string{"--help"},
			expectedOutput: []string{
				"Jira Day Tracking",
				"Usage:",
				"--base-url",
				"--api-key",
				"--email",
				"--project",
				"--date",
			},
			expectedError: false,
		},
		{
			name:           "version command (if implemented)",
			args:           []string{"--version"},
			expectedOutput: []string{
				// Expected version output
			},
			expectedError: false,
		},
		{
			name: "missing required arguments",
			args: []string{},
			expectedOutput: []string{
				"Error:",
			},
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output, err := runCLI(tt.args...)

			if tt.expectedError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			for _, expected := range tt.expectedOutput {
				if expected != "" {
					assert.Contains(t, output, expected)
				}
			}
		})
	}
}

func TestCLI_TableOutput(t *testing.T) {
	server := setupMockJiraServer(t)
	defer server.Close()

	t.Run("summary table output", func(t *testing.T) {
		args := []string{
			"--base-url", server.URL,
			"--api-key", testAPIKey,
			"--email", testEmail,
			"--project", testProject,
			"--date", testDate,
			"--format", "table",
		}

		output, err := runCLI(args...)
		require.NoError(t, err)

		// Check header information
		assert.Contains(t, output, fmt.Sprintf("Project: %s", testProject))
		assert.Contains(t, output, fmt.Sprintf("Date: %s", testDate))
		assert.Contains(t, output, "Total Issues: 2")

		// Check table headers
		assert.Contains(t, output, "USER EMAIL")
		assert.Contains(t, output, "USER NAME")
		assert.Contains(t, output, "TOTAL TIME")

		// Check user data (should be sorted by email)
		assert.Contains(t, output, "alice@company.com")
		assert.Contains(t, output, "Alice Smith")
		assert.Contains(t, output, "bob@company.com")
		assert.Contains(t, output, "Bob Johnson")

		// Check time formatting (e.g., "5h 30m")
		assert.Regexp(t, `\d+h( \d+m)?`, output)

		// Check total time
		assert.Contains(t, output, "TOTAL PROJECT TIME:")
	})

	t.Run("detailed table output", func(t *testing.T) {
		args := []string{
			"--base-url", server.URL,
			"--api-key", testAPIKey,
			"--email", testEmail,
			"--project", testProject,
			"--date", testDate,
			"--format", "table",
			"--detailed",
		}

		output, err := runCLI(args...)
		require.NoError(t, err)

		// Check detailed format with issue breakdown
		assert.Contains(t, output, "=== alice@company.com")
		assert.Contains(t, output, "TEST-1")
		assert.Contains(t, output, "Implement user authentication")
		assert.Contains(t, output, "TEST-2")
		assert.Contains(t, output, "Fix database connection issue")

		// Check individual issue times
		assert.Regexp(t, `TEST-\d+\s+.*\s+\d+h( \d+m)?`, output)
	})
}

func TestCLI_JSONOutput(t *testing.T) {
	server := setupMockJiraServer(t)
	defer server.Close()

	t.Run("summary JSON output", func(t *testing.T) {
		args := []string{
			"--base-url", server.URL,
			"--api-key", testAPIKey,
			"--email", testEmail,
			"--project", testProject,
			"--date", testDate,
			"--format", "json",
		}

		output, err := runCLI(args...)
		require.NoError(t, err)

		// Parse JSON output
		var summary types.TimeTrackingSummary
		err = json.Unmarshal([]byte(output), &summary)
		require.NoError(t, err)

		// Validate JSON structure
		assert.Equal(t, testProject, summary.Project)
		assert.Equal(t, testDate, summary.Date)
		assert.Len(t, summary.Users, 2)
		assert.Greater(t, summary.TotalSeconds, 0)
		assert.NotEmpty(t, summary.TotalTime)

		// Check users are sorted by email
		assert.Equal(t, "alice@company.com", summary.Users[0].UserEmail)
		assert.Equal(t, "bob@company.com", summary.Users[1].UserEmail)

		// Validate time formatting
		assert.Regexp(t, `^\d+h( \d+m)?$`, summary.Users[0].TotalTime)
	})

	t.Run("detailed JSON output", func(t *testing.T) {
		args := []string{
			"--base-url", server.URL,
			"--api-key", testAPIKey,
			"--email", testEmail,
			"--project", testProject,
			"--date", testDate,
			"--format", "json",
			"--detailed",
		}

		output, err := runCLI(args...)
		require.NoError(t, err)

		// Parse JSON output
		var detailed types.DetailedTimeTracking
		err = json.Unmarshal([]byte(output), &detailed)
		require.NoError(t, err)

		// Validate detailed structure
		assert.Equal(t, testProject, detailed.Project)
		assert.Equal(t, testDate, detailed.Date)
		assert.Len(t, detailed.Users, 2)

		// Check issue breakdown
		for _, user := range detailed.Users {
			assert.NotEmpty(t, user.Issues)
			for _, issue := range user.Issues {
				assert.NotEmpty(t, issue.IssueKey)
				assert.NotEmpty(t, issue.IssueSummary)
				assert.NotEmpty(t, issue.TotalTime)
				assert.Greater(t, issue.TotalSeconds, 0)
			}
		}
	})
}

func TestCLI_ErrorScenarios(t *testing.T) {
	tests := []struct {
		name           string
		setupServer    func() *httptest.Server
		args           []string
		expectedError  string
		expectedOutput []string
	}{
		{
			name: "invalid credentials",
			setupServer: func() *httptest.Server {
				return setupErrorJiraServer(401, "Invalid credentials")
			},
			args: []string{
				"--base-url", "PLACEHOLDER",
				"--api-key", "invalid-key",
				"--email", testEmail,
				"--project", testProject,
				"--date", testDate,
			},
			expectedError:  "401",
			expectedOutput: []string{"Error:", "Invalid credentials"},
		},
		{
			name: "project not found",
			setupServer: func() *httptest.Server {
				return setupErrorJiraServer(404, "Project not found")
			},
			args: []string{
				"--base-url", "PLACEHOLDER",
				"--api-key", testAPIKey,
				"--email", testEmail,
				"--project", "NOTFOUND",
				"--date", testDate,
			},
			expectedError:  "404",
			expectedOutput: []string{"Error:", "Project not found"},
		},
		{
			name: "invalid date format",
			setupServer: func() *httptest.Server {
				return setupMockJiraServer(nil)
			},
			args: []string{
				"--base-url", "PLACEHOLDER",
				"--api-key", testAPIKey,
				"--email", testEmail,
				"--project", testProject,
				"--date", "invalid-date",
			},
			expectedError:  "validation",
			expectedOutput: []string{"Error:", "date"},
		},
		{
			name: "invalid email format",
			setupServer: func() *httptest.Server {
				return setupMockJiraServer(nil)
			},
			args: []string{
				"--base-url", "PLACEHOLDER",
				"--api-key", testAPIKey,
				"--email", "invalid-email",
				"--project", testProject,
				"--date", testDate,
			},
			expectedError:  "validation",
			expectedOutput: []string{"Error:", "email"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := tt.setupServer()
			defer server.Close()

			// Replace placeholder with actual server URL
			for i, arg := range tt.args {
				if arg == "PLACEHOLDER" {
					tt.args[i] = server.URL
				}
			}

			output, err := runCLI(tt.args...)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, strings.ToLower(err.Error()+output), strings.ToLower(tt.expectedError))
			}

			for _, expected := range tt.expectedOutput {
				assert.Contains(t, output, expected)
			}
		})
	}
}

func TestCLI_NoDataScenarios(t *testing.T) {
	server := setupEmptyJiraServer(t)
	defer server.Close()

	t.Run("no time logged message", func(t *testing.T) {
		args := []string{
			"--base-url", server.URL,
			"--api-key", testAPIKey,
			"--email", testEmail,
			"--project", "EMPTY",
			"--date", testDate,
		}

		output, err := runCLI(args...)
		require.NoError(t, err)

		assert.Contains(t, output, "No time logged")
		assert.Contains(t, output, "EMPTY")
		assert.Contains(t, output, testDate)
	})
}

func TestCLI_EnvironmentVariables(t *testing.T) {
	server := setupMockJiraServer(t)
	defer server.Close()

	// Set environment variables
	os.Setenv("JIRA_BASE_URL", server.URL)
	os.Setenv("JIRA_API_KEY", testAPIKey)
	os.Setenv("JIRA_EMAIL", testEmail)
	defer func() {
		os.Unsetenv("JIRA_BASE_URL")
		os.Unsetenv("JIRA_API_KEY")
		os.Unsetenv("JIRA_EMAIL")
	}()

	t.Run("use environment variables", func(t *testing.T) {
		args := []string{
			"--project", testProject,
			"--date", testDate,
		}

		output, err := runCLI(args...)
		require.NoError(t, err)

		assert.Contains(t, output, fmt.Sprintf("Project: %s", testProject))
		assert.Contains(t, output, "alice@company.com")
		assert.Contains(t, output, "bob@company.com")
	})

	t.Run("CLI flags override environment", func(t *testing.T) {
		// Different project via CLI flag should override env
		args := []string{
			"--project", "OVERRIDE",
			"--date", testDate,
		}

		output, err := runCLI(args...)
		// This should fail because OVERRIDE project doesn't exist in mock
		assert.Error(t, err)
	})
}

func TestCLI_ShortFlags(t *testing.T) {
	server := setupMockJiraServer(t)
	defer server.Close()

	t.Run("short flags work correctly", func(t *testing.T) {
		args := []string{
			"-u", server.URL,
			"-k", testAPIKey,
			"-e", testEmail,
			"-p", testProject,
			"-d", testDate,
			"-f", "json",
		}

		output, err := runCLI(args...)
		require.NoError(t, err)

		// Should be valid JSON
		var result map[string]interface{}
		err = json.Unmarshal([]byte(output), &result)
		assert.NoError(t, err)
	})
}

// Helper functions

func buildTestBinary() error {
	cmd := exec.Command("go", "build", "-o", testBinaryName, "./cmd")
	cmd.Dir = getProjectRoot()
	return cmd.Run()
}

func cleanupTestBinary() {
	os.Remove(filepath.Join(getProjectRoot(), testBinaryName))
}

func getProjectRoot() string {
	// Navigate up to find project root
	dir, _ := os.Getwd()
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "../../" // Fallback
}

func runCLI(args ...string) (string, error) {
	binaryPath := filepath.Join(getProjectRoot(), testBinaryName)
	cmd := exec.Command(binaryPath, args...)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	output := stdout.String()
	if stderr.Len() > 0 {
		output += "\nSTDERR:\n" + stderr.String()
	}

	return output, err
}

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
			json.NewEncoder(w).Encode(mockUserInfo)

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

func setupErrorJiraServer(statusCode int, message string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		w.Write([]byte(fmt.Sprintf(`{"errorMessages":["%s"]}`, message)))
	}))
}

func setupEmptyJiraServer(t *testing.T) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		switch {
		case strings.Contains(r.URL.Path, "/rest/api/3/myself"):
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(mockUserInfo)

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

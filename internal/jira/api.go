package jira

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// JiraConfiguration represents Jira instance configuration
type JiraConfiguration struct {
	TimeTrackingConfiguration struct {
		WorkingHoursPerDay float64 `json:"workingHoursPerDay"`
		WorkingDaysPerWeek float64 `json:"workingDaysPerWeek"`
		TimeFormat         string  `json:"timeFormat"`
		DefaultUnit        string  `json:"defaultUnit"`
		TimeZone           string  `json:"timeZone"`
	} `json:"timeTrackingConfiguration"`
}

// APIClient defines the interface for Jira API operations
type APIClient interface {
	GetUserInfo(ctx context.Context) (*UserInfo, error)
	GetJiraConfiguration(ctx context.Context) (*JiraConfiguration, error)
	SearchIssues(ctx context.Context, jql string, startAt, maxResults int) (*SearchResponse, error)
	GetIssueWorklogs(ctx context.Context, issueKey string, startAt, maxResults int) (*WorklogResponse, error)
	SearchAllIssues(ctx context.Context, jql string) ([]Issue, error)
	GetAllIssueWorklogs(ctx context.Context, issueKey string) ([]Worklog, error)
}

// JiraAPI implements APIClient interface
type JiraAPI struct {
	client *Client
}

// NewJiraAPI creates a new Jira API client
func NewJiraAPI(client *Client) *JiraAPI {
	return &JiraAPI{
		client: client,
	}
}

// GetUserInfo retrieves the current user's profile information including timezone
func (api *JiraAPI) GetUserInfo(ctx context.Context) (*UserInfo, error) {
	resp, err := api.client.Get(ctx, "/rest/api/3/myself")
	if err != nil {
		return nil, fmt.Errorf("failed to get user info: %w", err)
	}
	defer resp.Body.Close()

	if err := CheckResponse(resp); err != nil {
		return nil, fmt.Errorf("user info request failed: %w", err)
	}

	var userInfo UserInfo
	if err := json.NewDecoder(resp.Body).Decode(&userInfo); err != nil {
		return nil, fmt.Errorf("failed to decode user profile: %w", err)
	}

	return &userInfo, nil
}

// GetJiraConfiguration retrieves Jira instance configuration including default timezone
func (api *JiraAPI) GetJiraConfiguration(ctx context.Context) (*JiraConfiguration, error) {
	resp, err := api.client.Get(ctx, "/rest/api/3/configuration")
	if err != nil {
		return nil, fmt.Errorf("failed to get Jira configuration: %w", err)
	}
	defer resp.Body.Close()

	if err := CheckResponse(resp); err != nil {
		return nil, fmt.Errorf("configuration request failed: %w", err)
	}

	var config JiraConfiguration
	if err := json.NewDecoder(resp.Body).Decode(&config); err != nil {
		return nil, fmt.Errorf("failed to decode Jira configuration: %w", err)
	}

	return &config, nil
}

// SearchIssues searches for issues using JQL (Jira Query Language)
func (api *JiraAPI) SearchIssues(ctx context.Context, jql string, startAt, maxResults int) (*SearchResponse, error) {
	// Build query parameters
	params := url.Values{}
	params.Set("jql", jql)
	params.Set("startAt", fmt.Sprintf("%d", startAt))
	params.Set("maxResults", fmt.Sprintf("%d", maxResults))
	params.Set("fields", "id,key,summary,status,assignee,reporter,created,updated,project,issuetype,timetracking")
	params.Set("expand", "")

	endpoint := "/rest/api/3/search?" + params.Encode()

	resp, err := api.client.Get(ctx, endpoint)
	if err != nil {
		return nil, fmt.Errorf("failed to search issues: %w", err)
	}
	defer resp.Body.Close()

	if err := CheckResponse(resp); err != nil {
		// Handle specific error cases
		if apiErr, ok := err.(*APIError); ok {
			if apiErr.IsNotFound() {
				return nil, fmt.Errorf("project not found or access denied")
			}
			if apiErr.IsForbidden() {
				return nil, fmt.Errorf("access denied to project")
			}
		}
		return nil, fmt.Errorf("issue search failed: %w", err)
	}

	var result SearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode search result: %w", err)
	}

	return &result, nil
}

// GetIssueWorklogs retrieves worklogs for a specific issue
func (api *JiraAPI) GetIssueWorklogs(ctx context.Context, issueKey string, startAt, maxResults int) (*WorklogResponse, error) {
	// Build query parameters
	params := url.Values{}
	params.Set("startAt", fmt.Sprintf("%d", startAt))
	params.Set("maxResults", fmt.Sprintf("%d", maxResults))

	endpoint := fmt.Sprintf("/rest/api/3/issue/%s/worklog?%s", issueKey, params.Encode())

	resp, err := api.client.Get(ctx, endpoint)
	if err != nil {
		return nil, fmt.Errorf("failed to get issue worklogs: %w", err)
	}
	defer resp.Body.Close()

	if err := CheckResponse(resp); err != nil {
		if apiErr, ok := err.(*APIError); ok {
			if apiErr.IsNotFound() {
				return nil, fmt.Errorf("issue %s not found or access denied", issueKey)
			}
			if apiErr.IsForbidden() {
				return nil, fmt.Errorf("access denied to issue %s", issueKey)
			}
		}
		return nil, fmt.Errorf("worklog request failed for issue %s: %w", issueKey, err)
	}

	var result WorklogResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode worklog result: %w", err)
	}

	return &result, nil
}

// GetAllIssueWorklogs retrieves all worklogs for an issue, handling pagination
func (api *JiraAPI) GetAllIssueWorklogs(ctx context.Context, issueKey string) ([]Worklog, error) {
	var allWorklogs []Worklog
	startAt := 0
	maxResults := 50 // Jira default page size

	for {
		result, err := api.GetIssueWorklogs(ctx, issueKey, startAt, maxResults)
		if err != nil {
			return nil, err
		}

		allWorklogs = append(allWorklogs, result.Worklogs...)

		// Check if we've retrieved all worklogs
		if startAt+len(result.Worklogs) >= result.Total {
			break
		}

		startAt += maxResults
	}

	return allWorklogs, nil
}

// SearchAllIssues retrieves all issues matching JQL, handling pagination
func (api *JiraAPI) SearchAllIssues(ctx context.Context, jql string) ([]Issue, error) {
	var allIssues []Issue
	startAt := 0
	maxResults := 50 // Reasonable page size

	for {
		result, err := api.SearchIssues(ctx, jql, startAt, maxResults)
		if err != nil {
			return nil, err
		}

		allIssues = append(allIssues, result.Issues...)

		// Check if we've retrieved all issues
		if startAt+len(result.Issues) >= result.Total {
			break
		}

		startAt += maxResults
	}

	return allIssues, nil
}

// BuildProjectJQL builds JQL query for a specific project
func BuildProjectJQL(projectKey string) string {
	return fmt.Sprintf("project = \"%s\"", projectKey)
}

// BuildProjectWithTimeTrackingJQL builds JQL query for a project with time tracking
func BuildProjectWithTimeTrackingJQL(projectKey string) string {
	return fmt.Sprintf("project = \"%s\" AND timespent > 0", projectKey)
}

// BuildProjectWorklogUpdatedJQL builds JQL query for a project with worklogs updated in date range
func BuildProjectWorklogUpdatedJQL(projectKey string, startDate, endDate time.Time) string {
	start := startDate.Format("2006-01-02")
	end := endDate.Format("2006-01-02")
	return fmt.Sprintf("project = \"%s\" AND worklogDate >= %s AND worklogDate <= %s", projectKey, start, end)
}

// ValidateProjectKey validates Jira project key format
func ValidateProjectKey(projectKey string) error {
	if projectKey == "" {
		return fmt.Errorf("project key cannot be empty")
	}

	// Jira project keys are typically uppercase letters, numbers, and underscores
	// They should be between 2-10 characters
	if len(projectKey) < 2 || len(projectKey) > 10 {
		return fmt.Errorf("project key must be between 2-10 characters")
	}

	// Check for invalid characters
	for _, char := range projectKey {
		if !((char >= 'A' && char <= 'Z') || (char >= '0' && char <= '9') || char == '_') {
			return fmt.Errorf("project key can only contain uppercase letters, numbers, and underscores")
		}
	}

	return nil
}

// ParseTimeSpent parses Jira time spent format (e.g., "2h 30m", "1d 4h", "45m")
func ParseTimeSpent(timeSpent string) (time.Duration, error) {
	if timeSpent == "" {
		return 0, nil
	}

	// Remove extra spaces and convert to lowercase
	timeSpent = strings.TrimSpace(strings.ToLower(timeSpent))

	var totalMinutes int

	// Split by spaces to handle multiple units
	parts := strings.Fields(timeSpent)

	for _, part := range parts {
		if strings.HasSuffix(part, "d") {
			// Days - convert to minutes (8 hours = 1 day)
			days := strings.TrimSuffix(part, "d")
			if d, err := parseNumber(days); err == nil {
				totalMinutes += d * 8 * 60 // 8 hours per day
			} else {
				return 0, fmt.Errorf("invalid days format: %s", part)
			}
		} else if strings.HasSuffix(part, "h") {
			// Hours
			hours := strings.TrimSuffix(part, "h")
			if h, err := parseNumber(hours); err == nil {
				totalMinutes += h * 60
			} else {
				return 0, fmt.Errorf("invalid hours format: %s", part)
			}
		} else if strings.HasSuffix(part, "m") {
			// Minutes
			minutes := strings.TrimSuffix(part, "m")
			if m, err := parseNumber(minutes); err == nil {
				totalMinutes += m
			} else {
				return 0, fmt.Errorf("invalid minutes format: %s", part)
			}
		} else {
			return 0, fmt.Errorf("unknown time unit: %s", part)
		}
	}

	return time.Duration(totalMinutes) * time.Minute, nil
}

// parseNumber parses a string to an integer
func parseNumber(s string) (int, error) {
	var result int
	for _, char := range s {
		if char < '0' || char > '9' {
			return 0, fmt.Errorf("invalid number: %s", s)
		}
		result = result*10 + int(char-'0')
	}
	return result, nil
}

// FormatDuration formats a duration to Jira-like format (e.g., "2h 30m")
func FormatDuration(duration time.Duration) string {
	if duration == 0 {
		return "0m"
	}

	totalMinutes := int(duration.Minutes())

	hours := totalMinutes / 60
	minutes := totalMinutes % 60

	if hours > 0 && minutes > 0 {
		return fmt.Sprintf("%dh %dm", hours, minutes)
	} else if hours > 0 {
		return fmt.Sprintf("%dh", hours)
	} else {
		return fmt.Sprintf("%dm", minutes)
	}
}

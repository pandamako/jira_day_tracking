package jira

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/artembykov/jira_day_tracking/pkg/types"
)

// TimeTrackingService provides business logic for time tracking operations
type TimeTrackingService struct {
	api APIClient
}

// NewTimeTrackingService creates a new time tracking service
func NewTimeTrackingService(api APIClient) *TimeTrackingService {
	return &TimeTrackingService{
		api: api,
	}
}

// UserTimeEntry represents time tracking data for a user
type UserTimeEntry struct {
	User         User             `json:"user"`
	TotalTime    time.Duration    `json:"totalTime"`
	TotalSeconds int              `json:"totalSeconds"`
	Issues       []IssueTimeEntry `json:"issues,omitempty"`
	Formatted    string           `json:"formatted"`
}

// IssueTimeEntry represents time tracking data for an issue
type IssueTimeEntry struct {
	Issue        Issue         `json:"issue"`
	TotalTime    time.Duration `json:"totalTime"`
	TotalSeconds int           `json:"totalSeconds"`
	Worklogs     []Worklog     `json:"worklogs,omitempty"`
	Formatted    string        `json:"formatted"`
}

// ProjectTimeTrackingResult represents the result of project time tracking query
type ProjectTimeTrackingResult struct {
	Project      string          `json:"project"`
	Date         string          `json:"date"`
	Timezone     string          `json:"timezone"`
	TotalTime    time.Duration   `json:"totalTime"`
	TotalSeconds int             `json:"totalSeconds"`
	Users        []UserTimeEntry `json:"users"`
	Formatted    string          `json:"formatted"`
	NoDataFound  bool            `json:"noDataFound"`
}

// GetProjectTimeTracking retrieves and aggregates time tracking data for a project on a specific date
func (s *TimeTrackingService) GetProjectTimeTracking(ctx context.Context, projectKey, date string, detailed bool) (*ProjectTimeTrackingResult, error) {
	// Validate project key
	if err := ValidateProjectKey(projectKey); err != nil {
		return nil, fmt.Errorf("invalid project key: %w", err)
	}

	// Validate date format
	if _, err := time.Parse("2006-01-02", date); err != nil {
		return nil, fmt.Errorf("invalid date format (expected YYYY-MM-DD): %w", err)
	}

	// Get user timezone
	userTimezone, err := s.getUserTimezone(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get user timezone: %w", err)
	}

	// Create timezone handler
	timezoneHandler, err := NewTimezoneHandler(userTimezone)
	if err != nil {
		return nil, fmt.Errorf("failed to create timezone handler: %w", err)
	}

	// Validate day bounds in user timezone (we'll use timezoneHandler for worklog filtering)
	_, _, err = timezoneHandler.GetDayBounds(date)
	if err != nil {
		return nil, fmt.Errorf("failed to get day bounds: %w", err)
	}

	// Search for issues in project with time tracking
	jql := BuildProjectWithTimeTrackingJQL(projectKey)
	issues, err := s.api.SearchAllIssues(ctx, jql)
	if err != nil {
		return nil, s.handleAPIError(err, projectKey)
	}

	if len(issues) == 0 {
		return &ProjectTimeTrackingResult{
			Project:     projectKey,
			Date:        date,
			Timezone:    userTimezone,
			NoDataFound: true,
			Users:       []UserTimeEntry{},
			Formatted:   "0m",
		}, nil
	}

	// Aggregate time tracking data
	userTimeMap := make(map[string]*UserTimeEntry)

	for _, issue := range issues {
		// Get all worklogs for this issue
		worklogs, err := s.api.GetAllIssueWorklogs(ctx, issue.Key)
		if err != nil {
			// Log warning but continue with other issues
			continue
		}

		// Filter worklogs by date
		var dayWorklogs []Worklog
		for _, worklog := range worklogs {
			worklogTime := worklog.Started.Time()
			inDay, err := timezoneHandler.IsWorklogInDay(worklogTime, date)
			if err != nil {
				continue
			}
			if inDay {
				dayWorklogs = append(dayWorklogs, worklog)
			}
		}

		if len(dayWorklogs) == 0 {
			continue
		}

		// Aggregate by user
		for _, worklog := range dayWorklogs {
			userKey := worklog.Author.AccountID
			if userKey == "" {
				userKey = worklog.Author.EmailAddress
			}

			// Initialize user entry if not exists
			if _, exists := userTimeMap[userKey]; !exists {
				userTimeMap[userKey] = &UserTimeEntry{
					User:   convertAuthorToUser(worklog.Author),
					Issues: []IssueTimeEntry{},
				}
			}

			userEntry := userTimeMap[userKey]

			// Parse worklog time
			worklogDuration, err := ParseTimeSpent(worklog.TimeSpent)
			if err != nil {
				// Fallback to seconds if parsing fails
				worklogDuration = time.Duration(worklog.TimeSpentSeconds) * time.Second
			}

			// Add to user total
			userEntry.TotalTime += worklogDuration
			userEntry.TotalSeconds += worklog.TimeSpentSeconds

			// Add to issue breakdown if detailed mode
			if detailed {
				// Find or create issue entry
				var issueEntry *IssueTimeEntry
				for i := range userEntry.Issues {
					if userEntry.Issues[i].Issue.Key == issue.Key {
						issueEntry = &userEntry.Issues[i]
						break
					}
				}

				if issueEntry == nil {
					userEntry.Issues = append(userEntry.Issues, IssueTimeEntry{
						Issue:    issue,
						Worklogs: []Worklog{},
					})
					issueEntry = &userEntry.Issues[len(userEntry.Issues)-1]
				}

				// Add to issue total
				issueEntry.TotalTime += worklogDuration
				issueEntry.TotalSeconds += worklog.TimeSpentSeconds
				issueEntry.Worklogs = append(issueEntry.Worklogs, worklog)
			}
		}
	}

	// Convert map to sorted slice
	users := make([]UserTimeEntry, 0, len(userTimeMap))
	var totalProjectTime time.Duration
	var totalProjectSeconds int

	for _, userEntry := range userTimeMap {
		// Format user time
		userEntry.Formatted = FormatDuration(userEntry.TotalTime)

		// Format issue times if detailed
		if detailed {
			for i := range userEntry.Issues {
				userEntry.Issues[i].Formatted = FormatDuration(userEntry.Issues[i].TotalTime)
			}

			// Sort issues by key
			sort.Slice(userEntry.Issues, func(i, j int) bool {
				return userEntry.Issues[i].Issue.Key < userEntry.Issues[j].Issue.Key
			})
		}

		users = append(users, *userEntry)
		totalProjectTime += userEntry.TotalTime
		totalProjectSeconds += userEntry.TotalSeconds
	}

	// Sort users by email address
	sort.Slice(users, func(i, j int) bool {
		return users[i].User.EmailAddress < users[j].User.EmailAddress
	})

	result := &ProjectTimeTrackingResult{
		Project:      projectKey,
		Date:         date,
		Timezone:     userTimezone,
		TotalTime:    totalProjectTime,
		TotalSeconds: totalProjectSeconds,
		Users:        users,
		Formatted:    FormatDuration(totalProjectTime),
		NoDataFound:  len(users) == 0,
	}

	return result, nil
}

// getUserTimezone retrieves user's timezone from Jira profile
func (s *TimeTrackingService) getUserTimezone(ctx context.Context) (string, error) {
	userInfo, err := s.api.GetUserInfo(ctx)
	if err != nil {
		// Try to get Jira instance default timezone as fallback
		config, configErr := s.api.GetJiraConfiguration(ctx)
		if configErr != nil {
			// Both failed, fallback to UTC
			return "UTC", nil
		}

		if config.TimeTrackingConfiguration.TimeZone != "" {
			return config.TimeTrackingConfiguration.TimeZone, nil
		}

		// Final fallback to UTC
		return "UTC", nil
	}

	if userInfo.TimeZone != "" {
		return userInfo.TimeZone, nil
	}

	// User timezone not set, try Jira instance default
	config, err := s.api.GetJiraConfiguration(ctx)
	if err != nil {
		// Fallback to UTC
		return "UTC", nil
	}

	if config.TimeTrackingConfiguration.TimeZone != "" {
		return config.TimeTrackingConfiguration.TimeZone, nil
	}

	// Final fallback to UTC
	return "UTC", nil
}

// handleAPIError provides user-friendly error messages for API errors
func (s *TimeTrackingService) handleAPIError(err error, projectKey string) error {
	if apiErr, ok := err.(*APIError); ok {
		if apiErr.IsNotFound() {
			return fmt.Errorf("project '%s' not found or you don't have access to it", projectKey)
		}
		if apiErr.IsForbidden() {
			return fmt.Errorf("access denied to project '%s'", projectKey)
		}
		if apiErr.IsUnauthorized() {
			return fmt.Errorf("authentication failed - please check your API credentials")
		}
		if apiErr.IsRateLimited() {
			return fmt.Errorf("Jira API rate limit exceeded - please try again later")
		}
	}

	return fmt.Errorf("failed to retrieve data from Jira: %w", err)
}

// convertAuthorToUser converts Author to User type
func convertAuthorToUser(author Author) User {
	return User{
		Self:         author.Self,
		AccountID:    author.AccountID,
		EmailAddress: author.EmailAddress,
		DisplayName:  author.DisplayName,
		Active:       author.Active,
		TimeZone:     author.TimeZone,
		AvatarUrls:   author.AvatarUrls,
	}
}

// FilterUsersByEmailPattern filters users by email pattern (optional feature)
func (s *TimeTrackingService) FilterUsersByEmailPattern(result *ProjectTimeTrackingResult, pattern string) *ProjectTimeTrackingResult {
	if pattern == "" {
		return result
	}

	filteredUsers := make([]UserTimeEntry, 0)
	var filteredTotalTime time.Duration
	var filteredTotalSeconds int

	for _, user := range result.Users {
		// Simple pattern matching - contains check
		if contains(user.User.EmailAddress, pattern) || contains(user.User.DisplayName, pattern) {
			filteredUsers = append(filteredUsers, user)
			filteredTotalTime += user.TotalTime
			filteredTotalSeconds += user.TotalSeconds
		}
	}

	return &ProjectTimeTrackingResult{
		Project:      result.Project,
		Date:         result.Date,
		Timezone:     result.Timezone,
		TotalTime:    filteredTotalTime,
		TotalSeconds: filteredTotalSeconds,
		Users:        filteredUsers,
		Formatted:    FormatDuration(filteredTotalTime),
		NoDataFound:  len(filteredUsers) == 0,
	}
}

// contains is a simple case-insensitive string contains check
func contains(s, substr string) bool {
	return len(s) >= len(substr) &&
		(s == substr ||
			(len(s) > len(substr) &&
				anySubstring(s, substr)))
}

func anySubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// GetTimeTrackingSummary returns a summary without detailed issue breakdown
func (s *TimeTrackingService) GetTimeTrackingSummary(ctx context.Context, projectKey, date string) (*types.TimeTrackingSummary, error) {
	result, err := s.GetProjectTimeTracking(ctx, projectKey, date, false)
	if err != nil {
		return nil, err
	}

	// Convert to summary format
	users := make([]types.UserTimeEntry, len(result.Users))
	for i, user := range result.Users {
		users[i] = types.UserTimeEntry{
			UserEmail:    user.User.EmailAddress,
			UserName:     user.User.DisplayName,
			TotalTime:    user.Formatted,
			TotalSeconds: user.TotalSeconds,
		}
	}

	return &types.TimeTrackingSummary{
		Project:      result.Project,
		Date:         result.Date,
		Timezone:     result.Timezone,
		TotalTime:    result.Formatted,
		TotalSeconds: result.TotalSeconds,
		Users:        users,
		NoDataFound:  result.NoDataFound,
	}, nil
}

// GetDetailedTimeTracking returns detailed time tracking with issue breakdown
func (s *TimeTrackingService) GetDetailedTimeTracking(ctx context.Context, projectKey, date string) (*types.DetailedTimeTracking, error) {
	result, err := s.GetProjectTimeTracking(ctx, projectKey, date, true)
	if err != nil {
		return nil, err
	}

	// Convert to detailed format
	users := make([]types.DetailedUserEntry, len(result.Users))
	for i, user := range result.Users {
		issues := make([]types.IssueTimeEntry, len(user.Issues))
		for j, issue := range user.Issues {
			issues[j] = types.IssueTimeEntry{
				IssueKey:     issue.Issue.Key,
				IssueSummary: issue.Issue.Fields.Summary,
				TotalTime:    issue.Formatted,
				TotalSeconds: issue.TotalSeconds,
			}
		}

		users[i] = types.DetailedUserEntry{
			UserEmail:    user.User.EmailAddress,
			UserName:     user.User.DisplayName,
			TotalTime:    user.Formatted,
			TotalSeconds: user.TotalSeconds,
			Issues:       issues,
		}
	}

	return &types.DetailedTimeTracking{
		Project:      result.Project,
		Date:         result.Date,
		Timezone:     result.Timezone,
		TotalTime:    result.Formatted,
		TotalSeconds: result.TotalSeconds,
		Users:        users,
		NoDataFound:  result.NoDataFound,
	}, nil
}

package jira

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/artembykov/jira_day_tracking/pkg/types"
)

// DataProcessor provides utilities for processing and formatting time tracking data
type DataProcessor struct {
	timezone *time.Location
}

// NewDataProcessor creates a new data processor with timezone support
func NewDataProcessor(timezone string) (*DataProcessor, error) {
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		// Fallback to UTC if timezone is invalid
		loc = time.UTC
	}

	return &DataProcessor{
		timezone: loc,
	}, nil
}

// ProcessingOptions defines options for data processing
type ProcessingOptions struct {
	SortBy       types.SortOrder `json:"sortBy"`
	IncludeEmpty bool            `json:"includeEmpty"`
	MinTime      time.Duration   `json:"minTime"`
	MaxTime      time.Duration   `json:"maxTime"`
	UserFilter   string          `json:"userFilter"`
}

// DefaultProcessingOptions returns default processing options
func DefaultProcessingOptions() ProcessingOptions {
	return ProcessingOptions{
		SortBy:       types.SortByEmail,
		IncludeEmpty: false,
		MinTime:      0,
		MaxTime:      24 * time.Hour, // 24 hours max per day
		UserFilter:   "",
	}
}

// AggregateUserData aggregates worklog data by user
func (dp *DataProcessor) AggregateUserData(worklogs []Worklog, issues map[string]Issue, date string, detailed bool) ([]UserTimeEntry, error) {
	timezoneHandler, err := NewTimezoneHandler(dp.timezone.String())
	if err != nil {
		return nil, fmt.Errorf("failed to create timezone handler: %w", err)
	}

	userMap := make(map[string]*UserTimeEntry)

	for _, worklog := range worklogs {
		// Check if worklog is in the target date
		worklogTime := worklog.Started.Time()
		inDay, err := timezoneHandler.IsWorklogInDay(worklogTime, date)
		if err != nil {
			continue // Skip worklogs with invalid dates
		}
		if !inDay {
			continue
		}

		// Parse worklog time
		worklogDuration, err := ParseTimeSpent(worklog.TimeSpent)
		if err != nil {
			// Fallback to seconds if parsing fails
			worklogDuration = time.Duration(worklog.TimeSpentSeconds) * time.Second
		}

		// Get user key
		userKey := worklog.Author.AccountID
		if userKey == "" {
			userKey = worklog.Author.EmailAddress
		}

		// Initialize user entry if not exists
		if _, exists := userMap[userKey]; !exists {
			userMap[userKey] = &UserTimeEntry{
				User:   convertAuthorToUser(worklog.Author),
				Issues: []IssueTimeEntry{},
			}
		}

		userEntry := userMap[userKey]

		// Add to user total
		userEntry.TotalTime += worklogDuration
		userEntry.TotalSeconds += worklog.TimeSpentSeconds

		// Add to issue breakdown if detailed mode
		if detailed {
			issue, issueExists := issues[worklog.IssueID]
			if !issueExists {
				continue // Skip if issue not found
			}

			// Find or create issue entry
			var issueEntry *IssueTimeEntry
			for i := range userEntry.Issues {
				if userEntry.Issues[i].Issue.ID == worklog.IssueID {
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

	// Convert map to slice
	users := make([]UserTimeEntry, 0, len(userMap))
	for _, userEntry := range userMap {
		// Format user time
		userEntry.Formatted = FormatDuration(userEntry.TotalTime)

		// Format issue times if detailed
		if detailed {
			for i := range userEntry.Issues {
				userEntry.Issues[i].Formatted = FormatDuration(userEntry.Issues[i].TotalTime)
			}

			// Sort issues by key
			dp.SortIssuesByKey(userEntry.Issues)
		}

		users = append(users, *userEntry)
	}

	return users, nil
}

// SortUsers sorts users based on the specified sort order
func (dp *DataProcessor) SortUsers(users []UserTimeEntry, sortBy types.SortOrder) {
	switch sortBy {
	case types.SortByEmail:
		sort.Slice(users, func(i, j int) bool {
			return users[i].User.EmailAddress < users[j].User.EmailAddress
		})
	case types.SortByName:
		sort.Slice(users, func(i, j int) bool {
			return users[i].User.DisplayName < users[j].User.DisplayName
		})
	case types.SortByTime:
		sort.Slice(users, func(i, j int) bool {
			return users[i].TotalTime < users[j].TotalTime
		})
	case types.SortByTimeDesc:
		sort.Slice(users, func(i, j int) bool {
			return users[i].TotalTime > users[j].TotalTime
		})
	default:
		// Default to email sorting
		dp.SortUsers(users, types.SortByEmail)
	}
}

// SortIssuesByKey sorts issues by their key
func (dp *DataProcessor) SortIssuesByKey(issues []IssueTimeEntry) {
	sort.Slice(issues, func(i, j int) bool {
		return issues[i].Issue.Key < issues[j].Issue.Key
	})
}

// FilterUsers filters users based on processing options
func (dp *DataProcessor) FilterUsers(users []UserTimeEntry, options ProcessingOptions) []UserTimeEntry {
	filtered := make([]UserTimeEntry, 0)

	for _, user := range users {
		// Filter by time range
		if user.TotalTime < options.MinTime || user.TotalTime > options.MaxTime {
			continue
		}

		// Filter empty time entries
		if !options.IncludeEmpty && user.TotalTime == 0 {
			continue
		}

		// Filter by user pattern
		if options.UserFilter != "" {
			if !dp.matchesUserFilter(user, options.UserFilter) {
				continue
			}
		}

		filtered = append(filtered, user)
	}

	return filtered
}

// matchesUserFilter checks if user matches the filter pattern
func (dp *DataProcessor) matchesUserFilter(user UserTimeEntry, filter string) bool {
	filter = strings.ToLower(filter)

	// Check email
	if strings.Contains(strings.ToLower(user.User.EmailAddress), filter) {
		return true
	}

	// Check display name
	if strings.Contains(strings.ToLower(user.User.DisplayName), filter) {
		return true
	}

	// Check account ID
	if strings.Contains(strings.ToLower(user.User.AccountID), filter) {
		return true
	}

	return false
}

// CalculateTotals calculates total time and seconds for a list of users
func (dp *DataProcessor) CalculateTotals(users []UserTimeEntry) (time.Duration, int) {
	var totalTime time.Duration
	var totalSeconds int

	for _, user := range users {
		totalTime += user.TotalTime
		totalSeconds += user.TotalSeconds
	}

	return totalTime, totalSeconds
}

// ValidateTimeRange validates that the time range is reasonable
func (dp *DataProcessor) ValidateTimeRange(duration time.Duration) error {
	if duration < 0 {
		return fmt.Errorf("negative time duration not allowed")
	}

	// Maximum 24 hours per day
	maxDuration := 24 * time.Hour
	if duration > maxDuration {
		return fmt.Errorf("time duration exceeds maximum allowed (%s): %s",
			FormatDuration(maxDuration), FormatDuration(duration))
	}

	return nil
}

// NormalizeEmailAddress normalizes email addresses for consistent comparison
func (dp *DataProcessor) NormalizeEmailAddress(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// GetUserStatistics calculates statistics for users
func (dp *DataProcessor) GetUserStatistics(users []UserTimeEntry) UserStatistics {
	if len(users) == 0 {
		return UserStatistics{}
	}

	totalTime, totalSeconds := dp.CalculateTotals(users)

	// Find min and max
	minTime := users[0].TotalTime
	maxTime := users[0].TotalTime

	for _, user := range users {
		if user.TotalTime < minTime {
			minTime = user.TotalTime
		}
		if user.TotalTime > maxTime {
			maxTime = user.TotalTime
		}
	}

	// Calculate average
	avgTime := totalTime / time.Duration(len(users))

	return UserStatistics{
		TotalUsers:   len(users),
		TotalTime:    totalTime,
		TotalSeconds: totalSeconds,
		AverageTime:  avgTime,
		MinTime:      minTime,
		MaxTime:      maxTime,
		Formatted: UserStatisticsFormatted{
			TotalTime:   FormatDuration(totalTime),
			AverageTime: FormatDuration(avgTime),
			MinTime:     FormatDuration(minTime),
			MaxTime:     FormatDuration(maxTime),
		},
	}
}

// UserStatistics represents statistics for a group of users
type UserStatistics struct {
	TotalUsers   int                     `json:"totalUsers"`
	TotalTime    time.Duration           `json:"totalTime"`
	TotalSeconds int                     `json:"totalSeconds"`
	AverageTime  time.Duration           `json:"averageTime"`
	MinTime      time.Duration           `json:"minTime"`
	MaxTime      time.Duration           `json:"maxTime"`
	Formatted    UserStatisticsFormatted `json:"formatted"`
}

// UserStatisticsFormatted represents formatted statistics
type UserStatisticsFormatted struct {
	TotalTime   string `json:"totalTime"`
	AverageTime string `json:"averageTime"`
	MinTime     string `json:"minTime"`
	MaxTime     string `json:"maxTime"`
}

// GroupUsersByTime groups users by time ranges
func (dp *DataProcessor) GroupUsersByTime(users []UserTimeEntry) map[string][]UserTimeEntry {
	groups := make(map[string][]UserTimeEntry)

	for _, user := range users {
		var group string
		hours := int(user.TotalTime.Hours())

		switch {
		case hours == 0:
			group = "0h"
		case hours <= 2:
			group = "1-2h"
		case hours <= 4:
			group = "3-4h"
		case hours <= 6:
			group = "5-6h"
		case hours <= 8:
			group = "7-8h"
		default:
			group = "8h+"
		}

		groups[group] = append(groups[group], user)
	}

	return groups
}

// ConvertToSummaryFormat converts internal format to summary format
func (dp *DataProcessor) ConvertToSummaryFormat(result *ProjectTimeTrackingResult) *types.TimeTrackingSummary {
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
	}
}

// ConvertToDetailedFormat converts internal format to detailed format
func (dp *DataProcessor) ConvertToDetailedFormat(result *ProjectTimeTrackingResult) *types.DetailedTimeTracking {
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
	}
}

// SanitizeUserData sanitizes user data for safe output
func (dp *DataProcessor) SanitizeUserData(users []UserTimeEntry) {
	for i := range users {
		// Sanitize email (keep only if valid)
		if users[i].User.EmailAddress != "" {
			users[i].User.EmailAddress = dp.NormalizeEmailAddress(users[i].User.EmailAddress)
		}

		// Sanitize display name (remove extra whitespace)
		users[i].User.DisplayName = strings.TrimSpace(users[i].User.DisplayName)

		// Ensure time formatting is consistent
		users[i].Formatted = FormatDuration(users[i].TotalTime)

		// Sanitize issue data if present
		for j := range users[i].Issues {
			users[i].Issues[j].Formatted = FormatDuration(users[i].Issues[j].TotalTime)
			users[i].Issues[j].Issue.Fields.Summary = strings.TrimSpace(users[i].Issues[j].Issue.Fields.Summary)
		}
	}
}

// HandleEmptyResult creates a proper empty result
func (dp *DataProcessor) HandleEmptyResult(project, date, timezone string) *ProjectTimeTrackingResult {
	return &ProjectTimeTrackingResult{
		Project:      project,
		Date:         date,
		Timezone:     timezone,
		TotalTime:    0,
		TotalSeconds: 0,
		Users:        []UserTimeEntry{},
		Formatted:    "0m",
		NoDataFound:  true,
	}
}

// HandleProcessingError creates an error result with context
func (dp *DataProcessor) HandleProcessingError(project, date, timezone string, err error) error {
	return fmt.Errorf("data processing failed for project '%s' on %s (timezone: %s): %w",
		project, date, timezone, err)
}

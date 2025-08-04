package formatter

import (
	"fmt"
	"sort"
	"strings"

	"github.com/artembykov/jira_day_tracking/pkg/types"
)

// TableFormatter implements Formatter interface for table output
type TableFormatter struct {
	options *FormatterOptions
}

// NewTableFormatter creates a new table formatter
func NewTableFormatter(options *FormatterOptions) *TableFormatter {
	if options == nil {
		options = DefaultFormatterOptions()
	}

	return &TableFormatter{
		options: options,
	}
}

// FormatSummary formats TimeTrackingSummary data as a table
func (tf *TableFormatter) FormatSummary(summary *types.TimeTrackingSummary) (string, error) {
	if summary == nil {
		return "", fmt.Errorf("summary data is nil")
	}

	var output strings.Builder

	// Write header information
	tf.writeHeader(&output, summary.Project, summary.Date, summary.Timezone, summary.TotalTime)

	// Handle no data case
	if summary.NoDataFound || len(summary.Users) == 0 {
		output.WriteString("\n📝 No time tracking data found for the specified date and project.\n")
		return output.String(), nil
	}

	// Sort users by email (as per requirements)
	sortedUsers := make([]types.UserTimeEntry, len(summary.Users))
	copy(sortedUsers, summary.Users)
	sort.Slice(sortedUsers, func(i, j int) bool {
		return sortedUsers[i].UserEmail < sortedUsers[j].UserEmail
	})

	// Create summary table
	output.WriteString("\n")
	output.WriteString(tf.createSummaryTable(sortedUsers, summary.TotalTime))

	return output.String(), nil
}

// FormatDetailed formats DetailedTimeTracking data as a table
func (tf *TableFormatter) FormatDetailed(detailed *types.DetailedTimeTracking) (string, error) {
	if detailed == nil {
		return "", fmt.Errorf("detailed data is nil")
	}

	var output strings.Builder

	// Write header information
	tf.writeHeader(&output, detailed.Project, detailed.Date, detailed.Timezone, detailed.TotalTime)

	// Handle no data case
	if detailed.NoDataFound || len(detailed.Users) == 0 {
		output.WriteString("\n📝 No time tracking data found for the specified date and project.\n")
		return output.String(), nil
	}

	// Sort users by email
	sortedUsers := make([]types.DetailedUserEntry, len(detailed.Users))
	copy(sortedUsers, detailed.Users)
	sort.Slice(sortedUsers, func(i, j int) bool {
		return sortedUsers[i].UserEmail < sortedUsers[j].UserEmail
	})

	// Create detailed table for each user
	visibleUserIndex := 0
	for _, user := range sortedUsers {
		if !tf.options.ShowEmptyUsers && user.TotalSeconds == 0 {
			continue
		}

		// User header
		output.WriteString(fmt.Sprintf("\n👤 %s (%s) - %s\n", user.UserName, user.UserEmail, user.TotalTime))

		// Handle user with no issues
		if len(user.Issues) == 0 {
			output.WriteString("   No issues logged for this user.\n")
		} else {
			// Create table for user's issues
			output.WriteString(tf.createIssueTable(user.Issues, user.TotalTime))
		}

		visibleUserIndex++
		// Add spacing between users (except for last user)
		if visibleUserIndex < len(sortedUsers) {
			// Check if there are more visible users
			hasMoreVisible := false
			for j := visibleUserIndex; j < len(sortedUsers); j++ {
				if tf.options.ShowEmptyUsers || sortedUsers[j].TotalSeconds > 0 {
					hasMoreVisible = true
					break
				}
			}
			if hasMoreVisible {
				output.WriteString("\n")
			}
		}
	}

	// Write overall total
	output.WriteString(fmt.Sprintf("\n🎯 Project Total: %s\n", detailed.TotalTime))

	return output.String(), nil
}

// writeHeader writes the common header information
func (tf *TableFormatter) writeHeader(output *strings.Builder, project, date, timezone, totalTime string) {
	output.WriteString("📊 Jira Time Tracking Report\n")
	output.WriteString(fmt.Sprintf("📁 Project: %s\n", project))
	output.WriteString(fmt.Sprintf("📅 Date: %s", date))

	if timezone != "" {
		output.WriteString(fmt.Sprintf(" (%s)", timezone))
	}
	output.WriteString("\n")

	output.WriteString(fmt.Sprintf("⏱️  Total Time: %s\n", totalTime))
}

// createSummaryTable creates a simple text table for summary data
func (tf *TableFormatter) createSummaryTable(users []types.UserTimeEntry, totalTime string) string {
	if len(users) == 0 {
		return ""
	}

	var output strings.Builder

	// Calculate column widths
	emailWidth := len("User Email")
	nameWidth := len("User Name")
	timeWidth := len("Total Time")

	for _, user := range users {
		if !tf.options.ShowEmptyUsers && user.TotalSeconds == 0 {
			continue
		}
		if len(user.UserEmail) > emailWidth {
			emailWidth = len(user.UserEmail)
		}
		if len(user.UserName) > nameWidth {
			nameWidth = len(user.UserName)
		}
		if len(user.TotalTime) > timeWidth {
			timeWidth = len(user.TotalTime)
		}
	}

	// Ensure minimum widths and add padding
	emailWidth = max(emailWidth, 20) + 2
	nameWidth = max(nameWidth, 15) + 2
	timeWidth = max(timeWidth, 10) + 2

	// Create header
	output.WriteString(tf.padRight("User Email", emailWidth))
	output.WriteString(tf.padRight("User Name", nameWidth))
	output.WriteString(tf.padRight("Total Time", timeWidth))
	output.WriteString("\n")

	// Create separator
	output.WriteString(strings.Repeat("-", emailWidth))
	output.WriteString(strings.Repeat("-", nameWidth))
	output.WriteString(strings.Repeat("-", timeWidth))
	output.WriteString("\n")

	// Add user rows
	for _, user := range users {
		if !tf.options.ShowEmptyUsers && user.TotalSeconds == 0 {
			continue
		}
		output.WriteString(tf.padRight(user.UserEmail, emailWidth))
		output.WriteString(tf.padRight(user.UserName, nameWidth))
		output.WriteString(tf.padRight(user.TotalTime, timeWidth))
		output.WriteString("\n")
	}

	// Add total row
	output.WriteString(strings.Repeat("-", emailWidth))
	output.WriteString(strings.Repeat("-", nameWidth))
	output.WriteString(strings.Repeat("-", timeWidth))
	output.WriteString("\n")
	output.WriteString(tf.padRight("TOTAL", emailWidth))
	output.WriteString(tf.padRight("", nameWidth))
	output.WriteString(tf.padRight(totalTime, timeWidth))
	output.WriteString("\n")

	return output.String()
}

// createIssueTable creates a simple text table for issue data
func (tf *TableFormatter) createIssueTable(issues []types.IssueTimeEntry, userTotal string) string {
	if len(issues) == 0 {
		return "   No issues logged for this user.\n"
	}

	var output strings.Builder

	// Sort issues by key
	sortedIssues := make([]types.IssueTimeEntry, len(issues))
	copy(sortedIssues, issues)
	sort.Slice(sortedIssues, func(i, j int) bool {
		return sortedIssues[i].IssueKey < sortedIssues[j].IssueKey
	})

	// Calculate column widths
	keyWidth := len("Issue Key")
	summaryWidth := len("Issue Summary")
	timeWidth := len("Time Spent")

	for _, issue := range sortedIssues {
		if len(issue.IssueKey) > keyWidth {
			keyWidth = len(issue.IssueKey)
		}
		truncatedSummary := tf.truncateText(issue.IssueSummary, 60)
		if len(truncatedSummary) > summaryWidth {
			summaryWidth = len(truncatedSummary)
		}
		if len(issue.TotalTime) > timeWidth {
			timeWidth = len(issue.TotalTime)
		}
	}

	// Ensure minimum widths and add padding
	keyWidth = max(keyWidth, 12) + 2
	summaryWidth = max(summaryWidth, 30) + 2
	timeWidth = max(timeWidth, 10) + 2

	// Create header
	output.WriteString("   ")
	output.WriteString(tf.padRight("Issue Key", keyWidth))
	output.WriteString(tf.padRight("Issue Summary", summaryWidth))
	output.WriteString(tf.padRight("Time Spent", timeWidth))
	output.WriteString("\n")

	// Create separator
	output.WriteString("   ")
	output.WriteString(strings.Repeat("-", keyWidth))
	output.WriteString(strings.Repeat("-", summaryWidth))
	output.WriteString(strings.Repeat("-", timeWidth))
	output.WriteString("\n")

	// Add issue rows
	for _, issue := range sortedIssues {
		output.WriteString("   ")
		output.WriteString(tf.padRight(issue.IssueKey, keyWidth))
		output.WriteString(tf.padRight(tf.truncateText(issue.IssueSummary, 60), summaryWidth))
		output.WriteString(tf.padRight(issue.TotalTime, timeWidth))
		output.WriteString("\n")
	}

	// Add subtotal row
	output.WriteString("   ")
	output.WriteString(strings.Repeat("-", keyWidth))
	output.WriteString(strings.Repeat("-", summaryWidth))
	output.WriteString(strings.Repeat("-", timeWidth))
	output.WriteString("\n")
	output.WriteString("   ")
	output.WriteString(tf.padRight("SUBTOTAL", keyWidth))
	output.WriteString(tf.padRight("", summaryWidth))
	output.WriteString(tf.padRight(userTotal, timeWidth))
	output.WriteString("\n")

	return output.String()
}

// truncateText truncates text to specified length with ellipsis
func (tf *TableFormatter) truncateText(text string, maxLength int) string {
	if len(text) <= maxLength {
		return text
	}

	if maxLength <= 3 {
		return text[:maxLength]
	}

	return text[:maxLength-3] + "..."
}

// padRight pads string to the right with spaces
func (tf *TableFormatter) padRight(text string, width int) string {
	if len(text) >= width {
		return text
	}
	return text + strings.Repeat(" ", width-len(text))
}

// max returns the maximum of two integers
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// FormatError formats error messages in a user-friendly way
func (tf *TableFormatter) FormatError(err error) string {
	if err == nil {
		return ""
	}

	return fmt.Sprintf("❌ Error: %s\n", err.Error())
}

// FormatWarning formats warning messages
func (tf *TableFormatter) FormatWarning(message string) string {
	if message == "" {
		return ""
	}

	return fmt.Sprintf("⚠️  Warning: %s\n", message)
}

// FormatInfo formats informational messages
func (tf *TableFormatter) FormatInfo(message string) string {
	if message == "" {
		return ""
	}

	return fmt.Sprintf("ℹ️  Info: %s\n", message)
}

// formatUserSummary formats a single user entry for summary display
func (tf *TableFormatter) formatUserSummary(user types.UserTimeEntry) []string {
	return []string{
		user.UserEmail,
		user.UserName,
		user.TotalTime,
	}
}

// formatIssueEntry formats a single issue entry for detailed display
func (tf *TableFormatter) formatIssueEntry(issue types.IssueTimeEntry) []string {
	return []string{
		issue.IssueKey,
		tf.truncateText(issue.IssueSummary, 60),
		issue.TotalTime,
	}
}

// validateTableData performs basic validation on table data
func (tf *TableFormatter) validateTableData(data interface{}) error {
	if data == nil {
		return fmt.Errorf("table data is nil")
	}

	switch v := data.(type) {
	case *types.TimeTrackingSummary:
		if v.Project == "" {
			return fmt.Errorf("project name is required")
		}
		if v.Date == "" {
			return fmt.Errorf("date is required")
		}
	case *types.DetailedTimeTracking:
		if v.Project == "" {
			return fmt.Errorf("project name is required")
		}
		if v.Date == "" {
			return fmt.Errorf("date is required")
		}
	default:
		return fmt.Errorf("unsupported data type for table formatting")
	}

	return nil
}

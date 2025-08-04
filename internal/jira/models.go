package jira

import (
	"encoding/json"
	"strings"
	"time"
)

// JiraConfig represents Jira client configuration
type JiraConfig struct {
	BaseURL  string
	APIKey   string
	Email    string
	Timezone string
}

// SearchResponse represents Jira search API response
type SearchResponse struct {
	Expand     string  `json:"expand,omitempty"`
	StartAt    int     `json:"startAt"`
	MaxResults int     `json:"maxResults"`
	Total      int     `json:"total"`
	Issues     []Issue `json:"issues"`
}

// Issue represents a Jira issue
type Issue struct {
	Expand string `json:"expand,omitempty"`
	ID     string `json:"id"`
	Self   string `json:"self"`
	Key    string `json:"key"`
	Fields Fields `json:"fields"`
}

// Fields represents issue fields
type Fields struct {
	Summary      string        `json:"summary"`
	Description  string        `json:"description,omitempty"`
	IssueType    IssueType     `json:"issuetype,omitempty"`
	Project      Project       `json:"project,omitempty"`
	Status       Status        `json:"status,omitempty"`
	Priority     Priority      `json:"priority,omitempty"`
	Assignee     *User         `json:"assignee,omitempty"`
	Reporter     *User         `json:"reporter,omitempty"`
	Created      string        `json:"created,omitempty"`
	Updated      string        `json:"updated,omitempty"`
	TimeTracking *TimeTracking `json:"timetracking,omitempty"`
}

// IssueType represents Jira issue type
type IssueType struct {
	Self        string `json:"self"`
	ID          string `json:"id"`
	Description string `json:"description"`
	IconURL     string `json:"iconUrl"`
	Name        string `json:"name"`
	Subtask     bool   `json:"subtask"`
}

// Project represents Jira project
type Project struct {
	Self           string     `json:"self"`
	ID             string     `json:"id"`
	Key            string     `json:"key"`
	Name           string     `json:"name"`
	ProjectTypeKey string     `json:"projectTypeKey,omitempty"`
	AvatarUrls     AvatarUrls `json:"avatarUrls,omitempty"`
}

// Status represents issue status
type Status struct {
	Self           string         `json:"self"`
	Description    string         `json:"description"`
	IconURL        string         `json:"iconUrl"`
	Name           string         `json:"name"`
	ID             string         `json:"id"`
	StatusCategory StatusCategory `json:"statusCategory"`
}

// StatusCategory represents status category
type StatusCategory struct {
	Self      string `json:"self"`
	ID        int    `json:"id"`
	Key       string `json:"key"`
	ColorName string `json:"colorName"`
	Name      string `json:"name"`
}

// Priority represents issue priority
type Priority struct {
	Self    string `json:"self"`
	IconURL string `json:"iconUrl"`
	Name    string `json:"name"`
	ID      string `json:"id"`
}

// User represents Jira user
type User struct {
	Self         string     `json:"self"`
	AccountID    string     `json:"accountId"`
	EmailAddress string     `json:"emailAddress"`
	DisplayName  string     `json:"displayName"`
	Active       bool       `json:"active"`
	TimeZone     string     `json:"timeZone,omitempty"`
	Locale       string     `json:"locale,omitempty"`
	AvatarUrls   AvatarUrls `json:"avatarUrls,omitempty"`
}

// AvatarUrls represents avatar URLs for users/projects
type AvatarUrls struct {
	Size16 string `json:"16x16,omitempty"`
	Size24 string `json:"24x24,omitempty"`
	Size32 string `json:"32x32,omitempty"`
	Size48 string `json:"48x48,omitempty"`
}

// WorklogResponse represents worklog API response
type WorklogResponse struct {
	StartAt    int       `json:"startAt"`
	MaxResults int       `json:"maxResults"`
	Total      int       `json:"total"`
	Worklogs   []Worklog `json:"worklogs"`
}

// JiraTime is a custom time type that handles Jira's timestamp format
type JiraTime time.Time

// UnmarshalJSON implements json.Unmarshaler interface
func (jt *JiraTime) UnmarshalJSON(data []byte) error {
	str := string(data)
	str = strings.Trim(str, `"`)

	// Handle Jira's timestamp format: 2023-12-01T10:00:00.000+0000
	// Convert +0000 to Z for RFC3339 parsing
	if strings.HasSuffix(str, "+0000") {
		str = strings.TrimSuffix(str, "+0000") + "Z"
	}

	t, err := time.Parse(time.RFC3339, str)
	if err != nil {
		// Try alternative format without milliseconds
		t, err = time.Parse("2006-01-02T15:04:05Z", str)
		if err != nil {
			return err
		}
	}

	*jt = JiraTime(t)
	return nil
}

// Time returns the underlying time.Time
func (jt JiraTime) Time() time.Time {
	return time.Time(jt)
}

// WorklogComment represents a worklog comment that can be either a string or Document object
type WorklogComment struct {
	text string
}

// UnmarshalJSON implements json.Unmarshaler to handle both string and Document formats
func (wc *WorklogComment) UnmarshalJSON(data []byte) error {
	// First try to unmarshal as a string
	var str string
	if err := json.Unmarshal(data, &str); err == nil {
		wc.text = str
		return nil
	}

	// If that fails, try to unmarshal as a Document object
	var doc DocumentComment
	if err := json.Unmarshal(data, &doc); err == nil {
		wc.text = doc.ExtractText()
		return nil
	}

	// If both fail, it might be null or invalid - treat as empty string
	wc.text = ""
	return nil
}

// String returns the text content of the comment
func (wc WorklogComment) String() string {
	return wc.text
}

// NewWorklogComment creates a new WorklogComment from a string
func NewWorklogComment(text string) WorklogComment {
	return WorklogComment{text: text}
}

// MarshalJSON implements json.Marshaler
func (wc WorklogComment) MarshalJSON() ([]byte, error) {
	return json.Marshal(wc.text)
}

// DocumentComment represents the Atlassian Document Format
type DocumentComment struct {
	Type    string                   `json:"type"`
	Version int                      `json:"version"`
	Content []DocumentContentElement `json:"content"`
}

// DocumentContentElement represents an element in Document content
type DocumentContentElement struct {
	Type    string                   `json:"type"`
	Content []DocumentContentElement `json:"content,omitempty"`
	Text    string                   `json:"text,omitempty"`
}

// ExtractText recursively extracts text from Document structure
func (dc DocumentComment) ExtractText() string {
	return dc.extractTextFromElements(dc.Content)
}

// extractTextFromElements recursively extracts text from content elements
func (dc DocumentComment) extractTextFromElements(elements []DocumentContentElement) string {
	var result strings.Builder
	var hasContent bool

	for _, element := range elements {
		if element.Text != "" {
			// Add space before text if we already have content and this text doesn't start with space
			if hasContent && !strings.HasPrefix(element.Text, " ") && result.Len() > 0 {
				lastChar := result.String()[result.Len()-1:]
				if lastChar != " " && lastChar != "\n" && lastChar != "\t" {
					result.WriteString(" ")
				}
			}
			result.WriteString(element.Text)
			hasContent = true
		}

		if len(element.Content) > 0 {
			childText := dc.extractTextFromElements(element.Content)
			if childText != "" {
				// Add space before child content if needed
				if hasContent && !strings.HasPrefix(childText, " ") && result.Len() > 0 {
					lastChar := result.String()[result.Len()-1:]
					if lastChar != " " && lastChar != "\n" && lastChar != "\t" {
						result.WriteString(" ")
					}
				}
				result.WriteString(childText)
				hasContent = true
			}
		}
	}

	return strings.TrimSpace(result.String())
}

// Worklog represents a worklog entry
type Worklog struct {
	Self             string         `json:"self"`
	Author           Author         `json:"author"`
	UpdateAuthor     Author         `json:"updateAuthor,omitempty"`
	Comment          WorklogComment `json:"comment,omitempty"`
	Created          JiraTime       `json:"created"`
	Updated          JiraTime       `json:"updated"`
	Started          JiraTime       `json:"started"`
	TimeSpent        string         `json:"timeSpent"`
	TimeSpentSeconds int            `json:"timeSpentSeconds"`
	ID               string         `json:"id"`
	IssueID          string         `json:"issueId"`
}

// Author represents worklog author
type Author struct {
	Self         string     `json:"self"`
	AccountID    string     `json:"accountId"`
	EmailAddress string     `json:"emailAddress"`
	DisplayName  string     `json:"displayName"`
	Active       bool       `json:"active"`
	TimeZone     string     `json:"timeZone,omitempty"`
	AvatarUrls   AvatarUrls `json:"avatarUrls,omitempty"`
}

// UserInfo represents current user information from /myself endpoint
type UserInfo struct {
	Self         string     `json:"self"`
	AccountID    string     `json:"accountId"`
	EmailAddress string     `json:"emailAddress"`
	DisplayName  string     `json:"displayName"`
	Active       bool       `json:"active"`
	TimeZone     string     `json:"timeZone"`
	Locale       string     `json:"locale"`
	Groups       Groups     `json:"groups,omitempty"`
	AvatarUrls   AvatarUrls `json:"avatarUrls,omitempty"`
}

// Groups represents user groups
type Groups struct {
	Size  int           `json:"size"`
	Items []GroupDetail `json:"items"`
}

// GroupDetail represents group information
type GroupDetail struct {
	Name string `json:"name"`
	Self string `json:"self"`
}

// ErrorResponse represents Jira API error response
type ErrorResponse struct {
	ErrorMessages   []string          `json:"errorMessages"`
	Errors          map[string]string `json:"errors"`
	WarningMessages []string          `json:"warningMessages,omitempty"`
}

// TimezoneHandler represents timezone handling utilities
type TimezoneHandler struct {
	userTimezone *time.Location
	fallbackUTC  bool
}

// NewTimezoneHandler creates a new timezone handler
func NewTimezoneHandler(timezone string) (*TimezoneHandler, error) {
	if timezone == "" {
		timezone = "UTC"
	}

	loc, err := time.LoadLocation(timezone)
	if err != nil {
		// Fallback to UTC if timezone is invalid
		loc = time.UTC
		return &TimezoneHandler{
			userTimezone: loc,
			fallbackUTC:  true,
		}, nil
	}

	return &TimezoneHandler{
		userTimezone: loc,
		fallbackUTC:  false,
	}, nil
}

// GetDayBounds returns start and end time for a given date in user timezone
func (th *TimezoneHandler) GetDayBounds(date string) (start, end time.Time, err error) {
	// Parse date in user timezone
	startTime, err := time.ParseInLocation("2006-01-02", date, th.userTimezone)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}

	// Start of day in user timezone
	start = startTime

	// End of day in user timezone (23:59:59)
	end = startTime.Add(24*time.Hour - time.Second)

	return start, end, nil
}

// IsWorklogInDay checks if worklog time falls within the specified day
func (th *TimezoneHandler) IsWorklogInDay(worklogTime time.Time, date string) (bool, error) {
	start, end, err := th.GetDayBounds(date)
	if err != nil {
		return false, err
	}

	// Convert worklog time to user timezone
	worklogInUserTZ := worklogTime.In(th.userTimezone)
	startInUserTZ := start.In(th.userTimezone)
	endInUserTZ := end.In(th.userTimezone)

	return !worklogInUserTZ.Before(startInUserTZ) && !worklogInUserTZ.After(endInUserTZ), nil
}

// FormatForJQL formats time for JQL query (UTC format)
func (th *TimezoneHandler) FormatForJQL(t time.Time) string {
	// Convert to UTC for JQL query
	utcTime := t.UTC()
	return utcTime.Format("2006-01-02 15:04")
}

// IsFallbackUTC returns true if handler fell back to UTC due to invalid timezone
func (th *TimezoneHandler) IsFallbackUTC() bool {
	return th.fallbackUTC
}

// GetTimezone returns the timezone name
func (th *TimezoneHandler) GetTimezone() string {
	return th.userTimezone.String()
}

// RetryConfig represents retry configuration for API calls
type RetryConfig struct {
	MaxAttempts int
	BaseDelay   time.Duration
	MaxDelay    time.Duration
}

// DefaultRetryConfig returns default retry configuration
func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxAttempts: 5,
		BaseDelay:   1 * time.Second,
		MaxDelay:    16 * time.Second,
	}
}

// TimeTracking represents time tracking information
type TimeTracking struct {
	OriginalEstimate         string `json:"originalEstimate"`
	RemainingEstimate        string `json:"remainingEstimate"`
	TimeSpent                string `json:"timeSpent"`
	OriginalEstimateSeconds  int    `json:"originalEstimateSeconds"`
	RemainingEstimateSeconds int    `json:"remainingEstimateSeconds"`
	TimeSpentSeconds         int    `json:"timeSpentSeconds"`
}

// CalculateBackoffDelay calculates exponential backoff delay
func (rc RetryConfig) CalculateBackoffDelay(attempt int) time.Duration {
	if attempt <= 0 {
		return rc.BaseDelay
	}

	delay := rc.BaseDelay
	for i := 1; i < attempt && delay < rc.MaxDelay; i++ {
		delay *= 2
	}

	if delay > rc.MaxDelay {
		delay = rc.MaxDelay
	}

	return delay
}

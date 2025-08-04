package jira

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/artembykov/jira_day_tracking/internal/jira"
)

func TestWorklogComment_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "simple string comment",
			input:    `"Fixed the bug"`,
			expected: "Fixed the bug",
		},
		{
			name:     "empty string comment",
			input:    `""`,
			expected: "",
		},
		{
			name: "document format with single paragraph",
			input: `{
				"type": "doc",
				"version": 1,
				"content": [
					{
						"type": "paragraph",
						"content": [
							{
								"type": "text",
								"text": "Working on authentication logic"
							}
						]
					}
				]
			}`,
			expected: "Working on authentication logic",
		},
		{
			name: "document format with multiple paragraphs",
			input: `{
				"type": "doc",
				"version": 1,
				"content": [
					{
						"type": "paragraph",
						"content": [
							{
								"type": "text",
								"text": "First paragraph"
							}
						]
					},
					{
						"type": "paragraph",
						"content": [
							{
								"type": "text",
								"text": "Second paragraph"
							}
						]
					}
				]
			}`,
			expected: "First paragraph Second paragraph",
		},
		{
			name: "document format with mixed content",
			input: `{
				"type": "doc",
				"version": 1,
				"content": [
					{
						"type": "paragraph",
						"content": [
							{
								"type": "text",
								"text": "Fixed issue "
							},
							{
								"type": "text",
								"text": "AS-1234"
							},
							{
								"type": "text",
								"text": " in backend"
							}
						]
					}
				]
			}`,
			expected: "Fixed issue AS-1234 in backend",
		},
		{
			name: "document format with nested content",
			input: `{
				"type": "doc",
				"version": 1,
				"content": [
					{
						"type": "paragraph",
						"content": [
							{
								"type": "text",
								"text": "Main task: "
							},
							{
								"type": "orderedList",
								"content": [
									{
										"type": "listItem",
										"content": [
											{
												"type": "paragraph",
												"content": [
													{
														"type": "text",
														"text": "Subtask 1"
													}
												]
											}
										]
									}
								]
							}
						]
					}
				]
			}`,
			expected: "Main task: Subtask 1",
		},
		{
			name:     "empty document",
			input:    `{"type": "doc", "version": 1, "content": []}`,
			expected: "",
		},
		{
			name:     "null comment",
			input:    `null`,
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var comment jira.WorklogComment
			err := json.Unmarshal([]byte(tt.input), &comment)

			require.NoError(t, err)
			assert.Equal(t, tt.expected, comment.String())
		})
	}
}

func TestWorklogComment_MarshalJSON(t *testing.T) {
	tests := []struct {
		name     string
		comment  jira.WorklogComment
		expected string
	}{
		{
			name:     "simple string",
			comment:  jira.NewWorklogComment("Fixed the bug"),
			expected: `"Fixed the bug"`,
		},
		{
			name:     "empty string",
			comment:  jira.NewWorklogComment(""),
			expected: `""`,
		},
		{
			name:     "string with special characters",
			comment:  jira.NewWorklogComment("Fixed bug with \"quotes\" and \n newlines"),
			expected: `"Fixed bug with \"quotes\" and \n newlines"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := json.Marshal(tt.comment)
			require.NoError(t, err)
			assert.Equal(t, tt.expected, string(result))
		})
	}
}

func TestWorklogComment_String(t *testing.T) {
	tests := []struct {
		name     string
		comment  jira.WorklogComment
		expected string
	}{
		{
			name:     "simple comment",
			comment:  jira.NewWorklogComment("Test comment"),
			expected: "Test comment",
		},
		{
			name:     "empty comment",
			comment:  jira.NewWorklogComment(""),
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.comment.String())
		})
	}
}

func TestNewWorklogComment(t *testing.T) {
	text := "Test comment"
	comment := jira.NewWorklogComment(text)
	assert.Equal(t, text, comment.String())
}

func TestWorklog_WithDocumentComment(t *testing.T) {
	// Test that a full Worklog struct can be unmarshaled with Document comment
	worklogJSON := `{
		"self": "https://test.atlassian.net/rest/api/3/issue/10001/worklog/10000",
		"author": {
			"self": "https://test.atlassian.net/rest/api/3/user?accountId=user123",
			"accountId": "user123",
			"emailAddress": "test@example.com",
			"displayName": "Test User",
			"active": true
		},
		"comment": {
			"type": "doc",
			"version": 1,
			"content": [
				{
					"type": "paragraph",
					"content": [
						{
							"type": "text",
							"text": "Worked on feature implementation"
						}
					]
				}
			]
		},
		"created": "2023-12-01T10:00:00.000+0000",
		"updated": "2023-12-01T10:00:00.000+0000",
		"started": "2023-12-01T09:00:00.000+0000",
		"timeSpent": "2h",
		"timeSpentSeconds": 7200,
		"id": "10000",
		"issueId": "10001"
	}`

	var worklog jira.Worklog
	err := json.Unmarshal([]byte(worklogJSON), &worklog)

	require.NoError(t, err)
	assert.Equal(t, "10000", worklog.ID)
	assert.Equal(t, "10001", worklog.IssueID)
	assert.Equal(t, "user123", worklog.Author.AccountID)
	assert.Equal(t, "test@example.com", worklog.Author.EmailAddress)
	assert.Equal(t, "Test User", worklog.Author.DisplayName)
	assert.Equal(t, "Worked on feature implementation", worklog.Comment.String())
	assert.Equal(t, "2h", worklog.TimeSpent)
	assert.Equal(t, 7200, worklog.TimeSpentSeconds)
}

func TestWorklog_WithStringComment(t *testing.T) {
	// Test that a full Worklog struct can be unmarshaled with string comment
	worklogJSON := `{
		"self": "https://test.atlassian.net/rest/api/3/issue/10001/worklog/10000",
		"author": {
			"self": "https://test.atlassian.net/rest/api/3/user?accountId=user123",
			"accountId": "user123",
			"emailAddress": "test@example.com",
			"displayName": "Test User",
			"active": true
		},
		"comment": "Simple string comment",
		"created": "2023-12-01T10:00:00.000+0000",
		"updated": "2023-12-01T10:00:00.000+0000",
		"started": "2023-12-01T09:00:00.000+0000",
		"timeSpent": "2h",
		"timeSpentSeconds": 7200,
		"id": "10000",
		"issueId": "10001"
	}`

	var worklog jira.Worklog
	err := json.Unmarshal([]byte(worklogJSON), &worklog)

	require.NoError(t, err)
	assert.Equal(t, "10000", worklog.ID)
	assert.Equal(t, "10001", worklog.IssueID)
	assert.Equal(t, "user123", worklog.Author.AccountID)
	assert.Equal(t, "test@example.com", worklog.Author.EmailAddress)
	assert.Equal(t, "Test User", worklog.Author.DisplayName)
	assert.Equal(t, "Simple string comment", worklog.Comment.String())
	assert.Equal(t, "2h", worklog.TimeSpent)
	assert.Equal(t, 7200, worklog.TimeSpentSeconds)
}

func TestDocumentComment_ExtractText(t *testing.T) {
	tests := []struct {
		name     string
		doc      jira.DocumentComment
		expected string
	}{
		{
			name: "single paragraph with text",
			doc: jira.DocumentComment{
				Type:    "doc",
				Version: 1,
				Content: []jira.DocumentContentElement{
					{
						Type: "paragraph",
						Content: []jira.DocumentContentElement{
							{
								Type: "text",
								Text: "Hello world",
							},
						},
					},
				},
			},
			expected: "Hello world",
		},
		{
			name: "multiple text elements",
			doc: jira.DocumentComment{
				Type:    "doc",
				Version: 1,
				Content: []jira.DocumentContentElement{
					{
						Type: "paragraph",
						Content: []jira.DocumentContentElement{
							{
								Type: "text",
								Text: "Hello ",
							},
							{
								Type: "text",
								Text: "world",
							},
						},
					},
				},
			},
			expected: "Hello world",
		},
		{
			name: "empty document",
			doc: jira.DocumentComment{
				Type:    "doc",
				Version: 1,
				Content: []jira.DocumentContentElement{},
			},
			expected: "",
		},
		{
			name: "nested content",
			doc: jira.DocumentComment{
				Type:    "doc",
				Version: 1,
				Content: []jira.DocumentContentElement{
					{
						Type: "paragraph",
						Content: []jira.DocumentContentElement{
							{
								Type: "text",
								Text: "Outer ",
							},
							{
								Type: "strong",
								Content: []jira.DocumentContentElement{
									{
										Type: "text",
										Text: "inner",
									},
								},
							},
							{
								Type: "text",
								Text: " text",
							},
						},
					},
				},
			},
			expected: "Outer inner text",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.doc.ExtractText()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestWorklogComment_OriginalErrorScenario(t *testing.T) {
	// This test simulates the original error scenario where JIRA returns
	// a Document object instead of a string for the comment field
	worklogResponseJSON := `{
		"startAt": 0,
		"maxResults": 50,
		"total": 1,
		"worklogs": [
			{
				"self": "https://test.atlassian.net/rest/api/3/issue/AS-5686/worklog/10000",
				"author": {
					"self": "https://test.atlassian.net/rest/api/3/user?accountId=user123",
					"accountId": "user123",
					"emailAddress": "test@example.com",
					"displayName": "Test User",
					"active": true
				},
				"comment": {
					"type": "doc",
					"version": 1,
					"content": [
						{
							"type": "paragraph",
							"content": [
								{
									"type": "text",
									"text": "Fixed authentication issue in AS-5686"
								}
							]
						}
					]
				},
				"created": "2023-12-01T10:00:00.000+0000",
				"updated": "2023-12-01T10:00:00.000+0000",
				"started": "2023-12-01T09:00:00.000+0000",
				"timeSpent": "2h",
				"timeSpentSeconds": 7200,
				"id": "10000",
				"issueId": "AS-5686"
			}
		]
	}`

	var response jira.WorklogResponse
	err := json.Unmarshal([]byte(worklogResponseJSON), &response)

	// This should NOT fail with the original error:
	// "json: cannot unmarshal object into Go struct field Worklog.worklogs.comment of type string"
	require.NoError(t, err, "Should be able to unmarshal worklog response with Document comment")

	assert.Equal(t, 1, response.Total)
	assert.Len(t, response.Worklogs, 1)

	worklog := response.Worklogs[0]
	assert.Equal(t, "10000", worklog.ID)
	assert.Equal(t, "AS-5686", worklog.IssueID)
	assert.Equal(t, "user123", worklog.Author.AccountID)
	assert.Equal(t, "test@example.com", worklog.Author.EmailAddress)
	assert.Equal(t, "Test User", worklog.Author.DisplayName)
	assert.Equal(t, "Fixed authentication issue in AS-5686", worklog.Comment.String())
	assert.Equal(t, "2h", worklog.TimeSpent)
	assert.Equal(t, 7200, worklog.TimeSpentSeconds)
}

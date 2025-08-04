package formatter

import (
	"fmt"
	"testing"

	"github.com/artembykov/jira_day_tracking/pkg/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFormatterType_IsValid(t *testing.T) {
	tests := []struct {
		name     string
		ft       FormatterType
		expected bool
	}{
		{
			name:     "table formatter type",
			ft:       TableFormatterType,
			expected: true,
		},
		{
			name:     "json formatter type",
			ft:       JSONFormatterType,
			expected: true,
		},
		{
			name:     "invalid formatter type",
			ft:       FormatterType("invalid"),
			expected: false,
		},
		{
			name:     "empty formatter type",
			ft:       FormatterType(""),
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.ft.IsValid())
		})
	}
}

func TestFormatterType_String(t *testing.T) {
	tests := []struct {
		name     string
		ft       FormatterType
		expected string
	}{
		{
			name:     "table formatter type",
			ft:       TableFormatterType,
			expected: "table",
		},
		{
			name:     "json formatter type",
			ft:       JSONFormatterType,
			expected: "json",
		},
		{
			name:     "custom formatter type",
			ft:       FormatterType("custom"),
			expected: "custom",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.ft.String())
		})
	}
}

func TestDefaultFormatterOptions(t *testing.T) {
	options := DefaultFormatterOptions()

	assert.NotNil(t, options)
	assert.True(t, options.PrettyPrint)
	assert.False(t, options.ShowEmptyUsers)
	assert.Equal(t, 120, options.MaxTableWidth)
	assert.False(t, options.ColorOutput)
}

func TestNewFormatterFactory(t *testing.T) {
	tests := []struct {
		name     string
		options  *FormatterOptions
		expected *FormatterOptions
	}{
		{
			name:     "nil options",
			options:  nil,
			expected: DefaultFormatterOptions(),
		},
		{
			name: "custom options",
			options: &FormatterOptions{
				PrettyPrint:    false,
				ShowEmptyUsers: true,
				MaxTableWidth:  80,
				ColorOutput:    true,
			},
			expected: &FormatterOptions{
				PrettyPrint:    false,
				ShowEmptyUsers: true,
				MaxTableWidth:  80,
				ColorOutput:    true,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			factory := NewFormatterFactory(tt.options)
			assert.NotNil(t, factory)
			assert.Equal(t, tt.expected, factory.options)
		})
	}
}

func TestFormatterFactory_CreateFormatter(t *testing.T) {
	factory := NewFormatterFactory(nil)

	tests := []struct {
		name          string
		formatterType FormatterType
		expectError   bool
		expectedType  interface{}
	}{
		{
			name:          "create table formatter",
			formatterType: TableFormatterType,
			expectError:   false,
			expectedType:  &TableFormatter{},
		},
		{
			name:          "create json formatter",
			formatterType: JSONFormatterType,
			expectError:   false,
			expectedType:  &JSONFormatter{},
		},
		{
			name:          "unsupported formatter type",
			formatterType: FormatterType("unsupported"),
			expectError:   true,
			expectedType:  nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			formatter, err := factory.CreateFormatter(tt.formatterType)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, formatter)
				assert.Contains(t, err.Error(), "unsupported formatter type")
				return
			}

			require.NoError(t, err)
			assert.NotNil(t, formatter)
			assert.IsType(t, tt.expectedType, formatter)
		})
	}
}

func TestFormatterFactory_CreateFormatterWithOptions(t *testing.T) {
	customOptions := &FormatterOptions{
		PrettyPrint:    false,
		ShowEmptyUsers: true,
		MaxTableWidth:  80,
		ColorOutput:    true,
	}

	factory := NewFormatterFactory(customOptions)

	t.Run("table formatter with custom options", func(t *testing.T) {
		formatter, err := factory.CreateFormatter(TableFormatterType)
		require.NoError(t, err)

		tableFormatter, ok := formatter.(*TableFormatter)
		require.True(t, ok)
		assert.Equal(t, customOptions, tableFormatter.options)
	})

	t.Run("json formatter with custom options", func(t *testing.T) {
		formatter, err := factory.CreateFormatter(JSONFormatterType)
		require.NoError(t, err)

		jsonFormatter, ok := formatter.(*JSONFormatter)
		require.True(t, ok)
		assert.Equal(t, customOptions, jsonFormatter.options)
	})
}

func TestFormatData(t *testing.T) {
	summary := &types.TimeTrackingSummary{
		Project:   "TEST",
		Date:      "2023-12-01",
		TotalTime: "8h",
		Users: []types.UserTimeEntry{
			{
				UserEmail:    "test@example.com",
				UserName:     "Test User",
				TotalTime:    "8h",
				TotalSeconds: 28800,
			},
		},
	}

	detailed := &types.DetailedTimeTracking{
		Project:   "TEST",
		Date:      "2023-12-01",
		TotalTime: "8h",
		Users: []types.DetailedUserEntry{
			{
				UserEmail:    "test@example.com",
				UserName:     "Test User",
				TotalTime:    "8h",
				TotalSeconds: 28800,
				Issues: []types.IssueTimeEntry{
					{
						IssueKey:     "TEST-123",
						IssueSummary: "Test issue",
						TotalTime:    "8h",
						TotalSeconds: 28800,
					},
				},
			},
		},
	}

	tests := []struct {
		name          string
		formatterType FormatterType
		summary       *types.TimeTrackingSummary
		detailed      *types.DetailedTimeTracking
		options       *FormatterOptions
		expectError   bool
	}{
		{
			name:          "format summary with table formatter",
			formatterType: TableFormatterType,
			summary:       summary,
			detailed:      nil,
			options:       nil,
			expectError:   false,
		},
		{
			name:          "format detailed with table formatter",
			formatterType: TableFormatterType,
			summary:       nil,
			detailed:      detailed,
			options:       nil,
			expectError:   false,
		},
		{
			name:          "format summary with json formatter",
			formatterType: JSONFormatterType,
			summary:       summary,
			detailed:      nil,
			options:       nil,
			expectError:   false,
		},
		{
			name:          "format detailed with json formatter",
			formatterType: JSONFormatterType,
			summary:       nil,
			detailed:      detailed,
			options:       nil,
			expectError:   false,
		},
		{
			name:          "prefer detailed over summary",
			formatterType: JSONFormatterType,
			summary:       summary,
			detailed:      detailed,
			options:       nil,
			expectError:   false,
		},
		{
			name:          "no data provided",
			formatterType: TableFormatterType,
			summary:       nil,
			detailed:      nil,
			options:       nil,
			expectError:   true,
		},
		{
			name:          "unsupported formatter type",
			formatterType: FormatterType("unsupported"),
			summary:       summary,
			detailed:      nil,
			options:       nil,
			expectError:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := FormatData(tt.formatterType, tt.summary, tt.detailed, tt.options)

			if tt.expectError {
				assert.Error(t, err)
				assert.Empty(t, result)
				return
			}

			require.NoError(t, err)
			assert.NotEmpty(t, result)
		})
	}
}

func TestValidateFormatterType(t *testing.T) {
	tests := []struct {
		name             string
		formatterTypeStr string
		expectError      bool
	}{
		{
			name:             "valid table type",
			formatterTypeStr: "table",
			expectError:      false,
		},
		{
			name:             "valid json type",
			formatterTypeStr: "json",
			expectError:      false,
		},
		{
			name:             "invalid type",
			formatterTypeStr: "xml",
			expectError:      true,
		},
		{
			name:             "empty string",
			formatterTypeStr: "",
			expectError:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateFormatterType(tt.formatterTypeStr)

			if tt.expectError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "unsupported formatter type")
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestGetSupportedFormatterTypes(t *testing.T) {
	types := GetSupportedFormatterTypes()

	assert.NotEmpty(t, types)
	assert.Contains(t, types, TableFormatterType)
	assert.Contains(t, types, JSONFormatterType)
	assert.Len(t, types, 2)
}

func TestGetSupportedFormatterTypeStrings(t *testing.T) {
	typeStrings := GetSupportedFormatterTypeStrings()

	assert.NotEmpty(t, typeStrings)
	assert.Contains(t, typeStrings, "table")
	assert.Contains(t, typeStrings, "json")
	assert.Len(t, typeStrings, 2)
}

func TestFormatterInterface(t *testing.T) {
	// Test that both formatters implement the Formatter interface correctly
	summary := &types.TimeTrackingSummary{
		Project:   "TEST",
		Date:      "2023-12-01",
		TotalTime: "8h",
		Users: []types.UserTimeEntry{
			{
				UserEmail:    "test@example.com",
				UserName:     "Test User",
				TotalTime:    "8h",
				TotalSeconds: 28800,
			},
		},
	}

	detailed := &types.DetailedTimeTracking{
		Project:   "TEST",
		Date:      "2023-12-01",
		TotalTime: "8h",
		Users: []types.DetailedUserEntry{
			{
				UserEmail:    "test@example.com",
				UserName:     "Test User",
				TotalTime:    "8h",
				TotalSeconds: 28800,
				Issues: []types.IssueTimeEntry{
					{
						IssueKey:     "TEST-123",
						IssueSummary: "Test issue",
						TotalTime:    "8h",
						TotalSeconds: 28800,
					},
				},
			},
		},
	}

	formatters := []Formatter{
		NewTableFormatter(nil),
		NewJSONFormatter(nil),
	}

	for i, formatter := range formatters {
		t.Run(fmt.Sprintf("formatter_%d", i), func(t *testing.T) {
			// Test FormatSummary
			result, err := formatter.FormatSummary(summary)
			require.NoError(t, err)
			assert.NotEmpty(t, result)

			// Test FormatDetailed
			result, err = formatter.FormatDetailed(detailed)
			require.NoError(t, err)
			assert.NotEmpty(t, result)
		})
	}
}

func TestFormatterOptions_DeepCopy(t *testing.T) {
	original := &FormatterOptions{
		PrettyPrint:    true,
		ShowEmptyUsers: false,
		MaxTableWidth:  100,
		ColorOutput:    true,
	}

	// Create a copy by value assignment
	copy := *original

	// Modify the copy
	copy.PrettyPrint = false
	copy.ShowEmptyUsers = true

	// Original should remain unchanged
	assert.True(t, original.PrettyPrint)
	assert.False(t, original.ShowEmptyUsers)
	assert.Equal(t, 100, original.MaxTableWidth)
	assert.True(t, original.ColorOutput)

	// Copy should have modified values
	assert.False(t, copy.PrettyPrint)
	assert.True(t, copy.ShowEmptyUsers)
	assert.Equal(t, 100, copy.MaxTableWidth)
	assert.True(t, copy.ColorOutput)
}

func TestFormatterConstantsConsistency(t *testing.T) {
	// Ensure constants are consistent with types package
	assert.Equal(t, string(types.OutputFormatTable), string(TableFormatterType))
	assert.Equal(t, string(types.OutputFormatJSON), string(JSONFormatterType))
}

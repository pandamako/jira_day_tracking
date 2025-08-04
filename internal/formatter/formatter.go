package formatter

import (
	"fmt"

	"github.com/artembykov/jira_day_tracking/pkg/types"
)

// Formatter defines the interface for formatting time tracking data
type Formatter interface {
	// FormatSummary formats TimeTrackingSummary data (brief mode without issue breakdown)
	FormatSummary(summary *types.TimeTrackingSummary) (string, error)

	// FormatDetailed formats DetailedTimeTracking data (detailed mode with issue breakdown)
	FormatDetailed(detailed *types.DetailedTimeTracking) (string, error)
}

// FormatterType represents the type of formatter
type FormatterType string

const (
	TableFormatterType FormatterType = "table"
	JSONFormatterType  FormatterType = "json"
)

// IsValid checks if the formatter type is supported
func (ft FormatterType) IsValid() bool {
	switch ft {
	case TableFormatterType, JSONFormatterType:
		return true
	default:
		return false
	}
}

// String returns string representation of FormatterType
func (ft FormatterType) String() string {
	return string(ft)
}

// FormatterOptions holds configuration options for formatters
type FormatterOptions struct {
	// PrettyPrint enables pretty printing (mainly for JSON)
	PrettyPrint bool

	// ShowEmptyUsers includes users with zero time in output
	ShowEmptyUsers bool

	// MaxTableWidth limits table width for table formatter
	MaxTableWidth int

	// ColorOutput enables colored output (for table formatter)
	ColorOutput bool
}

// DefaultFormatterOptions returns default options for formatters
func DefaultFormatterOptions() *FormatterOptions {
	return &FormatterOptions{
		PrettyPrint:    true,
		ShowEmptyUsers: false,
		MaxTableWidth:  120,
		ColorOutput:    false, // Disabled by default for compatibility
	}
}

// FormatterFactory creates formatters based on type
type FormatterFactory struct {
	options *FormatterOptions
}

// NewFormatterFactory creates a new formatter factory with given options
func NewFormatterFactory(options *FormatterOptions) *FormatterFactory {
	if options == nil {
		options = DefaultFormatterOptions()
	}

	return &FormatterFactory{
		options: options,
	}
}

// CreateFormatter creates a formatter instance based on the specified type
func (ff *FormatterFactory) CreateFormatter(formatterType FormatterType) (Formatter, error) {
	switch formatterType {
	case TableFormatterType:
		return NewTableFormatter(ff.options), nil
	case JSONFormatterType:
		return NewJSONFormatter(ff.options), nil
	default:
		return nil, fmt.Errorf("unsupported formatter type: %s", formatterType)
	}
}

// FormatData is a convenience function that creates a formatter and formats data
func FormatData(formatterType FormatterType, summary *types.TimeTrackingSummary, detailed *types.DetailedTimeTracking, options *FormatterOptions) (string, error) {
	factory := NewFormatterFactory(options)
	formatter, err := factory.CreateFormatter(formatterType)
	if err != nil {
		return "", fmt.Errorf("failed to create formatter: %w", err)
	}

	// Format based on data availability
	if detailed != nil {
		return formatter.FormatDetailed(detailed)
	} else if summary != nil {
		return formatter.FormatSummary(summary)
	}

	return "", fmt.Errorf("no data provided to format")
}

// ValidateFormatterType validates if the formatter type string is supported
func ValidateFormatterType(formatterTypeStr string) error {
	formatterType := FormatterType(formatterTypeStr)
	if !formatterType.IsValid() {
		return fmt.Errorf("unsupported formatter type: %s (supported: table, json)", formatterTypeStr)
	}
	return nil
}

// GetSupportedFormatterTypes returns a list of supported formatter types
func GetSupportedFormatterTypes() []FormatterType {
	return []FormatterType{
		TableFormatterType,
		JSONFormatterType,
	}
}

// GetSupportedFormatterTypeStrings returns a list of supported formatter type strings
func GetSupportedFormatterTypeStrings() []string {
	types := GetSupportedFormatterTypes()
	result := make([]string, len(types))
	for i, t := range types {
		result[i] = t.String()
	}
	return result
}

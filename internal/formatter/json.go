package formatter

import (
	"encoding/json"
	"fmt"

	"github.com/artembykov/jira_day_tracking/pkg/types"
)

// JSONFormatter implements Formatter interface for JSON output
type JSONFormatter struct {
	options *FormatterOptions
}

// NewJSONFormatter creates a new JSON formatter
func NewJSONFormatter(options *FormatterOptions) *JSONFormatter {
	if options == nil {
		options = DefaultFormatterOptions()
	}

	return &JSONFormatter{
		options: options,
	}
}

// FormatSummary formats TimeTrackingSummary data as JSON
func (jf *JSONFormatter) FormatSummary(summary *types.TimeTrackingSummary) (string, error) {
	if summary == nil {
		return "", fmt.Errorf("summary data is nil")
	}

	// Validate required fields
	if err := jf.validateSummaryData(summary); err != nil {
		return "", fmt.Errorf("invalid summary data: %w", err)
	}

	// Create output structure
	output := &JSONSummaryOutput{
		Status:  "success",
		Message: "Time tracking data retrieved successfully",
		Data:    summary,
	}

	// Handle no data case
	if summary.NoDataFound || len(summary.Users) == 0 {
		output.Status = "no_data"
		output.Message = "No time tracking data found for the specified date and project"
	}

	return jf.marshalJSON(output)
}

// FormatDetailed formats DetailedTimeTracking data as JSON
func (jf *JSONFormatter) FormatDetailed(detailed *types.DetailedTimeTracking) (string, error) {
	if detailed == nil {
		return "", fmt.Errorf("detailed data is nil")
	}

	// Validate required fields
	if err := jf.validateDetailedData(detailed); err != nil {
		return "", fmt.Errorf("invalid detailed data: %w", err)
	}

	// Create output structure
	output := &JSONDetailedOutput{
		Status:  "success",
		Message: "Detailed time tracking data retrieved successfully",
		Data:    detailed,
	}

	// Handle no data case
	if detailed.NoDataFound || len(detailed.Users) == 0 {
		output.Status = "no_data"
		output.Message = "No time tracking data found for the specified date and project"
	}

	return jf.marshalJSON(output)
}

// JSONSummaryOutput represents the JSON output structure for summary data
type JSONSummaryOutput struct {
	Status    string                     `json:"status"`
	Message   string                     `json:"message"`
	Data      *types.TimeTrackingSummary `json:"data"`
	Timestamp string                     `json:"timestamp,omitempty"`
}

// JSONDetailedOutput represents the JSON output structure for detailed data
type JSONDetailedOutput struct {
	Status    string                      `json:"status"`
	Message   string                      `json:"message"`
	Data      *types.DetailedTimeTracking `json:"data"`
	Timestamp string                      `json:"timestamp,omitempty"`
}

// JSONErrorOutput represents the JSON output structure for errors
type JSONErrorOutput struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Error   string `json:"error"`
}

// marshalJSON marshals data to JSON with optional pretty printing
func (jf *JSONFormatter) marshalJSON(data interface{}) (string, error) {
	var bytes []byte
	var err error

	if jf.options.PrettyPrint {
		bytes, err = json.MarshalIndent(data, "", "  ")
	} else {
		bytes, err = json.Marshal(data)
	}

	if err != nil {
		return "", fmt.Errorf("failed to marshal JSON: %w", err)
	}

	return string(bytes), nil
}

// validateSummaryData validates TimeTrackingSummary data
func (jf *JSONFormatter) validateSummaryData(summary *types.TimeTrackingSummary) error {
	if summary.Project == "" {
		return fmt.Errorf("project name is required")
	}
	if summary.Date == "" {
		return fmt.Errorf("date is required")
	}
	return nil
}

// validateDetailedData validates DetailedTimeTracking data
func (jf *JSONFormatter) validateDetailedData(detailed *types.DetailedTimeTracking) error {
	if detailed.Project == "" {
		return fmt.Errorf("project name is required")
	}
	if detailed.Date == "" {
		return fmt.Errorf("date is required")
	}
	return nil
}

// FormatError formats error messages as JSON
func (jf *JSONFormatter) FormatError(err error) (string, error) {
	if err == nil {
		return "", fmt.Errorf("error is nil")
	}

	output := &JSONErrorOutput{
		Status:  "error",
		Message: "An error occurred",
		Error:   err.Error(),
	}

	return jf.marshalJSON(output)
}

// FormatWarning formats warning messages as JSON
func (jf *JSONFormatter) FormatWarning(message string) (string, error) {
	if message == "" {
		return "", fmt.Errorf("warning message is empty")
	}

	output := map[string]interface{}{
		"status":  "warning",
		"message": message,
	}

	return jf.marshalJSON(output)
}

// FormatInfo formats informational messages as JSON
func (jf *JSONFormatter) FormatInfo(message string) (string, error) {
	if message == "" {
		return "", fmt.Errorf("info message is empty")
	}

	output := map[string]interface{}{
		"status":  "info",
		"message": message,
	}

	return jf.marshalJSON(output)
}

// FormatRawData formats raw data structures as JSON (utility method)
func (jf *JSONFormatter) FormatRawData(data interface{}) (string, error) {
	if data == nil {
		return "", fmt.Errorf("data is nil")
	}

	return jf.marshalJSON(data)
}

// ValidateJSON validates if a string is valid JSON
func (jf *JSONFormatter) ValidateJSON(jsonStr string) error {
	var result interface{}
	return json.Unmarshal([]byte(jsonStr), &result)
}

// CompactJSON removes unnecessary whitespace from JSON string
func (jf *JSONFormatter) CompactJSON(jsonStr string) (string, error) {
	var data interface{}
	if err := json.Unmarshal([]byte(jsonStr), &data); err != nil {
		return "", fmt.Errorf("invalid JSON: %w", err)
	}

	bytes, err := json.Marshal(data)
	if err != nil {
		return "", fmt.Errorf("failed to compact JSON: %w", err)
	}

	return string(bytes), nil
}

// PrettyJSON formats JSON string with indentation
func (jf *JSONFormatter) PrettyJSON(jsonStr string) (string, error) {
	var data interface{}
	if err := json.Unmarshal([]byte(jsonStr), &data); err != nil {
		return "", fmt.Errorf("invalid JSON: %w", err)
	}

	bytes, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to format JSON: %w", err)
	}

	return string(bytes), nil
}

// GetFormatterType returns the formatter type
func (jf *JSONFormatter) GetFormatterType() FormatterType {
	return JSONFormatterType
}

// IsCompact returns true if formatter is configured for compact output
func (jf *JSONFormatter) IsCompact() bool {
	return !jf.options.PrettyPrint
}

// SetPrettyPrint updates the pretty print option
func (jf *JSONFormatter) SetPrettyPrint(prettyPrint bool) {
	if jf.options == nil {
		jf.options = DefaultFormatterOptions()
	}
	jf.options.PrettyPrint = prettyPrint
}

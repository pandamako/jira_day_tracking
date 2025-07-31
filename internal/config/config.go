package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/artembykov/jira_day_tracking/pkg/types"
)

// Config represents application configuration
type Config struct {
	// Jira settings
	BaseURL  string `json:"baseUrl"`
	APIKey   string `json:"apiKey"`
	Email    string `json:"email"`
	Project  string `json:"project"`
	Date     string `json:"date"`
	Timezone string `json:"timezone,omitempty"`

	// Output settings
	Format   string `json:"format"`
	Detailed bool   `json:"detailed"`

	// HTTP settings
	Timeout      time.Duration `json:"timeout"`
	RetryCount   int           `json:"retryCount"`
	MaxRetryWait time.Duration `json:"maxRetryWait"`
}

// DefaultConfig returns default configuration
func DefaultConfig() *Config {
	return &Config{
		Format:       string(types.OutputFormatTable),
		Detailed:     false,
		Timeout:      30 * time.Second,
		RetryCount:   5,
		MaxRetryWait: 16 * time.Second,
	}
}

// LoadFromEnv loads configuration from environment variables
func LoadFromEnv() *Config {
	config := DefaultConfig()

	if baseURL := os.Getenv("JIRA_BASE_URL"); baseURL != "" {
		config.BaseURL = baseURL
	}

	if apiKey := os.Getenv("JIRA_API_KEY"); apiKey != "" {
		config.APIKey = apiKey
	}

	if email := os.Getenv("JIRA_EMAIL"); email != "" {
		config.Email = email
	}

	if project := os.Getenv("DEFAULT_PROJECT"); project != "" {
		config.Project = project
	}

	if format := os.Getenv("DEFAULT_FORMAT"); format != "" {
		config.Format = format
	}

	if detailed := os.Getenv("DEFAULT_DETAILED"); detailed != "" {
		if val, err := strconv.ParseBool(detailed); err == nil {
			config.Detailed = val
		}
	}

	if timeout := os.Getenv("HTTP_TIMEOUT"); timeout != "" {
		if val, err := time.ParseDuration(timeout); err == nil {
			config.Timeout = val
		}
	}

	if retryCount := os.Getenv("RETRY_ATTEMPTS"); retryCount != "" {
		if val, err := strconv.Atoi(retryCount); err == nil && val > 0 {
			config.RetryCount = val
		}
	}

	return config
}

// Validate validates the configuration
func (c *Config) Validate() error {
	if err := types.ValidateBaseURL(c.BaseURL); err != nil {
		return types.NewValidationError("baseUrl", err.Error())
	}

	if c.APIKey == "" {
		return types.NewValidationError("apiKey", "API key is required")
	}

	if err := types.ValidateEmail(c.Email); err != nil {
		return types.NewValidationError("email", err.Error())
	}

	if err := types.ValidateProjectKey(c.Project); err != nil {
		return types.NewValidationError("project", err.Error())
	}

	if err := types.ValidateDate(c.Date); err != nil {
		return types.NewValidationError("date", err.Error())
	}

	if !types.OutputFormat(c.Format).IsValid() {
		return types.NewValidationError("format", fmt.Sprintf("invalid output format: %s", c.Format))
	}

	if c.Timeout <= 0 {
		return types.NewValidationError("timeout", "timeout must be positive")
	}

	if c.RetryCount < 0 {
		return types.NewValidationError("retryCount", "retry count cannot be negative")
	}

	if c.MaxRetryWait <= 0 {
		return types.NewValidationError("maxRetryWait", "max retry wait must be positive")
	}

	return nil
}

// ValidateRequired validates only required fields for CLI usage
func (c *Config) ValidateRequired() error {
	required := []struct {
		field string
		value string
	}{
		{"baseUrl", c.BaseURL},
		{"apiKey", c.APIKey},
		{"email", c.Email},
		{"project", c.Project},
		{"date", c.Date},
	}

	for _, req := range required {
		if req.value == "" {
			return types.NewValidationError(req.field, fmt.Sprintf("%s is required", req.field))
		}
	}

	return c.Validate()
}

// Clone creates a copy of the configuration
func (c *Config) Clone() *Config {
	return &Config{
		BaseURL:      c.BaseURL,
		APIKey:       c.APIKey,
		Email:        c.Email,
		Project:      c.Project,
		Date:         c.Date,
		Timezone:     c.Timezone,
		Format:       c.Format,
		Detailed:     c.Detailed,
		Timeout:      c.Timeout,
		RetryCount:   c.RetryCount,
		MaxRetryWait: c.MaxRetryWait,
	}
}

// String returns string representation of config (without sensitive data)
func (c *Config) String() string {
	return fmt.Sprintf("Config{BaseURL: %s, Email: %s, Project: %s, Date: %s, Format: %s, Detailed: %v}",
		c.BaseURL, c.Email, c.Project, c.Date, c.Format, c.Detailed)
}

// IsDetailedMode returns true if detailed output is enabled
func (c *Config) IsDetailedMode() bool {
	return c.Detailed
}

// IsJSONFormat returns true if JSON format is selected
func (c *Config) IsJSONFormat() bool {
	return c.Format == string(types.OutputFormatJSON)
}

// IsTableFormat returns true if table format is selected
func (c *Config) IsTableFormat() bool {
	return c.Format == string(types.OutputFormatTable)
}

// GetOutputFormat returns the output format as typed enum
func (c *Config) GetOutputFormat() types.OutputFormat {
	return types.OutputFormat(c.Format)
}

// SetDefaults sets default values for optional fields
func (c *Config) SetDefaults() {
	if c.Format == "" {
		c.Format = string(types.OutputFormatTable)
	}

	if c.Timeout == 0 {
		c.Timeout = 30 * time.Second
	}

	if c.RetryCount == 0 {
		c.RetryCount = 5
	}

	if c.MaxRetryWait == 0 {
		c.MaxRetryWait = 16 * time.Second
	}
}

// MaskSensitiveData returns a copy with sensitive data masked for logging
func (c *Config) MaskSensitiveData() *Config {
	masked := c.Clone()
	if len(masked.APIKey) > 8 {
		masked.APIKey = masked.APIKey[:8] + "***"
	} else {
		masked.APIKey = "***"
	}
	return masked
}

// CLIFlags represents CLI flag configuration
type CLIFlags struct {
	BaseURL  *string
	APIKey   *string
	Email    *string
	Project  *string
	Date     *string
	Format   *string
	Detailed *bool
}

// MergeWithCLI merges CLI flags with config, CLI flags take precedence
func (c *Config) MergeWithCLI(flags *CLIFlags) {
	if flags.BaseURL != nil && *flags.BaseURL != "" {
		c.BaseURL = *flags.BaseURL
	}

	if flags.APIKey != nil && *flags.APIKey != "" {
		c.APIKey = *flags.APIKey
	}

	if flags.Email != nil && *flags.Email != "" {
		c.Email = *flags.Email
	}

	if flags.Project != nil && *flags.Project != "" {
		c.Project = *flags.Project
	}

	if flags.Date != nil && *flags.Date != "" {
		c.Date = *flags.Date
	}

	if flags.Format != nil && *flags.Format != "" {
		c.Format = *flags.Format
	}

	if flags.Detailed != nil {
		c.Detailed = *flags.Detailed
	}
}

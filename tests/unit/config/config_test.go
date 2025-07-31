package config

import (
	"os"
	"testing"
	"time"

	"github.com/artembykov/jira_day_tracking/internal/config"
	"github.com/artembykov/jira_day_tracking/pkg/types"
)

func TestDefaultConfig(t *testing.T) {
	cfg := config.DefaultConfig()

	if cfg == nil {
		t.Fatal("DefaultConfig() returned nil")
	}

	if cfg.Format != string(types.OutputFormatTable) {
		t.Errorf("DefaultConfig().Format = %s, want %s", cfg.Format, types.OutputFormatTable)
	}

	if cfg.Detailed != false {
		t.Errorf("DefaultConfig().Detailed = %v, want false", cfg.Detailed)
	}

	if cfg.Timeout != 30*time.Second {
		t.Errorf("DefaultConfig().Timeout = %v, want %v", cfg.Timeout, 30*time.Second)
	}

	if cfg.RetryCount != 5 {
		t.Errorf("DefaultConfig().RetryCount = %d, want 5", cfg.RetryCount)
	}

	if cfg.MaxRetryWait != 16*time.Second {
		t.Errorf("DefaultConfig().MaxRetryWait = %v, want %v", cfg.MaxRetryWait, 16*time.Second)
	}
}

func TestLoadFromEnv(t *testing.T) {
	// Save original env values
	originalEnv := map[string]string{
		"JIRA_BASE_URL":    os.Getenv("JIRA_BASE_URL"),
		"JIRA_API_KEY":     os.Getenv("JIRA_API_KEY"),
		"JIRA_EMAIL":       os.Getenv("JIRA_EMAIL"),
		"DEFAULT_PROJECT":  os.Getenv("DEFAULT_PROJECT"),
		"DEFAULT_FORMAT":   os.Getenv("DEFAULT_FORMAT"),
		"DEFAULT_DETAILED": os.Getenv("DEFAULT_DETAILED"),
		"HTTP_TIMEOUT":     os.Getenv("HTTP_TIMEOUT"),
		"RETRY_ATTEMPTS":   os.Getenv("RETRY_ATTEMPTS"),
	}

	// Clean up after test
	defer func() {
		for key, value := range originalEnv {
			if value == "" {
				os.Unsetenv(key)
			} else {
				os.Setenv(key, value)
			}
		}
	}()

	// Set test environment variables
	testEnv := map[string]string{
		"JIRA_BASE_URL":    "https://test.atlassian.net",
		"JIRA_API_KEY":     "test-api-key",
		"JIRA_EMAIL":       "test@company.com",
		"DEFAULT_PROJECT":  "TEST",
		"DEFAULT_FORMAT":   "json",
		"DEFAULT_DETAILED": "true",
		"HTTP_TIMEOUT":     "45s",
		"RETRY_ATTEMPTS":   "3",
	}

	for key, value := range testEnv {
		os.Setenv(key, value)
	}

	cfg := config.LoadFromEnv()

	if cfg.BaseURL != testEnv["JIRA_BASE_URL"] {
		t.Errorf("LoadFromEnv().BaseURL = %s, want %s", cfg.BaseURL, testEnv["JIRA_BASE_URL"])
	}

	if cfg.APIKey != testEnv["JIRA_API_KEY"] {
		t.Errorf("LoadFromEnv().APIKey = %s, want %s", cfg.APIKey, testEnv["JIRA_API_KEY"])
	}

	if cfg.Email != testEnv["JIRA_EMAIL"] {
		t.Errorf("LoadFromEnv().Email = %s, want %s", cfg.Email, testEnv["JIRA_EMAIL"])
	}

	if cfg.Project != testEnv["DEFAULT_PROJECT"] {
		t.Errorf("LoadFromEnv().Project = %s, want %s", cfg.Project, testEnv["DEFAULT_PROJECT"])
	}

	if cfg.Format != testEnv["DEFAULT_FORMAT"] {
		t.Errorf("LoadFromEnv().Format = %s, want %s", cfg.Format, testEnv["DEFAULT_FORMAT"])
	}

	if !cfg.Detailed {
		t.Errorf("LoadFromEnv().Detailed = %v, want true", cfg.Detailed)
	}

	if cfg.Timeout != 45*time.Second {
		t.Errorf("LoadFromEnv().Timeout = %v, want %v", cfg.Timeout, 45*time.Second)
	}

	if cfg.RetryCount != 3 {
		t.Errorf("LoadFromEnv().RetryCount = %d, want 3", cfg.RetryCount)
	}
}

func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name        string
		config      *config.Config
		expectError bool
		errorField  string
	}{
		{
			name: "valid config",
			config: &config.Config{
				BaseURL:      "https://company.atlassian.net",
				APIKey:       "test-key",
				Email:        "user@company.com",
				Project:      "TEST",
				Date:         "2023-12-01",
				Format:       "table",
				Timeout:      30 * time.Second,
				RetryCount:   5,
				MaxRetryWait: 16 * time.Second,
			},
			expectError: false,
		},
		{
			name: "invalid base URL",
			config: &config.Config{
				BaseURL:      "invalid-url",
				APIKey:       "test-key",
				Email:        "user@company.com",
				Project:      "TEST",
				Date:         "2023-12-01",
				Format:       "table",
				Timeout:      30 * time.Second,
				RetryCount:   5,
				MaxRetryWait: 16 * time.Second,
			},
			expectError: true,
			errorField:  "baseUrl",
		},
		{
			name: "empty API key",
			config: &config.Config{
				BaseURL:      "https://company.atlassian.net",
				APIKey:       "",
				Email:        "user@company.com",
				Project:      "TEST",
				Date:         "2023-12-01",
				Format:       "table",
				Timeout:      30 * time.Second,
				RetryCount:   5,
				MaxRetryWait: 16 * time.Second,
			},
			expectError: true,
			errorField:  "apiKey",
		},
		{
			name: "invalid email",
			config: &config.Config{
				BaseURL:      "https://company.atlassian.net",
				APIKey:       "test-key",
				Email:        "invalid-email",
				Project:      "TEST",
				Date:         "2023-12-01",
				Format:       "table",
				Timeout:      30 * time.Second,
				RetryCount:   5,
				MaxRetryWait: 16 * time.Second,
			},
			expectError: true,
			errorField:  "email",
		},
		{
			name: "invalid project key",
			config: &config.Config{
				BaseURL:      "https://company.atlassian.net",
				APIKey:       "test-key",
				Email:        "user@company.com",
				Project:      "",
				Date:         "2023-12-01",
				Format:       "table",
				Timeout:      30 * time.Second,
				RetryCount:   5,
				MaxRetryWait: 16 * time.Second,
			},
			expectError: true,
			errorField:  "project",
		},
		{
			name: "invalid date",
			config: &config.Config{
				BaseURL:      "https://company.atlassian.net",
				APIKey:       "test-key",
				Email:        "user@company.com",
				Project:      "TEST",
				Date:         "invalid-date",
				Format:       "table",
				Timeout:      30 * time.Second,
				RetryCount:   5,
				MaxRetryWait: 16 * time.Second,
			},
			expectError: true,
			errorField:  "date",
		},
		{
			name: "invalid format",
			config: &config.Config{
				BaseURL:      "https://company.atlassian.net",
				APIKey:       "test-key",
				Email:        "user@company.com",
				Project:      "TEST",
				Date:         "2023-12-01",
				Format:       "invalid",
				Timeout:      30 * time.Second,
				RetryCount:   5,
				MaxRetryWait: 16 * time.Second,
			},
			expectError: true,
			errorField:  "format",
		},
		{
			name: "invalid timeout",
			config: &config.Config{
				BaseURL:      "https://company.atlassian.net",
				APIKey:       "test-key",
				Email:        "user@company.com",
				Project:      "TEST",
				Date:         "2023-12-01",
				Format:       "table",
				Timeout:      -1 * time.Second,
				RetryCount:   5,
				MaxRetryWait: 16 * time.Second,
			},
			expectError: true,
			errorField:  "timeout",
		},
		{
			name: "negative retry count",
			config: &config.Config{
				BaseURL:      "https://company.atlassian.net",
				APIKey:       "test-key",
				Email:        "user@company.com",
				Project:      "TEST",
				Date:         "2023-12-01",
				Format:       "table",
				Timeout:      30 * time.Second,
				RetryCount:   -1,
				MaxRetryWait: 16 * time.Second,
			},
			expectError: true,
			errorField:  "retryCount",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()

			if tt.expectError {
				if err == nil {
					t.Errorf("Validate() expected error, but got none")
					return
				}

				if validationErr, ok := err.(*types.ValidationError); ok {
					if validationErr.Field != tt.errorField {
						t.Errorf("Validate() error field = %s, want %s", validationErr.Field, tt.errorField)
					}
				} else {
					t.Errorf("Validate() expected ValidationError, got %T", err)
				}
			} else {
				if err != nil {
					t.Errorf("Validate() unexpected error: %v", err)
				}
			}
		})
	}
}

func TestConfig_ValidateRequired(t *testing.T) {
	cfg := &config.Config{
		BaseURL:      "https://company.atlassian.net",
		APIKey:       "test-key",
		Email:        "user@company.com",
		Project:      "TEST",
		Date:         "2023-12-01",
		Format:       "table",
		Timeout:      30 * time.Second,
		RetryCount:   5,
		MaxRetryWait: 16 * time.Second,
	}

	// Test valid required fields
	err := cfg.ValidateRequired()
	if err != nil {
		t.Errorf("ValidateRequired() unexpected error: %v", err)
	}

	// Test missing required fields
	requiredFields := []struct {
		field string
		reset func()
	}{
		{"baseUrl", func() { cfg.BaseURL = "" }},
		{"apiKey", func() { cfg.APIKey = "" }},
		{"email", func() { cfg.Email = "" }},
		{"project", func() { cfg.Project = "" }},
		{"date", func() { cfg.Date = "" }},
	}

	for _, field := range requiredFields {
		t.Run("missing "+field.field, func(t *testing.T) {
			originalCfg := cfg.Clone()
			field.reset()

			err := cfg.ValidateRequired()
			if err == nil {
				t.Errorf("ValidateRequired() expected error for missing %s", field.field)
			}

			// Restore config
			*cfg = *originalCfg
		})
	}
}

func TestConfig_Clone(t *testing.T) {
	original := &config.Config{
		BaseURL:      "https://company.atlassian.net",
		APIKey:       "test-key",
		Email:        "user@company.com",
		Project:      "TEST",
		Date:         "2023-12-01",
		Timezone:     "UTC",
		Format:       "table",
		Detailed:     true,
		Timeout:      30 * time.Second,
		RetryCount:   5,
		MaxRetryWait: 16 * time.Second,
	}

	clone := original.Clone()

	// Verify all fields are copied
	if clone.BaseURL != original.BaseURL {
		t.Errorf("Clone().BaseURL = %s, want %s", clone.BaseURL, original.BaseURL)
	}

	if clone.APIKey != original.APIKey {
		t.Errorf("Clone().APIKey = %s, want %s", clone.APIKey, original.APIKey)
	}

	if clone.Email != original.Email {
		t.Errorf("Clone().Email = %s, want %s", clone.Email, original.Email)
	}

	if clone.Project != original.Project {
		t.Errorf("Clone().Project = %s, want %s", clone.Project, original.Project)
	}

	if clone.Date != original.Date {
		t.Errorf("Clone().Date = %s, want %s", clone.Date, original.Date)
	}

	if clone.Timezone != original.Timezone {
		t.Errorf("Clone().Timezone = %s, want %s", clone.Timezone, original.Timezone)
	}

	if clone.Format != original.Format {
		t.Errorf("Clone().Format = %s, want %s", clone.Format, original.Format)
	}

	if clone.Detailed != original.Detailed {
		t.Errorf("Clone().Detailed = %v, want %v", clone.Detailed, original.Detailed)
	}

	// Verify it's a separate instance
	clone.Project = "DIFFERENT"
	if original.Project == "DIFFERENT" {
		t.Error("Clone() should create independent copy")
	}
}

func TestConfig_HelperMethods(t *testing.T) {
	cfg := &config.Config{
		Format:   "json",
		Detailed: true,
	}

	if !cfg.IsDetailedMode() {
		t.Error("IsDetailedMode() should return true")
	}

	if !cfg.IsJSONFormat() {
		t.Error("IsJSONFormat() should return true")
	}

	if cfg.IsTableFormat() {
		t.Error("IsTableFormat() should return false")
	}

	if cfg.GetOutputFormat() != types.OutputFormatJSON {
		t.Errorf("GetOutputFormat() = %v, want %v", cfg.GetOutputFormat(), types.OutputFormatJSON)
	}

	// Test table format
	cfg.Format = "table"
	if cfg.IsJSONFormat() {
		t.Error("IsJSONFormat() should return false")
	}

	if !cfg.IsTableFormat() {
		t.Error("IsTableFormat() should return true")
	}
}

func TestConfig_SetDefaults(t *testing.T) {
	cfg := &config.Config{}

	cfg.SetDefaults()

	if cfg.Format != string(types.OutputFormatTable) {
		t.Errorf("SetDefaults().Format = %s, want %s", cfg.Format, types.OutputFormatTable)
	}

	if cfg.Timeout != 30*time.Second {
		t.Errorf("SetDefaults().Timeout = %v, want %v", cfg.Timeout, 30*time.Second)
	}

	if cfg.RetryCount != 5 {
		t.Errorf("SetDefaults().RetryCount = %d, want 5", cfg.RetryCount)
	}

	if cfg.MaxRetryWait != 16*time.Second {
		t.Errorf("SetDefaults().MaxRetryWait = %v, want %v", cfg.MaxRetryWait, 16*time.Second)
	}

	// Test that existing values are not overwritten
	cfg.Format = "json"
	cfg.Timeout = 60 * time.Second
	cfg.SetDefaults()

	if cfg.Format != "json" {
		t.Error("SetDefaults() should not overwrite existing format")
	}

	if cfg.Timeout != 60*time.Second {
		t.Error("SetDefaults() should not overwrite existing timeout")
	}
}

func TestConfig_MaskSensitiveData(t *testing.T) {
	cfg := &config.Config{
		APIKey: "ATATT3xFfGF0TlongApiTokenString",
		Email:  "user@company.com",
	}

	masked := cfg.MaskSensitiveData()

	if masked.APIKey != "ATATT3xF***" {
		t.Errorf("MaskSensitiveData().APIKey = %s, want ATATT3xF***", masked.APIKey)
	}

	if masked.Email != cfg.Email {
		t.Error("MaskSensitiveData() should not mask email")
	}

	// Test short API key
	cfg.APIKey = "short"
	masked = cfg.MaskSensitiveData()

	if masked.APIKey != "***" {
		t.Errorf("MaskSensitiveData().APIKey = %s, want ***", masked.APIKey)
	}

	// Verify original is not modified
	if cfg.APIKey != "short" {
		t.Error("MaskSensitiveData() should not modify original config")
	}
}

func TestConfig_MergeWithCLI(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.BaseURL = "https://default.atlassian.net"
	cfg.Email = "default@company.com"

	flags := &config.CLIFlags{
		BaseURL:  stringPtr("https://cli.atlassian.net"),
		Project:  stringPtr("CLI_PROJECT"),
		Detailed: boolPtr(true),
	}

	cfg.MergeWithCLI(flags)

	if cfg.BaseURL != "https://cli.atlassian.net" {
		t.Errorf("MergeWithCLI().BaseURL = %s, want https://cli.atlassian.net", cfg.BaseURL)
	}

	if cfg.Project != "CLI_PROJECT" {
		t.Errorf("MergeWithCLI().Project = %s, want CLI_PROJECT", cfg.Project)
	}

	if !cfg.Detailed {
		t.Error("MergeWithCLI().Detailed should be true")
	}

	// Email should remain unchanged as no CLI flag was provided
	if cfg.Email != "default@company.com" {
		t.Errorf("MergeWithCLI() should not change email, got %s", cfg.Email)
	}
}

func TestConfig_String(t *testing.T) {
	cfg := &config.Config{
		BaseURL:  "https://company.atlassian.net",
		Email:    "user@company.com",
		Project:  "TEST",
		Date:     "2023-12-01",
		Format:   "table",
		Detailed: false,
	}

	str := cfg.String()
	expected := "Config{BaseURL: https://company.atlassian.net, Email: user@company.com, Project: TEST, Date: 2023-12-01, Format: table, Detailed: false}"

	if str != expected {
		t.Errorf("String() = %s, want %s", str, expected)
	}
}

// Helper functions for tests
func stringPtr(s string) *string {
	return &s
}

func boolPtr(b bool) *bool {
	return &b
}

// Benchmark tests
func BenchmarkConfig_Validate(b *testing.B) {
	cfg := &config.Config{
		BaseURL:      "https://company.atlassian.net",
		APIKey:       "test-key",
		Email:        "user@company.com",
		Project:      "TEST",
		Date:         "2023-12-01",
		Format:       "table",
		Timeout:      30 * time.Second,
		RetryCount:   5,
		MaxRetryWait: 16 * time.Second,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cfg.Validate()
	}
}

func BenchmarkConfig_Clone(b *testing.B) {
	cfg := config.DefaultConfig()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cfg.Clone()
	}
}

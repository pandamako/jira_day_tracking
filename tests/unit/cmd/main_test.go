package main

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/artembykov/jira_day_tracking/internal/config"
)

func TestRootCommand(t *testing.T) {
	// Save original args and restore after test
	originalArgs := os.Args
	defer func() { os.Args = originalArgs }()

	tests := []struct {
		name           string
		args           []string
		envVars        map[string]string
		expectError    bool
		expectedOutput string
	}{
		{
			name: "valid arguments",
			args: []string{
				"jira-tracker",
				"--base-url", "https://test.atlassian.net",
				"--api-key", "test-key",
				"--email", "test@company.com",
				"--project", "TEST",
				"--date", "2023-12-01",
			},
			expectError:    false,
			expectedOutput: "Starting Jira Day Tracking for project TEST on 2023-12-01",
		},
		{
			name: "valid arguments with detailed flag",
			args: []string{
				"jira-tracker",
				"--base-url", "https://test.atlassian.net",
				"--api-key", "test-key",
				"--email", "test@company.com",
				"--project", "TEST",
				"--date", "2023-12-01",
				"--detailed",
			},
			expectError:    false,
			expectedOutput: "Detailed: true",
		},
		{
			name: "valid arguments with JSON format",
			args: []string{
				"jira-tracker",
				"--base-url", "https://test.atlassian.net",
				"--api-key", "test-key",
				"--email", "test@company.com",
				"--project", "TEST",
				"--date", "2023-12-01",
				"--format", "json",
			},
			expectError:    false,
			expectedOutput: "Output format: json",
		},
		{
			name: "missing required base-url",
			args: []string{
				"jira-tracker",
				"--api-key", "test-key",
				"--email", "test@company.com",
				"--project", "TEST",
				"--date", "2023-12-01",
			},
			expectError: true,
		},
		{
			name: "missing required api-key",
			args: []string{
				"jira-tracker",
				"--base-url", "https://test.atlassian.net",
				"--email", "test@company.com",
				"--project", "TEST",
				"--date", "2023-12-01",
			},
			expectError: true,
		},
		{
			name: "missing required email",
			args: []string{
				"jira-tracker",
				"--base-url", "https://test.atlassian.net",
				"--api-key", "test-key",
				"--project", "TEST",
				"--date", "2023-12-01",
			},
			expectError: true,
		},
		{
			name: "missing required project",
			args: []string{
				"jira-tracker",
				"--base-url", "https://test.atlassian.net",
				"--api-key", "test-key",
				"--email", "test@company.com",
				"--date", "2023-12-01",
			},
			expectError: true,
		},
		{
			name: "missing required date",
			args: []string{
				"jira-tracker",
				"--base-url", "https://test.atlassian.net",
				"--api-key", "test-key",
				"--email", "test@company.com",
				"--project", "TEST",
			},
			expectError: true,
		},
		{
			name: "invalid base URL",
			args: []string{
				"jira-tracker",
				"--base-url", "invalid-url",
				"--api-key", "test-key",
				"--email", "test@company.com",
				"--project", "TEST",
				"--date", "2023-12-01",
			},
			expectError: true,
		},
		{
			name: "invalid email format",
			args: []string{
				"jira-tracker",
				"--base-url", "https://test.atlassian.net",
				"--api-key", "test-key",
				"--email", "invalid-email",
				"--project", "TEST",
				"--date", "2023-12-01",
			},
			expectError: true,
		},
		{
			name: "invalid date format",
			args: []string{
				"jira-tracker",
				"--base-url", "https://test.atlassian.net",
				"--api-key", "test-key",
				"--email", "test@company.com",
				"--project", "TEST",
				"--date", "invalid-date",
			},
			expectError: true,
		},
		{
			name: "invalid output format",
			args: []string{
				"jira-tracker",
				"--base-url", "https://test.atlassian.net",
				"--api-key", "test-key",
				"--email", "test@company.com",
				"--project", "TEST",
				"--date", "2023-12-01",
				"--format", "invalid",
			},
			expectError: true,
		},
		{
			name: "using environment variables",
			args: []string{
				"jira-tracker",
				"--project", "TEST",
				"--date", "2023-12-01",
			},
			envVars: map[string]string{
				"JIRA_BASE_URL": "https://env.atlassian.net",
				"JIRA_API_KEY":  "env-api-key",
				"JIRA_EMAIL":    "env@company.com",
			},
			expectError:    false,
			expectedOutput: "Jira instance: https://env.atlassian.net",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Save and restore environment variables
			originalEnv := make(map[string]string)
			for key := range tt.envVars {
				originalEnv[key] = os.Getenv(key)
			}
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
			for key, value := range tt.envVars {
				os.Setenv(key, value)
			}

			// Create new command for each test to avoid state pollution
			cmd := createTestCommand()

			// Capture output
			var stdout, stderr bytes.Buffer
			cmd.SetOut(&stdout)
			cmd.SetErr(&stderr)

			// Set arguments
			cmd.SetArgs(tt.args[1:]) // Skip program name

			// Execute command
			err := cmd.Execute()

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error but command succeeded")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
					t.Logf("Stderr: %s", stderr.String())
					return
				}

				if tt.expectedOutput != "" {
					output := stdout.String()
					if !strings.Contains(output, tt.expectedOutput) {
						t.Errorf("Expected output to contain %q, got %q", tt.expectedOutput, output)
					}
				}
			}
		})
	}
}

func TestHelpCommand(t *testing.T) {
	cmd := createTestCommand()

	var stdout bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetArgs([]string{"--help"})

	err := cmd.Execute()
	if err != nil {
		t.Errorf("Help command should not fail: %v", err)
	}

	output := stdout.String()

	// Check that help contains important sections
	expectedSections := []string{
		"Jira Day Tracking",
		"Usage:",
		"Flags:",
		"--base-url",
		"--api-key",
		"--email",
		"--project",
		"--date",
		"--format",
		"--detailed",
	}

	for _, section := range expectedSections {
		if !strings.Contains(output, section) {
			t.Errorf("Help output should contain %q", section)
		}
	}
}

func TestShortFlags(t *testing.T) {
	cmd := createTestCommand()

	var stdout bytes.Buffer
	cmd.SetOut(&stdout)

	// Test short flags
	args := []string{
		"-u", "https://test.atlassian.net",
		"-k", "test-key",
		"-e", "test@company.com",
		"-p", "TEST",
		"-d", "2023-12-01",
		"-f", "json",
	}

	cmd.SetArgs(args)

	err := cmd.Execute()
	if err != nil {
		t.Errorf("Short flags should work: %v", err)
	}

	output := stdout.String()
	if !strings.Contains(output, "Output format: json") {
		t.Errorf("Short flags should be processed correctly")
	}
}

func TestConfigMerging(t *testing.T) {
	// Set environment variables
	os.Setenv("JIRA_BASE_URL", "https://env.atlassian.net")
	os.Setenv("JIRA_EMAIL", "env@company.com")
	os.Setenv("DEFAULT_FORMAT", "json")
	defer func() {
		os.Unsetenv("JIRA_BASE_URL")
		os.Unsetenv("JIRA_EMAIL")
		os.Unsetenv("DEFAULT_FORMAT")
	}()

	cmd := createTestCommand()

	var stdout bytes.Buffer
	cmd.SetOut(&stdout)

	// CLI flags should override environment variables
	args := []string{
		"--base-url", "https://cli.atlassian.net", // Override env
		"--api-key", "cli-api-key",
		// email will come from env
		"--project", "TEST",
		"--date", "2023-12-01",
		"--format", "table", // Override env
	}

	cmd.SetArgs(args)

	err := cmd.Execute()
	if err != nil {
		t.Errorf("Config merging should work: %v", err)
	}

	output := stdout.String()

	// Should use CLI values over env
	if !strings.Contains(output, "https://cli.atlassian.net") {
		t.Errorf("CLI base-url should override environment")
	}

	if !strings.Contains(output, "Output format: table") {
		t.Errorf("CLI format should override environment")
	}
}

func TestConfigValidation(t *testing.T) {
	tests := []struct {
		name        string
		setupConfig func() *config.Config
		expectError bool
		errorString string
	}{
		{
			name: "valid config",
			setupConfig: func() *config.Config {
				cfg := config.DefaultConfig()
				cfg.BaseURL = "https://test.atlassian.net"
				cfg.APIKey = "test-key"
				cfg.Email = "test@company.com"
				cfg.Project = "TEST"
				cfg.Date = "2023-12-01"
				return cfg
			},
			expectError: false,
		},
		{
			name: "invalid base URL",
			setupConfig: func() *config.Config {
				cfg := config.DefaultConfig()
				cfg.BaseURL = "invalid-url"
				cfg.APIKey = "test-key"
				cfg.Email = "test@company.com"
				cfg.Project = "TEST"
				cfg.Date = "2023-12-01"
				return cfg
			},
			expectError: true,
			errorString: "baseUrl",
		},
		{
			name: "missing required field",
			setupConfig: func() *config.Config {
				cfg := config.DefaultConfig()
				cfg.BaseURL = "https://test.atlassian.net"
				// Missing API key
				cfg.Email = "test@company.com"
				cfg.Project = "TEST"
				cfg.Date = "2023-12-01"
				return cfg
			},
			expectError: true,
			errorString: "apiKey",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := tt.setupConfig()
			err := cfg.ValidateRequired()

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected validation error but got none")
				} else if tt.errorString != "" && !strings.Contains(err.Error(), tt.errorString) {
					t.Errorf("Expected error to contain %q, got %q", tt.errorString, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected validation error: %v", err)
				}
			}
		})
	}
}

// createTestCommand creates a fresh command instance for testing
func createTestCommand() *cobra.Command {
	// Local variables for this test command to avoid global conflicts
	var (
		testBaseURL  string
		testAPIKey   string
		testEmail    string
		testProject  string
		testDate     string
		testFormat   string = "table"
		testDetailed bool
		testCfg      *config.Config
	)

	// Create a new command with the same setup as rootCmd
	cmd := &cobra.Command{
		Use:   "jira-tracker",
		Short: "Jira Day Tracking - Get time tracking statistics from Jira Cloud",
		PreRunE: func(cmd *cobra.Command, args []string) error {
			// Load config from environment variables first
			testCfg = config.LoadFromEnv()

			// Merge CLI flags with config (CLI flags take precedence)
			cliFlags := &config.CLIFlags{
				BaseURL:  &testBaseURL,
				APIKey:   &testAPIKey,
				Email:    &testEmail,
				Project:  &testProject,
				Date:     &testDate,
				Format:   &testFormat,
				Detailed: &testDetailed,
			}
			testCfg.MergeWithCLI(cliFlags)

			// Set defaults for optional fields
			testCfg.SetDefaults()

			// Validate all required fields
			if err := testCfg.ValidateRequired(); err != nil {
				return err
			}

			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			// Simplified output for testing
			cmd.Printf("🚀 Starting Jira Day Tracking for project %s on %s\n", testCfg.Project, testCfg.Date)
			cmd.Printf("📊 Output format: %s, Detailed: %v\n", testCfg.Format, testCfg.Detailed)
			cmd.Printf("🔗 Jira instance: %s\n", testCfg.BaseURL)
			return nil
		},
	}

	// Add flags
	cmd.Flags().StringVarP(&testBaseURL, "base-url", "u", "", "Jira Cloud base URL")
	cmd.Flags().StringVarP(&testAPIKey, "api-key", "k", "", "Jira API token")
	cmd.Flags().StringVarP(&testEmail, "email", "e", "", "Email address")
	cmd.Flags().StringVarP(&testProject, "project", "p", "", "Jira project key")
	cmd.Flags().StringVarP(&testDate, "date", "d", "", "Date in YYYY-MM-DD format")
	cmd.Flags().StringVarP(&testFormat, "format", "f", "table", "Output format")
	cmd.Flags().BoolVar(&testDetailed, "detailed", false, "Show detailed breakdown")

	return cmd
}

// Benchmark tests
func BenchmarkCLIExecution(b *testing.B) {
	args := []string{
		"--base-url", "https://test.atlassian.net",
		"--api-key", "test-key",
		"--email", "test@company.com",
		"--project", "TEST",
		"--date", "2023-12-01",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cmd := createTestCommand()
		cmd.SetArgs(args)

		var stdout bytes.Buffer
		cmd.SetOut(&stdout)

		cmd.Execute()
	}
}

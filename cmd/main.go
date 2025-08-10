package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/artembykov/jira_day_tracking/internal/config"
	"github.com/artembykov/jira_day_tracking/internal/errors"
	"github.com/artembykov/jira_day_tracking/internal/formatter"
	"github.com/artembykov/jira_day_tracking/internal/jira"
	"github.com/artembykov/jira_day_tracking/internal/logger"
	"github.com/artembykov/jira_day_tracking/pkg/types"
)

var (
	// CLI flags
	flagBaseURL  string
	flagAPIKey   string
	flagEmail    string
	flagProject  string
	flagDate     string
	flagFormat   string
	flagDetailed bool

	// Config
	cfg *config.Config
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "jira-tracker",
	Short: "Jira Day Tracking - Get time tracking statistics from Jira Cloud",
	Long: `Jira Day Tracking CLI application retrieves time tracking statistics
from Jira Cloud for a specific project and date, showing all users' logged time.

Features:
- Automatic timezone detection from Jira user profile
- Summary and detailed output modes
- Table and JSON output formats
- Exponential backoff retry logic for API rate limits
- Sort users by email address

Examples:
  # Basic usage
  jira-tracker --api-key YOUR_TOKEN --email your@email.com \
               --base-url https://company.atlassian.net \
               --project BACKEND --date 2023-12-01

  # Detailed output with JSON format
  jira-tracker --api-key YOUR_TOKEN --email your@email.com \
               --base-url https://company.atlassian.net \
               --project BACKEND --date 2023-12-01 \
               --detailed --format json

  # Using environment variables
  export JIRA_API_KEY=YOUR_TOKEN
  export JIRA_EMAIL=your@email.com
  export JIRA_BASE_URL=https://company.atlassian.net
  jira-tracker --project BACKEND --date 2023-12-01`,
	PreRunE: func(cmd *cobra.Command, args []string) error {
		// Load config from environment variables first
		cfg = config.LoadFromEnv()

		// Merge CLI flags with config (CLI flags take precedence)
		cliFlags := &config.CLIFlags{
			BaseURL:  &flagBaseURL,
			APIKey:   &flagAPIKey,
			Email:    &flagEmail,
			Project:  &flagProject,
			Date:     &flagDate,
			Format:   &flagFormat,
			Detailed: &flagDetailed,
		}
		cfg.MergeWithCLI(cliFlags)

		// Set defaults for optional fields
		cfg.SetDefaults()

		// Log configuration in verbose mode
		logger.Verbose("Application configuration:")
		logger.Verbose("  Base URL: %s", cfg.BaseURL)
		logger.Verbose("  Email: %s", cfg.Email)
		logger.Verbose("  Project: %s", cfg.Project)
		logger.Verbose("  Date: %s", cfg.Date)
		logger.Verbose("  Format: %s", cfg.Format)
		logger.Verbose("  Detailed: %t", cfg.Detailed)
		if len(cfg.APIKey) > 8 {
			logger.Verbose("  API Token: %s... (length: %d)", cfg.APIKey[:8], len(cfg.APIKey))
		} else {
			logger.Verbose("  API Token: [SHORT TOKEN] (length: %d)", len(cfg.APIKey))
		}

		// Validate all required fields
		if err := cfg.ValidateRequired(); err != nil {
			return errors.NewConfigError("configuration validation failed", err)
		}

		// Additional CLI validation
		if err := validateCLIFlags(); err != nil {
			return err
		}

		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		// Run the main application logic
		return runApplication(cmd.Context())
	},
}

func init() {
	// Required flags
	rootCmd.Flags().StringVarP(&flagBaseURL, "base-url", "u", "",
		"Jira Cloud base URL (e.g., https://company.atlassian.net) [required]")
	rootCmd.Flags().StringVarP(&flagAPIKey, "api-key", "k", "",
		"Jira API token [required]")
	rootCmd.Flags().StringVarP(&flagEmail, "email", "e", "",
		"Email address for Jira authentication [required]")
	rootCmd.Flags().StringVarP(&flagProject, "project", "p", "",
		"Jira project key (e.g., BACKEND, FRONTEND) [required]")
	rootCmd.Flags().StringVarP(&flagDate, "date", "d", "",
		"Date in YYYY-MM-DD format [required]")

	// Optional flags
	rootCmd.Flags().StringVarP(&flagFormat, "format", "f", "table",
		"Output format: table, json")
	rootCmd.Flags().BoolVar(&flagDetailed, "detailed", false,
		"Show detailed breakdown by issues")

	// Mark required flags
	requiredFlags := []string{"base-url", "api-key", "email", "project", "date"}
	for _, flag := range requiredFlags {
		if err := rootCmd.MarkFlagRequired(flag); err != nil {
			log.Fatalf("Failed to mark flag %s as required: %v", flag, err)
		}
	}

	// Add custom usage template with examples
	rootCmd.SetUsageTemplate(`Usage:{{if .Runnable}}
  {{.UseLine}}{{end}}{{if .HasAvailableSubCommands}}
  {{.CommandPath}} [command]{{end}}{{if gt (len .Aliases) 0}}

Aliases:
  {{.NameAndAliases}}{{end}}{{if .HasExample}}

Examples:
{{.Example}}{{end}}{{if .HasAvailableSubCommands}}

Available Commands:{{range .Commands}}{{if (or .IsAvailableCommand (eq .Name "help"))}}
  {{rpad .Name .NamePadding }} {{.Short}}{{end}}{{end}}{{end}}{{if .HasAvailableLocalFlags}}

Required Flags:
  -u, --base-url string    Jira Cloud base URL (e.g., https://company.atlassian.net)
  -k, --api-key string     Jira API token
  -e, --email string       Email address for Jira authentication
  -p, --project string     Jira project key (e.g., BACKEND, FRONTEND)
  -d, --date string        Date in YYYY-MM-DD format

Optional Flags:
  -f, --format string      Output format: table, json (default "table")
      --detailed           Show detailed breakdown by issues
  -h, --help               help for {{.Name}}{{end}}{{if .HasHelpSubCommands}}

Additional Help Topics:{{range .Commands}}{{if .IsAdditionalHelpTopicCommand}}
  {{rpad .Name .NamePadding }} {{.Short}}{{end}}{{end}}{{end}}{{if .HasAvailableSubCommands}}

Use "{{.CommandPath}} [command] --help" for more information about a command.{{end}}
`)
}

// validateCLIFlags performs additional CLI flag validation
func validateCLIFlags() error {
	// Validate output format
	if !types.OutputFormat(cfg.Format).IsValid() {
		return errors.NewValidationError("format", cfg.Format, nil).
			WithUserMessage("Output format must be 'table' or 'json'")
	}

	// Validate date format
	if _, err := time.Parse("2006-01-02", cfg.Date); err != nil {
		return errors.NewValidationError("date", cfg.Date, err).
			WithUserMessage("Date must be in YYYY-MM-DD format (e.g., 2023-12-01)")
	}

	// Validate base URL format
	if !strings.HasPrefix(cfg.BaseURL, "http://") && !strings.HasPrefix(cfg.BaseURL, "https://") {
		return errors.NewValidationError("base-url", cfg.BaseURL, nil).
			WithUserMessage("Base URL must start with http:// or https://")
	}

	// Validate project key format (basic validation)
	if len(cfg.Project) < 2 || len(cfg.Project) > 10 {
		return errors.NewValidationError("project", cfg.Project, nil).
			WithUserMessage("Project key must be 2-10 characters long")
	}

	// Check for obvious invalid characters in project key
	if strings.ContainsAny(cfg.Project, " \t\n\r") {
		return errors.NewValidationError("project", cfg.Project, nil).
			WithUserMessage("Project key cannot contain spaces or special characters")
	}

	return nil
}

// runApplication contains the main application logic
func runApplication(ctx context.Context) error {
	logger.Verbose("Starting application with 5 minute timeout")

	// Create context with timeout
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()

	// Create Jira client
	logger.Verbose("Creating Jira client...")
	clientConfig := jira.ClientConfig{
		BaseURL:   cfg.BaseURL,
		Email:     cfg.Email,
		APIToken:  cfg.APIKey,
		Timeout:   30 * time.Second,
		UserAgent: "jira-day-tracking/1.0",
	}

	client, err := jira.NewClient(clientConfig)
	if err != nil {
		return handleApplicationError(err)
	}
	logger.Verbose("Jira client created successfully")

	// Create API and service
	api := jira.NewJiraAPI(client)
	service := jira.NewTimeTrackingService(api)
	logger.Verbose("Jira API and service initialized")

	// Get time tracking data
	logger.Verbose("Retrieving time tracking data...")
	result, err := service.GetProjectTimeTracking(ctx, cfg.Project, cfg.Date, cfg.Detailed)
	if err != nil {
		return handleApplicationError(err)
	}

	// Handle no data case
	if result.NoDataFound {
		logger.Verbose("No time tracking data found for the specified criteria")
		logger.LogNoDataFound(cfg.Project, cfg.Date)
		return nil
	}

	// Format and display results
	logger.Verbose("Formatting and displaying results...")
	return displayResults(result)
}

// displayResults formats and displays the time tracking results
func displayResults(result *jira.ProjectTimeTrackingResult) error {
	logger.Verbose("Preparing to format results in %s format (detailed=%t)", cfg.Format, cfg.Detailed)
	logger.Verbose("Result summary: %d users, total time %s", len(result.Users), result.Formatted)

	var formatterInstance formatter.Formatter
	var err error

	switch types.OutputFormat(cfg.Format) {
	case types.OutputFormatTable:
		logger.Verbose("Using table formatter")
		formatterInstance = formatter.NewTableFormatter(nil)
	case types.OutputFormatJSON:
		logger.Verbose("Using JSON formatter")
		formatterInstance = formatter.NewJSONFormatter(nil)
	default:
		return errors.NewValidationError("format", cfg.Format, nil).
			WithUserMessage("Unsupported output format")
	}

	var output string
	if cfg.Detailed {
		// Convert to DetailedTimeTracking format
		detailed := &types.DetailedTimeTracking{
			Project:      result.Project,
			Date:         result.Date,
			Timezone:     result.Timezone,
			TotalTime:    result.Formatted,
			TotalSeconds: result.TotalSeconds,
			Users:        make([]types.DetailedUserEntry, len(result.Users)),
		}

		for i, user := range result.Users {
			detailed.Users[i] = types.DetailedUserEntry{
				UserName:     user.User.DisplayName,
				UserEmail:    user.User.EmailAddress,
				TotalTime:    user.Formatted,
				TotalSeconds: user.TotalSeconds,
				Issues:       make([]types.IssueTimeEntry, len(user.Issues)),
			}

			for j, issue := range user.Issues {
				detailed.Users[i].Issues[j] = types.IssueTimeEntry{
					IssueKey:     issue.Issue.Key,
					IssueSummary: issue.Issue.Fields.Summary,
					TotalTime:    issue.Formatted,
					TotalSeconds: issue.TotalSeconds,
				}
			}
		}

		output, err = formatterInstance.FormatDetailed(detailed)
	} else {
		// Convert to TimeTrackingSummary format
		summary := &types.TimeTrackingSummary{
			Project:      result.Project,
			Date:         result.Date,
			Timezone:     result.Timezone,
			TotalTime:    result.Formatted,
			TotalSeconds: result.TotalSeconds,
			Users:        make([]types.UserTimeEntry, len(result.Users)),
		}

		for i, user := range result.Users {
			summary.Users[i] = types.UserTimeEntry{
				UserName:     user.User.DisplayName,
				UserEmail:    user.User.EmailAddress,
				TotalTime:    user.Formatted,
				TotalSeconds: user.TotalSeconds,
			}
		}

		output, err = formatterInstance.FormatSummary(summary)
	}
	if err != nil {
		return errors.NewProcessingError("failed to format output", err)
	}

	logger.Verbose("Output formatting completed, displaying results...")
	// Output to stdout
	fmt.Print(output)
	logger.Verbose("Results displayed successfully")
	return nil
}

// handleApplicationError provides user-friendly error handling
func handleApplicationError(err error) error {
	// Log the technical error
	logger.ErrorWithCause("Application error", err)

	// Check if it's an AppError with user message
	if appErr, ok := err.(*errors.AppError); ok {
		userMsg := appErr.GetUserMessage()
		if userMsg != "" {
			fmt.Fprintf(os.Stderr, "Error: %s\n", userMsg)
		} else {
			fmt.Fprintf(os.Stderr, "Error: %s\n", appErr.Error())
		}

		// Provide additional context for certain error types
		switch appErr.Type {
		case errors.ErrorTypeAuth:
			fmt.Fprintf(os.Stderr, "\nTroubleshooting:\n")
			fmt.Fprintf(os.Stderr, "- Verify your API token is correct and not expired\n")
			fmt.Fprintf(os.Stderr, "- Ensure your email address matches your Atlassian account\n")
			fmt.Fprintf(os.Stderr, "- Check the API token creation guide: https://support.atlassian.com/atlassian-account/docs/manage-api-tokens-for-your-atlassian-account/\n")
		case errors.ErrorTypeConnection:
			fmt.Fprintf(os.Stderr, "\nTroubleshooting:\n")
			fmt.Fprintf(os.Stderr, "- Check your internet connection\n")
			fmt.Fprintf(os.Stderr, "- Verify the base URL is correct (e.g., https://yourcompany.atlassian.net)\n")
			fmt.Fprintf(os.Stderr, "- Ensure the Jira instance is accessible\n")
		case errors.ErrorTypePermission:
			fmt.Fprintf(os.Stderr, "\nTroubleshooting:\n")
			fmt.Fprintf(os.Stderr, "- Verify the project key is correct\n")
			fmt.Fprintf(os.Stderr, "- Ensure you have access to the project\n")
			fmt.Fprintf(os.Stderr, "- Contact your Jira administrator if needed\n")
		case errors.ErrorTypeRateLimit:
			fmt.Fprintf(os.Stderr, "\nPlease wait a few minutes before trying again.\n")
		}

		// Return non-zero exit code for different error types
		switch appErr.Type {
		case errors.ErrorTypeConfig, errors.ErrorTypeValidation:
			os.Exit(2) // Configuration/validation error
		case errors.ErrorTypeAuth:
			os.Exit(3) // Authentication error
		case errors.ErrorTypePermission, errors.ErrorTypeNotFound:
			os.Exit(4) // Permission/not found error
		case errors.ErrorTypeConnection:
			os.Exit(5) // Connection error
		case errors.ErrorTypeRateLimit:
			os.Exit(6) // Rate limit error
		default:
			os.Exit(1) // Generic error
		}
	}

	// Fallback for non-AppError
	fmt.Fprintf(os.Stderr, "Error: %v\n", err)
	return err
}

func main() {
	// Execute the root command
	if err := rootCmd.Execute(); err != nil {
		// Error handling is done in handleApplicationError
		// Just exit with appropriate code
		os.Exit(1)
	}
}

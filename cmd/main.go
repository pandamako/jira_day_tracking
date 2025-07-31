package main

import (
	"fmt"
	"log"
	"os"

	"github.com/spf13/cobra"

	"github.com/artembykov/jira_day_tracking/internal/config"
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

		// Validate all required fields
		if err := cfg.ValidateRequired(); err != nil {
			return fmt.Errorf("configuration validation failed: %w", err)
		}

		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		// This is where the main application logic will be implemented
		fmt.Printf("🚀 Starting Jira Day Tracking for project %s on %s\n", cfg.Project, cfg.Date)
		fmt.Printf("📊 Output format: %s, Detailed: %v\n", cfg.Format, cfg.Detailed)
		fmt.Printf("🔗 Jira instance: %s\n", cfg.BaseURL)

		// Mask sensitive data for logging
		maskedCfg := cfg.MaskSensitiveData()
		fmt.Printf("⚙️  Config: %s\n", maskedCfg.String())

		fmt.Println("\n⚠️  Implementation coming in next stages...")
		fmt.Println("✅ CLI interface configured successfully!")

		return nil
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

// validateFlags performs additional CLI flag validation
func validateFlags() error {
	// Validate output format
	if !types.OutputFormat(flagFormat).IsValid() {
		return fmt.Errorf("invalid output format: %s (supported: table, json)", flagFormat)
	}

	return nil
}

func main() {
	// Set up error handling
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

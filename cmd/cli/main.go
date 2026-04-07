package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"lp.ag-media.ru/internal/cli"
)

var (
	// Global flags.
	flagHost   string
	flagAPIKey string

	// Shared API client, initialised in PersistentPreRun.
	apiClient *cli.Client
)

// rootCmd is the top-level command for the nji CLI.
var rootCmd = &cobra.Command{
	Use:   "nji",
	Short: "NJI - Next.js Infrastructure CLI",
	Long:  "Command-line tool for managing Next.js projects on the NJI platform.",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// The login command handles its own client setup.
		if cmd.Name() == "login" {
			return nil
		}

		cfg, err := cli.LoadCLIConfig()
		if err != nil {
			return fmt.Errorf("loading config: %w", err)
		}

		host := flagHost
		if host == "" {
			host = cfg.Host
		}
		apiKey := flagAPIKey
		if apiKey == "" {
			apiKey = cfg.APIKey
		}

		if host == "" {
			return fmt.Errorf("no host configured; run 'nji login <host>' or use --host flag")
		}

		apiClient = cli.NewClient(host, apiKey)
		return nil
	},
	SilenceUsage: true,
}

func init() {
	rootCmd.PersistentFlags().StringVar(&flagHost, "host", "", "API host URL (overrides config)")
	rootCmd.PersistentFlags().StringVar(&flagAPIKey, "api-key", "", "API key (overrides config)")

	rootCmd.AddCommand(loginCmd)
	rootCmd.AddCommand(projectsCmd)
	rootCmd.AddCommand(deployCmd)
	rootCmd.AddCommand(logsCmd)
	rootCmd.AddCommand(envCmd)
	rootCmd.AddCommand(rollbackCmd)
	rootCmd.AddCommand(statusCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

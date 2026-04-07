package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"lp.ag-media.ru/internal/cli"
)

var loginCmd = &cobra.Command{
	Use:   "login <host>",
	Short: "Authenticate with an NJI server",
	Long:  "Saves the host and API key to ~/.nji/config.json after validating credentials.",
	Args:  cobra.ExactArgs(1),
	RunE:  runLogin,
}

func runLogin(cmd *cobra.Command, args []string) error {
	host := strings.TrimRight(args[0], "/")

	fmt.Print("Enter API key: ")
	reader := bufio.NewReader(os.Stdin)
	apiKey, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("reading API key: %w", err)
	}
	apiKey = strings.TrimSpace(apiKey)

	if apiKey == "" {
		return fmt.Errorf("API key cannot be empty")
	}

	// Validate credentials by calling /api/auth/me.
	client := cli.NewClient(host, apiKey)
	user, err := client.GetMe()
	if err != nil {
		return fmt.Errorf("login failed: %w", err)
	}

	// Save config.
	cfg := &cli.CLIConfig{
		Host:   host,
		APIKey: apiKey,
	}
	if err := cli.SaveCLIConfig(cfg); err != nil {
		return fmt.Errorf("saving config: %w", err)
	}

	fmt.Printf("Logged in successfully as %s (%s)\n", user.Email, user.Role)
	fmt.Printf("Config saved to ~/.nji/config.json\n")
	return nil
}

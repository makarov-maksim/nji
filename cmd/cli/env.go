package main

import (
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

var envCmd = &cobra.Command{
	Use:   "env",
	Short: "Manage environment variables",
}

var envListCmd = &cobra.Command{
	Use:   "list <project>",
	Short: "List environment variables",
	Args:  cobra.ExactArgs(1),
	RunE:  runEnvList,
}

var envSetCmd = &cobra.Command{
	Use:   "set <project> KEY=VALUE [KEY2=VALUE2 ...]",
	Short: "Set environment variables",
	Args:  cobra.MinimumNArgs(2),
	RunE:  runEnvSet,
}

func init() {
	envCmd.AddCommand(envListCmd)
	envCmd.AddCommand(envSetCmd)
}

func runEnvList(cmd *cobra.Command, args []string) error {
	projectID := args[0]

	vars, err := apiClient.ListEnvVars(projectID)
	if err != nil {
		return fmt.Errorf("listing env vars: %w", err)
	}

	if len(vars) == 0 {
		fmt.Println("No environment variables set.")
		return nil
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "KEY\tBUILD ARG")
	for _, v := range vars {
		buildArg := "no"
		if v.IsBuildArg {
			buildArg = "yes"
		}
		fmt.Fprintf(w, "%s\t%s\n", v.Key, buildArg)
	}
	w.Flush()

	return nil
}

func runEnvSet(cmd *cobra.Command, args []string) error {
	projectID := args[0]
	pairs := args[1:]

	vars := make(map[string]string)
	for _, pair := range pairs {
		parts := strings.SplitN(pair, "=", 2)
		if len(parts) != 2 {
			return fmt.Errorf("invalid format %q: expected KEY=VALUE", pair)
		}
		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])
		if key == "" {
			return fmt.Errorf("empty key in %q", pair)
		}
		vars[key] = value
	}

	if err := apiClient.SetEnvVars(projectID, vars); err != nil {
		return fmt.Errorf("setting env vars: %w", err)
	}

	fmt.Printf("Successfully set %d environment variable(s).\n", len(vars))
	return nil
}

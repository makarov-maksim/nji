package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

var rollbackCmd = &cobra.Command{
	Use:   "rollback <project> [deployment-id]",
	Short: "Rollback a project to a previous deployment",
	Long:  "If no deployment ID is given, shows recent deployments and confirms rollback to the latest.",
	Args:  cobra.RangeArgs(1, 2),
	RunE:  runRollback,
}

func runRollback(cmd *cobra.Command, args []string) error {
	projectID := args[0]

	var deploymentID string
	if len(args) == 2 {
		deploymentID = args[1]
	}

	if deploymentID == "" {
		// Show recent deployments and ask to confirm.
		deployments, err := apiClient.ListDeployments(projectID)
		if err != nil {
			return fmt.Errorf("listing deployments: %w", err)
		}

		if len(deployments) < 2 {
			return fmt.Errorf("not enough deployments to rollback (need at least 2)")
		}

		fmt.Println("Recent deployments:")
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "ID\tSTATUS\tSOURCE\tCREATED")
		limit := len(deployments)
		if limit > 10 {
			limit = 10
		}
		for _, d := range deployments[:limit] {
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", d.ID, d.Status, d.Source, d.CreatedAt)
		}
		w.Flush()

		// Use the second most recent deployment (rollback target).
		target := deployments[1]
		fmt.Printf("\nRollback to deployment %s? [y/N] ", target.ID)

		reader := bufio.NewReader(os.Stdin)
		answer, _ := reader.ReadString('\n')
		answer = strings.TrimSpace(strings.ToLower(answer))

		if answer != "y" && answer != "yes" {
			fmt.Println("Rollback cancelled.")
			return nil
		}

		deploymentID = target.ID
	}

	fmt.Printf("Rolling back project %s to deployment %s...\n", projectID, deploymentID)
	deployment, err := apiClient.Rollback(projectID, deploymentID)
	if err != nil {
		return fmt.Errorf("rollback failed: %w", err)
	}

	fmt.Printf("Rollback initiated successfully!\n")
	fmt.Printf("  Deployment ID: %s\n", deployment.ID)
	fmt.Printf("  Status:        %s\n", deployment.Status)
	fmt.Printf("  Source:         %s\n", deployment.Source)
	fmt.Printf("  Created:        %s\n", deployment.CreatedAt)

	return nil
}

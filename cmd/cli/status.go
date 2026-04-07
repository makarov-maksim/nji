package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status <project>",
	Short: "Show project status",
	Long:  "Shows project health, resource usage, and last deployment info.",
	Args:  cobra.ExactArgs(1),
	RunE:  runStatus,
}

func runStatus(cmd *cobra.Command, args []string) error {
	projectID := args[0]

	status, err := apiClient.GetStatus(projectID)
	if err != nil {
		return fmt.Errorf("getting status: %w", err)
	}

	fmt.Printf("Project: %s\n", status.ProjectID)
	fmt.Printf("Health:  %s\n", status.Health)
	fmt.Println()

	fmt.Println("Resource Usage:")
	fmt.Printf("  CPU:    %.1f%%\n", status.CPUPercent)
	fmt.Printf("  Memory: %s / %s\n", formatBytes(status.MemoryUsage), formatBytes(status.MemoryLimit))
	fmt.Println()

	if status.LastDeploy != nil {
		d := status.LastDeploy
		fmt.Println("Last Deployment:")
		fmt.Printf("  ID:      %s\n", d.ID)
		fmt.Printf("  Status:  %s\n", d.Status)
		fmt.Printf("  Source:  %s\n", d.Source)
		fmt.Printf("  Created: %s\n", d.CreatedAt)
	} else {
		fmt.Println("No deployments found.")
	}

	return nil
}

// formatBytes converts bytes to a human-readable string.
func formatBytes(b int64) string {
	const (
		KB = 1024
		MB = KB * 1024
		GB = MB * 1024
	)

	switch {
	case b >= GB:
		return fmt.Sprintf("%.1f GB", float64(b)/float64(GB))
	case b >= MB:
		return fmt.Sprintf("%.1f MB", float64(b)/float64(MB))
	case b >= KB:
		return fmt.Sprintf("%.1f KB", float64(b)/float64(KB))
	default:
		return fmt.Sprintf("%d B", b)
	}
}

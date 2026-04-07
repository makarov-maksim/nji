package main

import (
	"bufio"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

var logsFollow bool

var logsCmd = &cobra.Command{
	Use:   "logs <project>",
	Short: "View project logs",
	Long:  "Stream logs from a project. Use --follow to keep the connection open.",
	Args:  cobra.ExactArgs(1),
	RunE:  runLogs,
}

func init() {
	logsCmd.Flags().BoolVarP(&logsFollow, "follow", "f", false, "Follow log output")
}

func runLogs(cmd *cobra.Command, args []string) error {
	projectID := args[0]

	reader, err := apiClient.GetLogs(projectID, logsFollow)
	if err != nil {
		return fmt.Errorf("connecting to log stream: %w", err)
	}
	defer reader.Close()

	scanner := bufio.NewScanner(reader)
	lineCount := 0

	for scanner.Scan() {
		line := scanner.Text()

		// SSE format: lines prefixed with "data: ".
		if strings.HasPrefix(line, "data: ") {
			msg := strings.TrimPrefix(line, "data: ")
			fmt.Println(msg)
			lineCount++
		} else if line != "" && !strings.HasPrefix(line, ":") && !strings.HasPrefix(line, "event:") && !strings.HasPrefix(line, "id:") {
			// Print non-SSE lines directly (plain text fallback).
			fmt.Println(line)
			lineCount++
		}

		// Without --follow, stop after 100 lines.
		if !logsFollow && lineCount >= 100 {
			break
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("reading log stream: %w", err)
	}

	return nil
}

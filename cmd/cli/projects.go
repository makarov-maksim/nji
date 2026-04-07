package main

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

var projectsCmd = &cobra.Command{
	Use:   "projects",
	Short: "Manage projects",
}

var projectsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all projects",
	RunE:  runProjectsList,
}

var projectsCreateCmd = &cobra.Command{
	Use:   "create <name>",
	Short: "Create a new project",
	Args:  cobra.ExactArgs(1),
	RunE:  runProjectsCreate,
}

func init() {
	projectsCmd.AddCommand(projectsListCmd)
	projectsCmd.AddCommand(projectsCreateCmd)
}

func runProjectsList(cmd *cobra.Command, args []string) error {
	projects, err := apiClient.ListProjects()
	if err != nil {
		return fmt.Errorf("listing projects: %w", err)
	}

	if len(projects) == 0 {
		fmt.Println("No projects found.")
		return nil
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "NAME\tSTATUS\tCREATED")
	for _, p := range projects {
		fmt.Fprintf(w, "%s\t%s\t%s\n", p.Name, p.Status, p.CreatedAt)
	}
	w.Flush()

	return nil
}

func runProjectsCreate(cmd *cobra.Command, args []string) error {
	name := args[0]

	project, err := apiClient.CreateProject(name)
	if err != nil {
		return fmt.Errorf("creating project: %w", err)
	}

	fmt.Printf("Project created successfully!\n")
	fmt.Printf("  ID:      %s\n", project.ID)
	fmt.Printf("  Name:    %s\n", project.Name)
	fmt.Printf("  Status:  %s\n", project.Status)
	fmt.Printf("  Created: %s\n", project.CreatedAt)

	return nil
}

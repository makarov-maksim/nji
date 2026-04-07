package main

import (
	"archive/tar"
	"bufio"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"lp.ag-media.ru/internal/cli"
)

var (
	deployProject string
	deployImage   string
)

var deployCmd = &cobra.Command{
	Use:   "deploy",
	Short: "Deploy a project",
	Long:  "Deploy the current directory as a tar.gz archive, or deploy from a Docker image.",
	RunE:  runDeploy,
}

func init() {
	deployCmd.Flags().StringVar(&deployProject, "project", "", "Project name or ID")
	deployCmd.Flags().StringVar(&deployImage, "image", "", "Docker image tag to deploy")
}

func runDeploy(cmd *cobra.Command, args []string) error {
	if deployProject == "" {
		return fmt.Errorf("--project flag is required")
	}

	// Resolve project name to UUID
	projectID, err := apiClient.ResolveProjectID(deployProject)
	if err != nil {
		return fmt.Errorf("resolving project: %w", err)
	}

	// Image-based deploy.
	if deployImage != "" {
		fmt.Printf("Deploying image %s to project %s...\n", deployImage, deployProject)
		deployment, err := apiClient.DeployImage(projectID, deployImage)
		if err != nil {
			return fmt.Errorf("deploying image: %w", err)
		}
		printDeployment(deployment)
		return nil
	}

	// Archive-based deploy: tar.gz the current directory.
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("getting working directory: %w", err)
	}

	fmt.Printf("Creating archive of %s...\n", cwd)

	// Load ignore patterns.
	patterns := loadIgnorePatterns(cwd)

	// Create tar.gz in a pipe.
	pr, pw := io.Pipe()

	errCh := make(chan error, 1)
	go func() {
		defer pw.Close()
		errCh <- createTarGz(pw, cwd, patterns)
	}()

	fmt.Printf("Uploading to project %s...\n", deployProject)
	deployment, err := apiClient.Deploy(projectID, pr)
	if err != nil {
		return fmt.Errorf("deploying: %w", err)
	}

	// Check for tar creation errors.
	if tarErr := <-errCh; tarErr != nil {
		fmt.Fprintf(os.Stderr, "Warning: archive creation had errors: %v\n", tarErr)
	}

	printDeployment(deployment)
	return nil
}

func printDeployment(d *cli.Deployment) {
	fmt.Printf("Deployment submitted successfully!\n")
	fmt.Printf("  ID:     %s\n", d.ID)
	fmt.Printf("  Status: %s\n", d.Status)
	fmt.Printf("  Source: %s\n", d.Source)
}

// loadIgnorePatterns reads .gitignore and .njiignore files and returns a list of glob patterns.
func loadIgnorePatterns(dir string) []string {
	var patterns []string

	for _, filename := range []string{".gitignore", ".njiignore"} {
		path := filepath.Join(dir, filename)
		f, err := os.Open(path)
		if err != nil {
			continue
		}

		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			patterns = append(patterns, line)
		}
		f.Close()
	}

	// Always ignore common directories that should never be deployed.
	patterns = append(patterns, ".git", ".nji", "node_modules", ".next", ".turbo", "dist", ".cache")

	return patterns
}

// shouldIgnore checks if a relative path matches any of the ignore patterns.
func shouldIgnore(relPath string, patterns []string) bool {
	for _, pattern := range patterns {
		// Check if the pattern matches any component of the path.
		// Strip trailing slash from pattern (directory indicator).
		p := strings.TrimSuffix(pattern, "/")

		// Match against the full relative path.
		if matched, _ := filepath.Match(p, relPath); matched {
			return true
		}

		// Match against just the filename.
		base := filepath.Base(relPath)
		if matched, _ := filepath.Match(p, base); matched {
			return true
		}

		// Match against each path component (for directory patterns like "node_modules").
		parts := strings.Split(relPath, string(filepath.Separator))
		for _, part := range parts {
			if matched, _ := filepath.Match(p, part); matched {
				return true
			}
		}
	}
	return false
}

// createTarGz creates a tar.gz archive of the given directory, skipping files matching ignore patterns.
func createTarGz(w io.Writer, srcDir string, patterns []string) error {
	gw := gzip.NewWriter(w)
	defer gw.Close()

	tw := tar.NewWriter(gw)
	defer tw.Close()

	return filepath.Walk(srcDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relPath, err := filepath.Rel(srcDir, path)
		if err != nil {
			return err
		}

		// Skip the root directory itself.
		if relPath == "." {
			return nil
		}

		if shouldIgnore(relPath, patterns) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		header, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return fmt.Errorf("creating tar header for %s: %w", relPath, err)
		}
		header.Name = relPath

		if err := tw.WriteHeader(header); err != nil {
			return fmt.Errorf("writing tar header for %s: %w", relPath, err)
		}

		if info.IsDir() {
			return nil
		}

		f, err := os.Open(path)
		if err != nil {
			return fmt.Errorf("opening %s: %w", relPath, err)
		}
		defer f.Close()

		if _, err := io.Copy(tw, f); err != nil {
			return fmt.Errorf("writing %s to archive: %w", relPath, err)
		}

		return nil
	})
}

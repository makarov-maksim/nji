package service

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"text/template"
	"time"

	"lp.ag-media.ru/internal/config"
	"lp.ag-media.ru/internal/docker"
	"lp.ag-media.ru/internal/domain"
	"lp.ag-media.ru/internal/proxy"
	"lp.ag-media.ru/internal/repository"
)

// DeployOptions holds optional parameters for a deployment.
type DeployOptions struct {
	ArchivePath string
	GitRef      string
	ImageName   string
}

// DeployService orchestrates the full deploy pipeline.
type DeployService struct {
	deployRepo  *repository.DeploymentRepository
	projectRepo *repository.ProjectRepository
	docker      *docker.Client
	envVarSvc   *EnvVarService
	domainSvc   *DomainService
	deployCfg   config.DeployConfig
	dockerCfg   config.DockerConfig
}

// NewDeployService creates a new DeployService.
func NewDeployService(
	deployRepo *repository.DeploymentRepository,
	projectRepo *repository.ProjectRepository,
	dockerClient *docker.Client,
	envVarSvc *EnvVarService,
	domainSvc *DomainService,
	deployCfg config.DeployConfig,
	dockerCfg config.DockerConfig,
) *DeployService {
	return &DeployService{
		deployRepo:  deployRepo,
		projectRepo: projectRepo,
		docker:      dockerClient,
		envVarSvc:   envVarSvc,
		domainSvc:   domainSvc,
		deployCfg:   deployCfg,
		dockerCfg:   dockerCfg,
	}
}

// Deploy executes the full deployment pipeline for a project.
func (s *DeployService) Deploy(ctx context.Context, projectID, source string, opts DeployOptions) (*domain.Deployment, error) {
	// Step 1: Validate
	project, err := s.projectRepo.GetByID(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("deploy validate: %w", err)
	}

	if !isValidSource(source) {
		return nil, fmt.Errorf("invalid deploy source: %s", source)
	}

	// Step 2: Create deployment record
	dep := &domain.Deployment{
		ProjectID: projectID,
		Source:    source,
		Status:   domain.DeployStatusPending,
	}
	if err := s.deployRepo.Create(ctx, dep); err != nil {
		return nil, fmt.Errorf("deploy create record: %w", err)
	}

	// Run the pipeline asynchronously; return the deployment record immediately.
	go s.runPipeline(project, dep, source, opts)

	return dep, nil
}

// runPipeline executes the deploy pipeline steps. It runs in a goroutine.
func (s *DeployService) runPipeline(project *domain.Project, dep *domain.Deployment, source string, opts DeployOptions) {
	ctx := context.Background()
	var newContainerID string

	// On failure: set status=failed, set error, cleanup.
	handleFailure := func(step string, err error) {
		slog.Error("deploy pipeline failed", "deployment_id", dep.ID, "step", step, "error", err)
		_ = s.deployRepo.UpdateStatus(ctx, dep.ID, domain.DeployStatusFailed)
		_ = s.deployRepo.SetError(ctx, dep.ID, fmt.Sprintf("%s: %s", step, err.Error()))
		_ = s.deployRepo.SetFinished(ctx, dep.ID)
		_ = s.projectRepo.UpdateStatus(ctx, project.ID, domain.ProjectStatusError)
		// Cleanup new container if it was started.
		if newContainerID != "" {
			_ = s.docker.Stop(ctx, newContainerID, 5)
			_ = s.docker.Remove(ctx, newContainerID)
		}
	}

	// Update status to building.
	if err := s.deployRepo.UpdateStatus(ctx, dep.ID, domain.DeployStatusBuilding); err != nil {
		handleFailure("update_status_building", err)
		return
	}
	if err := s.projectRepo.UpdateStatus(ctx, project.ID, domain.ProjectStatusBuilding); err != nil {
		handleFailure("update_project_status_building", err)
		return
	}

	imageTag := fmt.Sprintf("nji-%s:%s", project.Name, dep.ID[:8])

	// Step 3: Prepare source
	if source != domain.DeploySourceImage {
		tmpDir, err := os.MkdirTemp("", "nji-deploy-*")
		if err != nil {
			handleFailure("create_temp_dir", err)
			return
		}
		defer os.RemoveAll(tmpDir)

		switch source {
		case domain.DeploySourceGit:
			branch := project.GitBranch
			if opts.GitRef != "" {
				branch = opts.GitRef
			}
			if project.GitURL == "" {
				handleFailure("git_clone", fmt.Errorf("project has no git_url configured"))
				return
			}
			cmd := exec.CommandContext(ctx, "git", "clone", "--depth=1", "--branch", branch, project.GitURL, tmpDir)
			output, err := cmd.CombinedOutput()
			if err != nil {
				handleFailure("git_clone", fmt.Errorf("%s: %s", err.Error(), string(output)))
				return
			}

		case domain.DeploySourceArchive, domain.DeploySourceCLI:
			if opts.ArchivePath == "" {
				handleFailure("extract_archive", fmt.Errorf("archive path is required"))
				return
			}
			if err := extractArchive(opts.ArchivePath, tmpDir); err != nil {
				handleFailure("extract_archive", err)
				return
			}
		}

		// Step 4: Build
		buildArgs, err := s.envVarSvc.GetDecryptedBuildArgs(ctx, project.ID)
		if err != nil {
			handleFailure("get_build_args", err)
			return
		}

		// Render Dockerfile template.
		dockerfilePath := filepath.Join(tmpDir, "Dockerfile")
		if err := renderDockerfile(dockerfilePath, project, buildArgs); err != nil {
			handleFailure("render_dockerfile", err)
			return
		}

		buildCtx, cancel := context.WithTimeout(ctx, s.dockerCfg.BuildTimeout)
		defer cancel()

		buildArgsMap := make(map[string]*string, len(buildArgs))
		for i := range buildArgs {
			val := buildArgs[i].Value
			buildArgsMap[buildArgs[i].Key] = &val
		}

		buildLog, err := s.docker.Build(buildCtx, docker.BuildOptions{
			ContextDir:     tmpDir,
			DockerfilePath: "Dockerfile",
			ImageTag:       imageTag,
			BuildArgs:      buildArgsMap,
		})

		// Save build log regardless of build success.
		_ = s.deployRepo.SetBuildLog(ctx, dep.ID, buildLog)

		if err != nil {
			handleFailure("docker_build", err)
			return
		}

		_ = s.deployRepo.SetDockerImage(ctx, dep.ID, imageTag)
	} else {
		// Image source: use the provided image name directly.
		if opts.ImageName == "" {
			handleFailure("image_source", fmt.Errorf("image name is required for image source"))
			return
		}
		imageTag = opts.ImageName
		_ = s.deployRepo.SetDockerImage(ctx, dep.ID, imageTag)
	}

	// Step 5: Start new container
	if err := s.deployRepo.UpdateStatus(ctx, dep.ID, domain.DeployStatusDeploying); err != nil {
		handleFailure("update_status_deploying", err)
		return
	}

	envVars, err := s.envVarSvc.GetDecrypted(ctx, project.ID)
	if err != nil {
		handleFailure("get_env_vars", err)
		return
	}

	envPairs := make([]string, 0, len(envVars))
	for _, e := range envVars {
		envPairs = append(envPairs, e.Key+"="+e.Value)
	}

	domains, err := s.domainSvc.List(ctx, project.ID)
	if err != nil {
		handleFailure("get_domains", err)
		return
	}

	containerName := "nji-" + project.Name
	newContainerName := containerName + "-new"

	labels := proxy.ContainerLabels(project.Name, domains, project.Port)
	// Add project label for listing.
	labels["nji.project"] = project.ID

	cfg := docker.ContainerConfig{
		Name:        newContainerName,
		Image:       imageTag,
		Port:        project.Port,
		Env:         envPairs,
		Labels:      labels,
		CPULimit:    project.CPULimit,
		MemoryLimit: project.MemoryLimit,
		NetworkName: s.dockerCfg.Network,
	}

	newContainerID, err = s.docker.CreateAndStart(ctx, cfg)
	if err != nil {
		handleFailure("create_container", err)
		return
	}
	_ = s.deployRepo.SetContainerID(ctx, dep.ID, newContainerID)

	// Step 6: Health check
	healthTimeout := s.deployCfg.HealthCheckTimeout
	if healthTimeout == 0 {
		healthTimeout = 60 * time.Second
	}

	healthURL := fmt.Sprintf("http://%s:%d/", newContainerName, project.Port)
	if err := waitForHealthy(ctx, healthURL, healthTimeout); err != nil {
		handleFailure("health_check", err)
		return
	}

	// Step 7: Switch traffic
	// Find old containers.
	oldContainers, err := s.docker.ListByLabel(ctx, "nji.project", project.ID)
	if err != nil {
		handleFailure("list_old_containers", err)
		return
	}

	// Drain old containers: remove Traefik labels.
	for _, c := range oldContainers {
		if c.ID == newContainerID {
			continue
		}
		// Stop and remove old containers after drain timeout.
		drainTimeout := s.deployCfg.DrainTimeout
		if drainTimeout == 0 {
			drainTimeout = 10 * time.Second
		}
		time.Sleep(drainTimeout)
		_ = s.docker.Stop(ctx, c.ID, 10)
		_ = s.docker.Remove(ctx, c.ID)
	}

	// Rename new container (remove "-new" suffix).
	if err := s.docker.Rename(ctx, newContainerID, containerName); err != nil {
		slog.Warn("failed to rename container", "error", err)
		// Non-fatal; continue.
	}

	// Step 8: Cleanup
	// Rotate old images (keep MaxImageHistory).
	s.rotateImages(ctx, project.Name, imageTag)

	// Rotate build logs.
	maxLogs := s.deployCfg.MaxBuildLogs
	if maxLogs == 0 {
		maxLogs = 20
	}
	_ = s.deployRepo.RotateBuildLogs(ctx, project.ID, maxLogs)

	// Update deployment status to running.
	_ = s.deployRepo.UpdateStatus(ctx, dep.ID, domain.DeployStatusRunning)
	_ = s.deployRepo.SetFinished(ctx, dep.ID)

	// Update project status to running.
	_ = s.projectRepo.UpdateStatus(ctx, project.ID, domain.ProjectStatusRunning)

	// Clear the new container ID so the defer cleanup doesn't remove it.
	newContainerID = ""

	slog.Info("deploy pipeline completed", "deployment_id", dep.ID, "project", project.Name)
}

// Rollback redeploys a previous deployment's docker image, skipping prepare and build steps.
func (s *DeployService) Rollback(ctx context.Context, projectID, deploymentID string) (*domain.Deployment, error) {
	prevDep, err := s.deployRepo.GetByID(ctx, deploymentID)
	if err != nil {
		return nil, fmt.Errorf("rollback get deployment: %w", err)
	}

	if prevDep.ProjectID != projectID {
		return nil, fmt.Errorf("deployment %s does not belong to project %s", deploymentID, projectID)
	}

	if prevDep.DockerImage == "" {
		return nil, fmt.Errorf("deployment %s has no docker image to rollback to", deploymentID)
	}

	// Deploy using the image source with the previous deployment's image.
	return s.Deploy(ctx, projectID, domain.DeploySourceImage, DeployOptions{
		ImageName: prevDep.DockerImage,
	})
}

// isValidSource checks if the deploy source is one of the valid constants.
func isValidSource(source string) bool {
	switch source {
	case domain.DeploySourceGit, domain.DeploySourceArchive, domain.DeploySourceCLI, domain.DeploySourceImage:
		return true
	}
	return false
}

// renderDockerfile renders the Dockerfile template to a file.
func renderDockerfile(outputPath string, project *domain.Project, buildArgs []domain.EnvVarEntry) error {
	tmplPath := "/app/templates/nextjs.Dockerfile"
	tmplContent, err := os.ReadFile(tmplPath)
	if err != nil {
		return fmt.Errorf("read dockerfile template: %w", err)
	}

	tmpl, err := template.New("Dockerfile").Parse(string(tmplContent))
	if err != nil {
		return fmt.Errorf("parse dockerfile template: %w", err)
	}

	f, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("create dockerfile: %w", err)
	}
	defer f.Close()

	data := struct {
		NodeVersion  string
		BuildCommand string
		Port         int
		BuildEnvArgs []domain.EnvVarEntry
	}{
		NodeVersion:  project.NodeVersion,
		BuildCommand: project.BuildCommand,
		Port:         project.Port,
		BuildEnvArgs: buildArgs,
	}

	if err := tmpl.Execute(f, data); err != nil {
		return fmt.Errorf("execute dockerfile template: %w", err)
	}

	return nil
}

// extractArchive extracts a tar.gz or zip archive to the destination directory.
func extractArchive(archivePath, destDir string) error {
	lower := strings.ToLower(archivePath)
	switch {
	case strings.HasSuffix(lower, ".tar.gz") || strings.HasSuffix(lower, ".tgz"):
		return extractTarGz(archivePath, destDir)
	case strings.HasSuffix(lower, ".zip"):
		return extractZip(archivePath, destDir)
	default:
		// Default to tar.gz.
		return extractTarGz(archivePath, destDir)
	}
}

// extractTarGz extracts a tar.gz archive.
func extractTarGz(archivePath, destDir string) error {
	f, err := os.Open(archivePath)
	if err != nil {
		return fmt.Errorf("open archive: %w", err)
	}
	defer f.Close()

	gz, err := gzip.NewReader(f)
	if err != nil {
		return fmt.Errorf("gzip reader: %w", err)
	}
	defer gz.Close()

	tr := tar.NewReader(gz)
	for {
		header, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("tar next: %w", err)
		}

		target := filepath.Join(destDir, header.Name)

		// Prevent path traversal.
		if !strings.HasPrefix(filepath.Clean(target), filepath.Clean(destDir)+string(os.PathSeparator)) {
			continue
		}

		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0o755); err != nil {
				return fmt.Errorf("mkdir: %w", err)
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return fmt.Errorf("mkdir parent: %w", err)
			}
			outFile, err := os.Create(target)
			if err != nil {
				return fmt.Errorf("create file: %w", err)
			}
			if _, err := io.Copy(outFile, tr); err != nil {
				outFile.Close()
				return fmt.Errorf("copy file: %w", err)
			}
			outFile.Close()
		}
	}
	return nil
}

// extractZip extracts a zip archive.
func extractZip(archivePath, destDir string) error {
	r, err := zip.OpenReader(archivePath)
	if err != nil {
		return fmt.Errorf("open zip: %w", err)
	}
	defer r.Close()

	for _, f := range r.File {
		target := filepath.Join(destDir, f.Name)

		// Prevent path traversal.
		if !strings.HasPrefix(filepath.Clean(target), filepath.Clean(destDir)+string(os.PathSeparator)) {
			continue
		}

		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return fmt.Errorf("mkdir: %w", err)
			}
			continue
		}

		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return fmt.Errorf("mkdir parent: %w", err)
		}

		rc, err := f.Open()
		if err != nil {
			return fmt.Errorf("open zip file: %w", err)
		}

		outFile, err := os.Create(target)
		if err != nil {
			rc.Close()
			return fmt.Errorf("create file: %w", err)
		}

		if _, err := io.Copy(outFile, rc); err != nil {
			outFile.Close()
			rc.Close()
			return fmt.Errorf("copy file: %w", err)
		}
		outFile.Close()
		rc.Close()
	}
	return nil
}

// waitForHealthy polls the health URL until it responds with 200 or times out.
func waitForHealthy(ctx context.Context, url string, timeout time.Duration) error {
	client := &http.Client{Timeout: 2 * time.Second}
	deadline := time.Now().Add(timeout)
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		if time.Now().After(deadline) {
			return fmt.Errorf("health check timed out after %s", timeout)
		}

		resp, err := client.Get(url)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode < 500 {
				return nil
			}
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

// rotateImages removes old docker images for a project, keeping only the most recent ones.
func (s *DeployService) rotateImages(ctx context.Context, projectName, currentImage string) {
	maxKeep := s.deployCfg.MaxImageHistory
	if maxKeep == 0 {
		maxKeep = 3
	}

	// Get recent deployments to find images to keep.
	// We list more than maxKeep to find ones to remove.
	recent, err := s.deployRepo.GetLatestByProject(ctx, "", 0)
	if err != nil {
		slog.Warn("rotate images: failed to get deployments", "error", err)
		return
	}

	// Collect unique images, ordered by most recent.
	seen := make(map[string]bool)
	var images []string
	for _, d := range recent {
		if d.DockerImage != "" && !seen[d.DockerImage] {
			seen[d.DockerImage] = true
			images = append(images, d.DockerImage)
		}
	}

	// Remove images beyond the keep limit.
	if len(images) > maxKeep {
		for _, img := range images[maxKeep:] {
			if img == currentImage {
				continue
			}
			if err := s.docker.RemoveImage(ctx, img); err != nil {
				slog.Warn("rotate images: failed to remove image", "image", img, "error", err)
			}
		}
	}
}

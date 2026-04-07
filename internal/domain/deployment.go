package domain

import "time"

type Deployment struct {
	ID           string     `json:"id"`
	ProjectID    string     `json:"project_id"`
	Source       string     `json:"source"`
	GitCommit    string     `json:"git_commit,omitempty"`
	GitMessage   string     `json:"git_message,omitempty"`
	DockerImage  string     `json:"docker_image,omitempty"`
	ContainerID  string     `json:"container_id,omitempty"`
	Status       string     `json:"status"`
	BuildLog     string     `json:"build_log,omitempty"`
	ErrorMessage string     `json:"error_message,omitempty"`
	DeployedBy   string     `json:"deployed_by,omitempty"`
	StartedAt    *time.Time `json:"started_at,omitempty"`
	FinishedAt   *time.Time `json:"finished_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
}

const (
	DeploySourceGit     = "git"
	DeploySourceArchive = "archive"
	DeploySourceCLI     = "cli"
	DeploySourceImage   = "image"

	DeployStatusPending   = "pending"
	DeployStatusBuilding  = "building"
	DeployStatusDeploying = "deploying"
	DeployStatusRunning   = "running"
	DeployStatusStopped   = "stopped"
	DeployStatusFailed    = "failed"
)

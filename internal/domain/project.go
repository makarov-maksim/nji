package domain

import "time"

type Project struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	DisplayName    string    `json:"display_name"`
	Description    string    `json:"description,omitempty"`
	GitURL         string    `json:"git_url,omitempty"`
	GitBranch      string    `json:"git_branch"`
	BuildCommand   string    `json:"build_command"`
	InstallCommand string    `json:"install_command"`
	NodeVersion    string    `json:"node_version"`
	Port           int       `json:"port"`
	CPULimit       float64   `json:"cpu_limit"`
	MemoryLimit    int64     `json:"memory_limit"`
	AutoDeploy     bool      `json:"auto_deploy"`
	WebhookSecret  string    `json:"-"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

const (
	ProjectStatusCreated  = "created"
	ProjectStatusBuilding = "building"
	ProjectStatusRunning  = "running"
	ProjectStatusStopped  = "stopped"
	ProjectStatusError    = "error"
)

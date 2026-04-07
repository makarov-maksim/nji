package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"time"
)

// Project represents a project returned by the API.
type Project struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
	Description string `json:"description,omitempty"`
	Status      string `json:"status"`
	Port        int    `json:"port"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

// Deployment represents a deployment returned by the API.
type Deployment struct {
	ID           string  `json:"id"`
	ProjectID    string  `json:"project_id"`
	Source       string  `json:"source"`
	DockerImage  string  `json:"docker_image,omitempty"`
	Status       string  `json:"status"`
	ErrorMessage string  `json:"error_message,omitempty"`
	DeployedBy   string  `json:"deployed_by,omitempty"`
	StartedAt    *string `json:"started_at,omitempty"`
	FinishedAt   *string `json:"finished_at,omitempty"`
	CreatedAt    string  `json:"created_at"`
}

// EnvVar represents an environment variable entry returned by the API.
type EnvVar struct {
	Key        string `json:"key"`
	Value      string `json:"value,omitempty"`
	IsBuildArg bool   `json:"is_build_arg"`
}

// Status holds combined health and metrics information for a project.
type Status struct {
	ProjectID   string        `json:"project_id"`
	Health      string        `json:"health"`
	CPUPercent  float64       `json:"cpu_percent"`
	MemoryUsage int64         `json:"memory_usage"`
	MemoryLimit int64         `json:"memory_limit"`
	LastDeploy  *Deployment   `json:"last_deploy,omitempty"`
	Metrics     []MetricPoint `json:"metrics,omitempty"`
}

// MetricPoint holds a single metrics snapshot.
type MetricPoint struct {
	Timestamp   string  `json:"timestamp"`
	CPUPercent  float64 `json:"cpu_percent"`
	MemoryUsage int64   `json:"memory_usage"`
	MemoryLimit int64   `json:"memory_limit"`
	NetworkRx   int64   `json:"network_rx"`
	NetworkTx   int64   `json:"network_tx"`
}

// UserInfo represents the authenticated user returned by /api/auth/me.
type UserInfo struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

// Client is an HTTP client for the NJI API.
type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

// NewClient creates a new API client.
func NewClient(baseURL, apiKey string) *Client {
	return &Client{
		baseURL: baseURL,
		apiKey:  apiKey,
		httpClient: &http.Client{
			Timeout: 10 * time.Minute,
		},
	}
}

// doRequest performs an HTTP request with the Authorization header set.
func (c *Client) doRequest(method, path string, body io.Reader) (*http.Response, error) {
	url := c.baseURL + path
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}
	if body != nil && method != http.MethodGet {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}

	return resp, nil
}

// apiError represents an error returned by the API.
type apiError struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// checkResponse checks for non-2xx status codes and returns a descriptive error.
func checkResponse(resp *http.Response) error {
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}

	defer resp.Body.Close()
	var ae apiError
	if err := json.NewDecoder(resp.Body).Decode(&ae); err == nil && ae.Error.Message != "" {
		return fmt.Errorf("API error (%d): %s", resp.StatusCode, ae.Error.Message)
	}
	return fmt.Errorf("API error: unexpected status %d", resp.StatusCode)
}

// dataWrapper is used to unwrap the {"data": ...} envelope.
type dataWrapper struct {
	Data json.RawMessage `json:"data"`
}

// listWrapper is used to unwrap the {"data": ..., "meta": ...} envelope.
type listWrapper struct {
	Data json.RawMessage `json:"data"`
	Meta struct {
		Total   int `json:"total"`
		Page    int `json:"page"`
		PerPage int `json:"per_page"`
	} `json:"meta"`
}

// Login validates the API key by calling GET /api/auth/me.
func (c *Client) Login(email, password string) error {
	resp, err := c.doRequest(http.MethodGet, "/api/v1/auth/me", nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("authentication failed: %w", err)
	}

	return nil
}

// GetMe returns the authenticated user info.
func (c *Client) GetMe() (*UserInfo, error) {
	resp, err := c.doRequest(http.MethodGet, "/api/v1/auth/me", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if err := checkResponse(resp); err != nil {
		return nil, err
	}

	var wrapper dataWrapper
	if err := json.NewDecoder(resp.Body).Decode(&wrapper); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	var user UserInfo
	if err := json.Unmarshal(wrapper.Data, &user); err != nil {
		return nil, fmt.Errorf("decoding user: %w", err)
	}

	return &user, nil
}

// ListProjects returns all projects.
func (c *Client) ListProjects() ([]Project, error) {
	resp, err := c.doRequest(http.MethodGet, "/api/v1/projects", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if err := checkResponse(resp); err != nil {
		return nil, err
	}

	var wrapper listWrapper
	if err := json.NewDecoder(resp.Body).Decode(&wrapper); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	var projects []Project
	if err := json.Unmarshal(wrapper.Data, &projects); err != nil {
		return nil, fmt.Errorf("decoding projects: %w", err)
	}

	return projects, nil
}

// ResolveProjectID resolves a project name or ID to a UUID.
// If the input looks like a UUID, it is returned as-is.
// Otherwise, it searches by name in the project list.
func (c *Client) ResolveProjectID(nameOrID string) (string, error) {
	// Simple UUID check (8-4-4-4-12 hex)
	if len(nameOrID) == 36 && nameOrID[8] == '-' {
		return nameOrID, nil
	}

	projects, err := c.ListProjects()
	if err != nil {
		return "", fmt.Errorf("listing projects: %w", err)
	}

	for _, p := range projects {
		if p.Name == nameOrID {
			return p.ID, nil
		}
	}

	return "", fmt.Errorf("project %q not found", nameOrID)
}

// CreateProject creates a new project with the given name.
func (c *Client) CreateProject(name string) (*Project, error) {
	body, _ := json.Marshal(map[string]string{"name": name})
	resp, err := c.doRequest(http.MethodPost, "/api/v1/projects", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if err := checkResponse(resp); err != nil {
		return nil, err
	}

	var wrapper dataWrapper
	if err := json.NewDecoder(resp.Body).Decode(&wrapper); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	var project Project
	if err := json.Unmarshal(wrapper.Data, &project); err != nil {
		return nil, fmt.Errorf("decoding project: %w", err)
	}

	return &project, nil
}

// Deploy uploads an archive and triggers a deployment.
func (c *Client) Deploy(projectID string, archiveReader io.Reader) (*Deployment, error) {
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	part, err := writer.CreateFormFile("file", "deploy.tar.gz")
	if err != nil {
		return nil, fmt.Errorf("creating form file: %w", err)
	}

	if _, err := io.Copy(part, archiveReader); err != nil {
		return nil, fmt.Errorf("copying archive data: %w", err)
	}

	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("closing multipart writer: %w", err)
	}

	fmt.Printf("Archive size: %.1f MB\n", float64(buf.Len())/(1024*1024))

	url := c.baseURL + fmt.Sprintf("/api/v1/projects/%s/deploy/upload", projectID)
	req, err := http.NewRequest(http.MethodPost, url, &buf)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("uploading archive: %w", err)
	}
	defer resp.Body.Close()

	if err := checkResponse(resp); err != nil {
		return nil, err
	}

	var wrapper dataWrapper
	if err := json.NewDecoder(resp.Body).Decode(&wrapper); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	var deployment Deployment
	if err := json.Unmarshal(wrapper.Data, &deployment); err != nil {
		return nil, fmt.Errorf("decoding deployment: %w", err)
	}

	return &deployment, nil
}

// DeployImage triggers a deployment from a Docker image.
func (c *Client) DeployImage(projectID, image string) (*Deployment, error) {
	body, _ := json.Marshal(map[string]string{"image": image})
	path := fmt.Sprintf("/api/v1/projects/%s/deploy", projectID)
	resp, err := c.doRequest(http.MethodPost, path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if err := checkResponse(resp); err != nil {
		return nil, err
	}

	var wrapper dataWrapper
	if err := json.NewDecoder(resp.Body).Decode(&wrapper); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	var deployment Deployment
	if err := json.Unmarshal(wrapper.Data, &deployment); err != nil {
		return nil, fmt.Errorf("decoding deployment: %w", err)
	}

	return &deployment, nil
}

// ListDeployments returns deployments for a project.
func (c *Client) ListDeployments(projectID string) ([]Deployment, error) {
	path := fmt.Sprintf("/api/v1/projects/%s/deployments", projectID)
	resp, err := c.doRequest(http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if err := checkResponse(resp); err != nil {
		return nil, err
	}

	var wrapper dataWrapper
	if err := json.NewDecoder(resp.Body).Decode(&wrapper); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	var deployments []Deployment
	if err := json.Unmarshal(wrapper.Data, &deployments); err != nil {
		return nil, fmt.Errorf("decoding deployments: %w", err)
	}

	return deployments, nil
}

// Rollback triggers a rollback to a specific deployment.
func (c *Client) Rollback(projectID, deploymentID string) (*Deployment, error) {
	path := fmt.Sprintf("/api/v1/projects/%s/deployments/%s/rollback", projectID, deploymentID)
	resp, err := c.doRequest(http.MethodPost, path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if err := checkResponse(resp); err != nil {
		return nil, err
	}

	var wrapper dataWrapper
	if err := json.NewDecoder(resp.Body).Decode(&wrapper); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	var deployment Deployment
	if err := json.Unmarshal(wrapper.Data, &deployment); err != nil {
		return nil, fmt.Errorf("decoding deployment: %w", err)
	}

	return &deployment, nil
}

// GetLogs returns an SSE stream reader for project logs.
func (c *Client) GetLogs(projectID string, follow bool) (io.ReadCloser, error) {
	path := fmt.Sprintf("/api/v1/projects/%s/logs", projectID)
	if follow {
		path += "?follow=true"
	}

	url := c.baseURL + path
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}
	req.Header.Set("Accept", "text/event-stream")

	// Use a client with no timeout for streaming.
	streamClient := &http.Client{}
	resp, err := streamClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("connecting to log stream: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		resp.Body.Close()
		return nil, err
	}

	return resp.Body, nil
}

// ListEnvVars returns environment variables for a project.
func (c *Client) ListEnvVars(projectID string) ([]EnvVar, error) {
	path := fmt.Sprintf("/api/v1/projects/%s/env", projectID)
	resp, err := c.doRequest(http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if err := checkResponse(resp); err != nil {
		return nil, err
	}

	var wrapper dataWrapper
	if err := json.NewDecoder(resp.Body).Decode(&wrapper); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	var vars []EnvVar
	if err := json.Unmarshal(wrapper.Data, &vars); err != nil {
		return nil, fmt.Errorf("decoding env vars: %w", err)
	}

	return vars, nil
}

// SetEnvVars sets environment variables for a project.
func (c *Client) SetEnvVars(projectID string, vars map[string]string) error {
	type entry struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}
	var entries []entry
	for k, v := range vars {
		entries = append(entries, entry{Key: k, Value: v})
	}

	body, _ := json.Marshal(map[string]interface{}{"vars": entries})
	path := fmt.Sprintf("/api/v1/projects/%s/env", projectID)
	resp, err := c.doRequest(http.MethodPut, path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	return checkResponse(resp)
}

// GetStatus returns combined health and metrics information for a project.
func (c *Client) GetStatus(projectID string) (*Status, error) {
	status := &Status{ProjectID: projectID}

	// Get health.
	healthPath := fmt.Sprintf("/api/v1/projects/%s/health", projectID)
	healthResp, err := c.doRequest(http.MethodGet, healthPath, nil)
	if err == nil {
		defer healthResp.Body.Close()
		if healthResp.StatusCode == http.StatusOK {
			var wrapper dataWrapper
			if err := json.NewDecoder(healthResp.Body).Decode(&wrapper); err == nil {
				var healthData struct {
					Status string `json:"status"`
				}
				if err := json.Unmarshal(wrapper.Data, &healthData); err == nil {
					status.Health = healthData.Status
				}
			}
		}
	}
	if status.Health == "" {
		status.Health = "unknown"
	}

	// Get metrics.
	metricsPath := fmt.Sprintf("/api/v1/projects/%s/metrics", projectID)
	metricsResp, err := c.doRequest(http.MethodGet, metricsPath, nil)
	if err == nil {
		defer metricsResp.Body.Close()
		if metricsResp.StatusCode == http.StatusOK {
			var wrapper dataWrapper
			if err := json.NewDecoder(metricsResp.Body).Decode(&wrapper); err == nil {
				var metrics []MetricPoint
				if err := json.Unmarshal(wrapper.Data, &metrics); err == nil {
					status.Metrics = metrics
					if len(metrics) > 0 {
						latest := metrics[len(metrics)-1]
						status.CPUPercent = latest.CPUPercent
						status.MemoryUsage = latest.MemoryUsage
						status.MemoryLimit = latest.MemoryLimit
					}
				}
			}
		}
	}

	// Get last deployment.
	deployments, err := c.ListDeployments(projectID)
	if err == nil && len(deployments) > 0 {
		status.LastDeploy = &deployments[0]
	}

	return status, nil
}

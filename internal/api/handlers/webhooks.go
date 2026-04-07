package handlers

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"lp.ag-media.ru/internal/domain"
	"lp.ag-media.ru/internal/repository"
	"lp.ag-media.ru/internal/service"
)

// WebhookHandler handles incoming webhook requests from GitHub, GitLab, and Gitea.
type WebhookHandler struct {
	projects *repository.ProjectRepository
	deployer *service.DeployService
}

// NewWebhookHandler creates a new WebhookHandler.
func NewWebhookHandler(projects *repository.ProjectRepository, deployer *service.DeployService) *WebhookHandler {
	return &WebhookHandler{
		projects: projects,
		deployer: deployer,
	}
}

// Routes registers webhook routes.
func (h *WebhookHandler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Post("/github", h.HandleGitHub)
	r.Post("/gitlab", h.HandleGitLab)
	r.Post("/gitea", h.HandleGitea)
	return r
}

// --- GitHub ---

// githubPayload represents the relevant fields from a GitHub push event.
type githubPayload struct {
	Ref        string `json:"ref"`
	Repository struct {
		CloneURL string `json:"clone_url"`
	} `json:"repository"`
	HeadCommit struct {
		ID      string `json:"id"`
		Message string `json:"message"`
	} `json:"head_commit"`
}

// HandleGitHub handles POST /api/webhooks/github.
func (h *WebhookHandler) HandleGitHub(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		respondWebhook(w, http.StatusOK, "error", "failed to read request body")
		return
	}

	var payload githubPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		respondWebhook(w, http.StatusOK, "error", "invalid JSON payload")
		return
	}

	gitURL := payload.Repository.CloneURL
	if gitURL == "" {
		respondWebhook(w, http.StatusOK, "ignored", "no repository URL in payload")
		return
	}

	project, err := h.findProjectByGitURL(r, gitURL)
	if err != nil {
		respondWebhook(w, http.StatusOK, "ignored", err.Error())
		return
	}

	// Verify HMAC-SHA256 signature.
	sigHeader := r.Header.Get("X-Hub-Signature-256")
	if sigHeader == "" {
		respondWebhook(w, http.StatusOK, "error", "missing X-Hub-Signature-256 header")
		return
	}
	// GitHub sends signature in format "sha256=<hex>"
	signature := strings.TrimPrefix(sigHeader, "sha256=")
	if !verifyHMACSHA256(body, project.WebhookSecret, signature) {
		respondWebhook(w, http.StatusOK, "error", "invalid signature")
		return
	}

	if !project.AutoDeploy {
		respondWebhook(w, http.StatusOK, "ignored", "auto_deploy is disabled")
		return
	}

	branch := branchFromRef(payload.Ref)
	if branch != project.GitBranch {
		respondWebhook(w, http.StatusOK, "ignored", fmt.Sprintf("branch %s does not match configured branch %s", branch, project.GitBranch))
		return
	}

	dep, err := h.deployer.Deploy(r.Context(), project.ID, domain.DeploySourceGit, service.DeployOptions{
		GitRef: branch,
	})
	if err != nil {
		slog.Error("webhook deploy failed", "provider", "github", "project_id", project.ID, "error", err)
		respondWebhook(w, http.StatusOK, "error", "failed to trigger deployment")
		return
	}

	respondWebhookDeploy(w, dep.ID)
}

// --- GitLab ---

// gitlabPayload represents the relevant fields from a GitLab push event.
type gitlabPayload struct {
	Ref     string `json:"ref"`
	Project struct {
		GitHTTPURL string `json:"git_http_url"`
	} `json:"project"`
	Commits []struct {
		ID      string `json:"id"`
		Message string `json:"message"`
	} `json:"commits"`
}

// HandleGitLab handles POST /api/webhooks/gitlab.
func (h *WebhookHandler) HandleGitLab(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		respondWebhook(w, http.StatusOK, "error", "failed to read request body")
		return
	}

	var payload gitlabPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		respondWebhook(w, http.StatusOK, "error", "invalid JSON payload")
		return
	}

	gitURL := payload.Project.GitHTTPURL
	if gitURL == "" {
		respondWebhook(w, http.StatusOK, "ignored", "no repository URL in payload")
		return
	}

	project, err := h.findProjectByGitURL(r, gitURL)
	if err != nil {
		respondWebhook(w, http.StatusOK, "ignored", err.Error())
		return
	}

	// Verify token: GitLab sends the secret in X-Gitlab-Token header.
	token := r.Header.Get("X-Gitlab-Token")
	if token == "" || token != project.WebhookSecret {
		respondWebhook(w, http.StatusOK, "error", "invalid or missing token")
		return
	}

	if !project.AutoDeploy {
		respondWebhook(w, http.StatusOK, "ignored", "auto_deploy is disabled")
		return
	}

	branch := branchFromRef(payload.Ref)
	if branch != project.GitBranch {
		respondWebhook(w, http.StatusOK, "ignored", fmt.Sprintf("branch %s does not match configured branch %s", branch, project.GitBranch))
		return
	}

	dep, err := h.deployer.Deploy(r.Context(), project.ID, domain.DeploySourceGit, service.DeployOptions{
		GitRef: branch,
	})
	if err != nil {
		slog.Error("webhook deploy failed", "provider", "gitlab", "project_id", project.ID, "error", err)
		respondWebhook(w, http.StatusOK, "error", "failed to trigger deployment")
		return
	}

	respondWebhookDeploy(w, dep.ID)
}

// --- Gitea ---

// giteaPayload represents the relevant fields from a Gitea push event.
type giteaPayload struct {
	Ref        string `json:"ref"`
	Repository struct {
		CloneURL string `json:"clone_url"`
	} `json:"repository"`
	Commits []struct {
		ID      string `json:"id"`
		Message string `json:"message"`
	} `json:"commits"`
}

// HandleGitea handles POST /api/webhooks/gitea.
func (h *WebhookHandler) HandleGitea(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		respondWebhook(w, http.StatusOK, "error", "failed to read request body")
		return
	}

	var payload giteaPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		respondWebhook(w, http.StatusOK, "error", "invalid JSON payload")
		return
	}

	gitURL := payload.Repository.CloneURL
	if gitURL == "" {
		respondWebhook(w, http.StatusOK, "ignored", "no repository URL in payload")
		return
	}

	project, err := h.findProjectByGitURL(r, gitURL)
	if err != nil {
		respondWebhook(w, http.StatusOK, "ignored", err.Error())
		return
	}

	// Verify HMAC-SHA256 signature. Gitea sends hex string in X-Gitea-Signature (no prefix).
	signature := r.Header.Get("X-Gitea-Signature")
	if signature == "" {
		respondWebhook(w, http.StatusOK, "error", "missing X-Gitea-Signature header")
		return
	}
	if !verifyHMACSHA256(body, project.WebhookSecret, signature) {
		respondWebhook(w, http.StatusOK, "error", "invalid signature")
		return
	}

	if !project.AutoDeploy {
		respondWebhook(w, http.StatusOK, "ignored", "auto_deploy is disabled")
		return
	}

	branch := branchFromRef(payload.Ref)
	if branch != project.GitBranch {
		respondWebhook(w, http.StatusOK, "ignored", fmt.Sprintf("branch %s does not match configured branch %s", branch, project.GitBranch))
		return
	}

	dep, err := h.deployer.Deploy(r.Context(), project.ID, domain.DeploySourceGit, service.DeployOptions{
		GitRef: branch,
	})
	if err != nil {
		slog.Error("webhook deploy failed", "provider", "gitea", "project_id", project.ID, "error", err)
		respondWebhook(w, http.StatusOK, "error", "failed to trigger deployment")
		return
	}

	respondWebhookDeploy(w, dep.ID)
}

// --- Helpers ---

// verifyHMACSHA256 computes HMAC-SHA256 of body using secret and compares it
// with the provided hex-encoded signature using constant-time comparison.
func verifyHMACSHA256(body []byte, secret, signature string) bool {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	expected := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(signature))
}

// branchFromRef extracts the branch name from a git ref like "refs/heads/main".
func branchFromRef(ref string) string {
	const prefix = "refs/heads/"
	if strings.HasPrefix(ref, prefix) {
		return ref[len(prefix):]
	}
	return ref
}

// findProjectByGitURL looks up a project by its git URL.
func (h *WebhookHandler) findProjectByGitURL(r *http.Request, gitURL string) (*domain.Project, error) {
	project, err := h.projects.GetByGitURL(r.Context(), gitURL)
	if err != nil {
		return nil, fmt.Errorf("no project found for git URL: %s", gitURL)
	}
	return project, nil
}

// webhookResponse is the JSON body returned by webhook handlers.
type webhookResponse struct {
	Status       string `json:"status"`
	Reason       string `json:"reason,omitempty"`
	DeploymentID string `json:"deployment_id,omitempty"`
}

// respondWebhook writes a webhook JSON response.
func respondWebhook(w http.ResponseWriter, status int, webhookStatus, reason string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(webhookResponse{
		Status: webhookStatus,
		Reason: reason,
	})
}

// respondWebhookDeploy writes a successful webhook deploy response.
func respondWebhookDeploy(w http.ResponseWriter, deploymentID string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(webhookResponse{
		Status:       "deploy triggered",
		DeploymentID: deploymentID,
	})
}

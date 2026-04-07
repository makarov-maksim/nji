package handlers

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestVerifyHMACSHA256_Valid(t *testing.T) {
	secret := "mysecretkey"
	body := []byte(`{"ref":"refs/heads/main"}`)

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	expected := hex.EncodeToString(mac.Sum(nil))

	if !verifyHMACSHA256(body, secret, expected) {
		t.Errorf("verifyHMACSHA256 returned false for valid signature")
	}
}

func TestVerifyHMACSHA256_Invalid(t *testing.T) {
	secret := "mysecretkey"
	body := []byte(`{"ref":"refs/heads/main"}`)

	if verifyHMACSHA256(body, secret, "invalidsignature") {
		t.Errorf("verifyHMACSHA256 returned true for invalid signature")
	}
}

func TestVerifyHMACSHA256_WrongSecret(t *testing.T) {
	secret := "mysecretkey"
	wrongSecret := "wrongsecret"
	body := []byte(`{"ref":"refs/heads/main"}`)

	mac := hmac.New(sha256.New, []byte(wrongSecret))
	mac.Write(body)
	sig := hex.EncodeToString(mac.Sum(nil))

	if verifyHMACSHA256(body, secret, sig) {
		t.Errorf("verifyHMACSHA256 returned true for signature with wrong secret")
	}
}

func TestVerifyHMACSHA256_EmptyBody(t *testing.T) {
	secret := "mysecretkey"
	body := []byte("")

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	expected := hex.EncodeToString(mac.Sum(nil))

	if !verifyHMACSHA256(body, secret, expected) {
		t.Errorf("verifyHMACSHA256 returned false for valid signature with empty body")
	}
}

func TestBranchFromRef(t *testing.T) {
	tests := []struct {
		name     string
		ref      string
		expected string
	}{
		{
			name:     "standard branch ref",
			ref:      "refs/heads/main",
			expected: "main",
		},
		{
			name:     "develop branch",
			ref:      "refs/heads/develop",
			expected: "develop",
		},
		{
			name:     "feature branch with slashes",
			ref:      "refs/heads/feature/my-feature",
			expected: "feature/my-feature",
		},
		{
			name:     "tag ref returns as-is",
			ref:      "refs/tags/v1.0.0",
			expected: "refs/tags/v1.0.0",
		},
		{
			name:     "plain branch name",
			ref:      "main",
			expected: "main",
		},
		{
			name:     "empty ref",
			ref:      "",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := branchFromRef(tt.ref)
			if result != tt.expected {
				t.Errorf("branchFromRef(%q) = %q, want %q", tt.ref, result, tt.expected)
			}
		})
	}
}

func TestHandleGitHub_NoRepoURL(t *testing.T) {
	handler := &WebhookHandler{}

	// Payload with empty clone_url — should be ignored before hitting the DB.
	payload := githubPayload{}
	payload.Ref = "refs/heads/main"
	payload.HeadCommit.ID = "abc123"
	// Repository.CloneURL is deliberately left empty.
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPost, "/api/webhooks/github", strings.NewReader(string(body)))
	rec := httptest.NewRecorder()

	handler.HandleGitHub(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	var resp webhookResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if resp.Status != "ignored" {
		t.Errorf("expected status 'ignored', got %q", resp.Status)
	}
	if resp.Reason != "no repository URL in payload" {
		t.Errorf("expected reason about missing URL, got %q", resp.Reason)
	}
}

func TestHandleGitLab_NoRepoURL(t *testing.T) {
	handler := &WebhookHandler{}

	// Payload with empty git_http_url — should be ignored before hitting the DB.
	payload := gitlabPayload{}
	payload.Ref = "refs/heads/main"
	// Project.GitHTTPURL is deliberately left empty.
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPost, "/api/webhooks/gitlab", strings.NewReader(string(body)))
	rec := httptest.NewRecorder()

	handler.HandleGitLab(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	var resp webhookResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if resp.Status != "ignored" {
		t.Errorf("expected status 'ignored', got %q", resp.Status)
	}
	if resp.Reason != "no repository URL in payload" {
		t.Errorf("expected reason about missing URL, got %q", resp.Reason)
	}
}

func TestHandleGitea_NoRepoURL(t *testing.T) {
	handler := &WebhookHandler{}

	// Payload with empty clone_url — should be ignored before hitting the DB.
	payload := giteaPayload{}
	payload.Ref = "refs/heads/main"
	// Repository.CloneURL is deliberately left empty.
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPost, "/api/webhooks/gitea", strings.NewReader(string(body)))
	rec := httptest.NewRecorder()

	handler.HandleGitea(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	var resp webhookResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if resp.Status != "ignored" {
		t.Errorf("expected status 'ignored', got %q", resp.Status)
	}
	if resp.Reason != "no repository URL in payload" {
		t.Errorf("expected reason about missing URL, got %q", resp.Reason)
	}
}

func TestHandleGitLab_InvalidJSON(t *testing.T) {
	handler := &WebhookHandler{}

	req := httptest.NewRequest(http.MethodPost, "/api/webhooks/gitlab", strings.NewReader("not json"))
	rec := httptest.NewRecorder()

	handler.HandleGitLab(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	var resp webhookResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if resp.Status != "error" {
		t.Errorf("expected status 'error', got %q", resp.Status)
	}
}

func TestHandleGitea_InvalidJSON(t *testing.T) {
	handler := &WebhookHandler{}

	req := httptest.NewRequest(http.MethodPost, "/api/webhooks/gitea", strings.NewReader("not json"))
	rec := httptest.NewRecorder()

	handler.HandleGitea(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	var resp webhookResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if resp.Status != "error" {
		t.Errorf("expected status 'error', got %q", resp.Status)
	}
}

func TestHandleGitHub_EmptyPayload(t *testing.T) {
	handler := &WebhookHandler{}

	req := httptest.NewRequest(http.MethodPost, "/api/webhooks/github", strings.NewReader(""))
	rec := httptest.NewRecorder()

	handler.HandleGitHub(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	var resp webhookResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	// Empty body will fail JSON parsing or have empty clone_url.
	if resp.Status != "error" && resp.Status != "ignored" {
		t.Errorf("expected status 'error' or 'ignored', got %q", resp.Status)
	}
}

func TestHandleGitHub_InvalidJSON(t *testing.T) {
	handler := &WebhookHandler{}

	req := httptest.NewRequest(http.MethodPost, "/api/webhooks/github", strings.NewReader("{invalid"))
	rec := httptest.NewRecorder()

	handler.HandleGitHub(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	var resp webhookResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if resp.Status != "error" {
		t.Errorf("expected status 'error', got %q", resp.Status)
	}
}

func TestRespondWebhook(t *testing.T) {
	rec := httptest.NewRecorder()
	respondWebhook(rec, http.StatusOK, "ignored", "branch mismatch")

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	var resp webhookResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if resp.Status != "ignored" {
		t.Errorf("expected status 'ignored', got %q", resp.Status)
	}
	if resp.Reason != "branch mismatch" {
		t.Errorf("expected reason 'branch mismatch', got %q", resp.Reason)
	}
}

func TestRespondWebhookDeploy(t *testing.T) {
	rec := httptest.NewRecorder()
	respondWebhookDeploy(rec, "deploy-123")

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	var resp webhookResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if resp.Status != "deploy triggered" {
		t.Errorf("expected status 'deploy triggered', got %q", resp.Status)
	}
	if resp.DeploymentID != "deploy-123" {
		t.Errorf("expected deployment_id 'deploy-123', got %q", resp.DeploymentID)
	}
}

func TestVerifyHMACSHA256_KnownVector(t *testing.T) {
	// Test with a known HMAC-SHA256 computation.
	secret := "secret"
	body := []byte("Hello, World!")

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	expected := hex.EncodeToString(mac.Sum(nil))

	// Verify the function produces the same result.
	if !verifyHMACSHA256(body, secret, expected) {
		t.Errorf("verifyHMACSHA256 failed for known test vector")
	}

	// Verify it rejects a tampered body.
	if verifyHMACSHA256([]byte("Tampered!"), secret, expected) {
		t.Errorf("verifyHMACSHA256 should reject tampered body")
	}
}

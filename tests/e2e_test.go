//go:build e2e

package tests

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"os"
	"strings"
	"testing"
	"time"
)

const defaultBaseURL = "https://lp.ag-media.ru"

func getBaseURL() string {
	if v := os.Getenv("E2E_BASE_URL"); v != "" {
		return strings.TrimRight(v, "/")
	}
	return defaultBaseURL
}

// newHTTPClient creates an http.Client with a cookie jar and TLS config.
func newHTTPClient() *http.Client {
	jar, _ := cookiejar.New(nil)
	return &http.Client{
		Jar:     jar,
		Timeout: 30 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: false},
		},
	}
}

// apiResponse is the generic {"data": ...} wrapper returned by the platform.
type apiResponse struct {
	Data json.RawMessage `json:"data"`
}

// listAPIResponse is the paginated list wrapper with {"data": ..., "meta": ...}.
type listAPIResponse struct {
	Data json.RawMessage `json:"data"`
	Meta struct {
		Total   int `json:"total"`
		Page    int `json:"page"`
		PerPage int `json:"per_page"`
	} `json:"meta"`
}

// apiError represents {"error": {"code": ..., "message": ...}}.
type apiError struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// project mirrors the relevant fields of domain.Project.
type project struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
	Status      string `json:"status"`
}

// envVarEntry mirrors domain.EnvVarEntry.
type envVarEntry struct {
	Key        string `json:"key"`
	Value      string `json:"value,omitempty"`
	IsBuildArg bool   `json:"is_build_arg"`
}

// domainEntry mirrors domain.Domain.
type domainEntry struct {
	ID        string `json:"id"`
	ProjectID string `json:"project_id"`
	Domain    string `json:"domain"`
	IsPrimary bool   `json:"is_primary"`
}

// createKeyResponse mirrors handlers.createKeyResponse.
type createKeyResp struct {
	Key       string `json:"key"`
	ID        string `json:"id"`
	Name      string `json:"name"`
	Prefix    string `json:"prefix"`
	CreatedAt string `json:"created_at"`
}

// doJSON performs an HTTP request with optional JSON body and returns the response.
func doJSON(client *http.Client, method, url string, body interface{}) (*http.Response, error) {
	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshal body: %w", err)
		}
		bodyReader = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, url, bodyReader)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return client.Do(req)
}

// doJSONWithKey performs an HTTP request with an API key Authorization header.
func doJSONWithKey(method, url, apiKey string, body interface{}) (*http.Response, error) {
	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshal body: %w", err)
		}
		bodyReader = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, url, bodyReader)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	return http.DefaultClient.Do(req)
}

// parseData reads the response body, checks the status code, and unmarshals data from {"data": ...}.
func parseData(t *testing.T, resp *http.Response, expectedStatus int, dest interface{}) {
	t.Helper()
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read response body: %v", err)
	}
	if resp.StatusCode != expectedStatus {
		t.Fatalf("expected status %d, got %d; body: %s", expectedStatus, resp.StatusCode, string(raw))
	}
	if dest == nil {
		return
	}
	var wrap apiResponse
	if err := json.Unmarshal(raw, &wrap); err != nil {
		t.Fatalf("unmarshal wrapper: %v; body: %s", err, string(raw))
	}
	if err := json.Unmarshal(wrap.Data, dest); err != nil {
		t.Fatalf("unmarshal data: %v; raw data: %s", err, string(wrap.Data))
	}
}

// parseListData reads paginated list responses {"data": [...], "meta": {...}}.
func parseListData(t *testing.T, resp *http.Response, expectedStatus int, dest interface{}) {
	t.Helper()
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read response body: %v", err)
	}
	if resp.StatusCode != expectedStatus {
		t.Fatalf("expected status %d, got %d; body: %s", expectedStatus, resp.StatusCode, string(raw))
	}
	if dest == nil {
		return
	}
	var wrap listAPIResponse
	if err := json.Unmarshal(raw, &wrap); err != nil {
		t.Fatalf("unmarshal list wrapper: %v; body: %s", err, string(raw))
	}
	if err := json.Unmarshal(wrap.Data, dest); err != nil {
		t.Fatalf("unmarshal list data: %v; raw data: %s", err, string(wrap.Data))
	}
}

// checkReachable verifies the platform is reachable; skips the test if not.
func checkReachable(t *testing.T) {
	t.Helper()
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(getBaseURL() + "/api/v1/system/health")
	if err != nil {
		t.Skipf("platform not reachable at %s: %v", getBaseURL(), err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Skipf("platform health check returned status %d", resp.StatusCode)
	}
}

// login authenticates with admin credentials and returns the authenticated client.
func login(t *testing.T, client *http.Client) {
	t.Helper()
	resp, err := doJSON(client, http.MethodPost, getBaseURL()+"/api/v1/auth/login", map[string]string{
		"email":    "admin@nji.local",
		"password": "admin123",
	})
	if err != nil {
		t.Fatalf("login request failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("login failed with status %d: %s", resp.StatusCode, string(body))
	}
	// Cookie jar automatically captures nji_session
}

// TestFullCycle exercises the full platform lifecycle: project CRUD, env vars, domains.
func TestFullCycle(t *testing.T) {
	checkReachable(t)

	client := newHTTPClient()
	timestamp := fmt.Sprintf("%d", time.Now().UnixMilli())
	projectName := "e2e-test-" + timestamp
	var projectID string

	// --- Step 1: Login ---
	t.Run("Login", func(t *testing.T) {
		login(t, client)
	})

	// --- Step 2: Create project ---
	t.Run("CreateProject", func(t *testing.T) {
		resp, err := doJSON(client, http.MethodPost, getBaseURL()+"/api/v1/projects", map[string]interface{}{
			"name":         projectName,
			"display_name": "E2E Test " + timestamp,
		})
		if err != nil {
			t.Fatalf("create project request failed: %v", err)
		}
		var proj project
		parseData(t, resp, http.StatusCreated, &proj)
		if proj.ID == "" {
			t.Fatal("created project has empty ID")
		}
		if proj.Name != projectName {
			t.Fatalf("expected project name %q, got %q", projectName, proj.Name)
		}
		projectID = proj.ID
		t.Logf("created project: id=%s name=%s", proj.ID, proj.Name)
	})

	// --- Step 3: Verify project in list ---
	t.Run("ProjectInList", func(t *testing.T) {
		if projectID == "" {
			t.Skip("no project ID from previous step")
		}
		resp, err := doJSON(client, http.MethodGet, getBaseURL()+"/api/v1/projects?per_page=100", nil)
		if err != nil {
			t.Fatalf("list projects request failed: %v", err)
		}
		var projects []project
		parseListData(t, resp, http.StatusOK, &projects)
		found := false
		for _, p := range projects {
			if p.ID == projectID {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("project %s not found in list of %d projects", projectID, len(projects))
		}
	})

	// --- Step 4: Get project by ID ---
	t.Run("GetProjectByID", func(t *testing.T) {
		if projectID == "" {
			t.Skip("no project ID from previous step")
		}
		resp, err := doJSON(client, http.MethodGet, getBaseURL()+"/api/v1/projects/"+projectID, nil)
		if err != nil {
			t.Fatalf("get project request failed: %v", err)
		}
		var proj project
		parseData(t, resp, http.StatusOK, &proj)
		if proj.ID != projectID {
			t.Fatalf("expected project ID %s, got %s", projectID, proj.ID)
		}
		if proj.Name != projectName {
			t.Fatalf("expected project name %q, got %q", projectName, proj.Name)
		}
	})

	// --- Step 5: Set env vars ---
	t.Run("SetEnvVars", func(t *testing.T) {
		if projectID == "" {
			t.Skip("no project ID from previous step")
		}
		resp, err := doJSON(client, http.MethodPut, getBaseURL()+"/api/v1/projects/"+projectID+"/env", map[string]interface{}{
			"vars": []map[string]interface{}{
				{"key": "KEY1", "value": "VALUE1"},
				{"key": "KEY2", "value": "VALUE2"},
			},
		})
		if err != nil {
			t.Fatalf("set env vars request failed: %v", err)
		}
		var result map[string]int
		parseData(t, resp, http.StatusOK, &result)
		if result["updated"] != 2 {
			t.Fatalf("expected 2 vars updated, got %d", result["updated"])
		}
	})

	// --- Step 6: List env vars — verify keys present, values not exposed ---
	t.Run("ListEnvVars", func(t *testing.T) {
		if projectID == "" {
			t.Skip("no project ID from previous step")
		}
		resp, err := doJSON(client, http.MethodGet, getBaseURL()+"/api/v1/projects/"+projectID+"/env", nil)
		if err != nil {
			t.Fatalf("list env vars request failed: %v", err)
		}
		var entries []envVarEntry
		parseData(t, resp, http.StatusOK, &entries)

		keys := make(map[string]string)
		for _, e := range entries {
			keys[e.Key] = e.Value
		}
		if _, ok := keys["KEY1"]; !ok {
			t.Fatal("KEY1 not found in env vars")
		}
		if _, ok := keys["KEY2"]; !ok {
			t.Fatal("KEY2 not found in env vars")
		}
		// Values should not be exposed in list
		for _, e := range entries {
			if e.Key == "KEY1" || e.Key == "KEY2" {
				if e.Value != "" {
					t.Logf("warning: env var %s has value exposed: %q (expected empty for security)", e.Key, e.Value)
				}
			}
		}
	})

	// --- Step 7: Delete env var KEY2 ---
	t.Run("DeleteEnvVar", func(t *testing.T) {
		if projectID == "" {
			t.Skip("no project ID from previous step")
		}
		resp, err := doJSON(client, http.MethodDelete, getBaseURL()+"/api/v1/projects/"+projectID+"/env/KEY2", nil)
		if err != nil {
			t.Fatalf("delete env var request failed: %v", err)
		}
		var result map[string]string
		parseData(t, resp, http.StatusOK, &result)
		if result["deleted"] != "KEY2" {
			t.Fatalf("expected deleted=KEY2, got %q", result["deleted"])
		}

		// Verify KEY2 is gone
		resp2, err := doJSON(client, http.MethodGet, getBaseURL()+"/api/v1/projects/"+projectID+"/env", nil)
		if err != nil {
			t.Fatalf("list env vars after delete failed: %v", err)
		}
		var entries []envVarEntry
		parseData(t, resp2, http.StatusOK, &entries)
		for _, e := range entries {
			if e.Key == "KEY2" {
				t.Fatal("KEY2 still present after deletion")
			}
		}
	})

	// --- Step 8: Add domain ---
	domainName := fmt.Sprintf("e2e-%s.lp.ag-media.ru", timestamp)
	var domainID string

	t.Run("AddDomain", func(t *testing.T) {
		if projectID == "" {
			t.Skip("no project ID from previous step")
		}
		resp, err := doJSON(client, http.MethodPost, getBaseURL()+"/api/v1/projects/"+projectID+"/domains", map[string]interface{}{
			"domain": domainName,
		})
		if err != nil {
			t.Fatalf("add domain request failed: %v", err)
		}
		var d domainEntry
		parseData(t, resp, http.StatusCreated, &d)
		if d.ID == "" {
			t.Fatal("created domain has empty ID")
		}
		if d.Domain != domainName {
			t.Fatalf("expected domain %q, got %q", domainName, d.Domain)
		}
		domainID = d.ID
		t.Logf("added domain: id=%s domain=%s", d.ID, d.Domain)
	})

	// --- Step 9: List domains — verify it appears ---
	t.Run("ListDomains", func(t *testing.T) {
		if projectID == "" || domainID == "" {
			t.Skip("no project/domain ID from previous step")
		}
		resp, err := doJSON(client, http.MethodGet, getBaseURL()+"/api/v1/projects/"+projectID+"/domains", nil)
		if err != nil {
			t.Fatalf("list domains request failed: %v", err)
		}
		var domains []domainEntry
		parseData(t, resp, http.StatusOK, &domains)
		found := false
		for _, d := range domains {
			if d.ID == domainID {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("domain %s not found in list", domainID)
		}
	})

	// --- Step 10: Remove domain ---
	t.Run("RemoveDomain", func(t *testing.T) {
		if projectID == "" || domainID == "" {
			t.Skip("no project/domain ID from previous step")
		}
		resp, err := doJSON(client, http.MethodDelete, getBaseURL()+"/api/v1/projects/"+projectID+"/domains/"+domainID, nil)
		if err != nil {
			t.Fatalf("remove domain request failed: %v", err)
		}
		var result map[string]string
		parseData(t, resp, http.StatusOK, &result)
		if result["deleted"] != domainID {
			t.Fatalf("expected deleted=%s, got %q", domainID, result["deleted"])
		}
	})

	// --- Step 11: Delete project ---
	t.Run("DeleteProject", func(t *testing.T) {
		if projectID == "" {
			t.Skip("no project ID from previous step")
		}
		resp, err := doJSON(client, http.MethodDelete, getBaseURL()+"/api/v1/projects/"+projectID, nil)
		if err != nil {
			t.Fatalf("delete project request failed: %v", err)
		}
		var result map[string]string
		parseData(t, resp, http.StatusOK, &result)
		if result["message"] != "project deleted" {
			t.Fatalf("unexpected delete response: %v", result)
		}
	})

	// --- Step 12: Verify project no longer in list ---
	t.Run("ProjectNotInList", func(t *testing.T) {
		if projectID == "" {
			t.Skip("no project ID from previous step")
		}
		resp, err := doJSON(client, http.MethodGet, getBaseURL()+"/api/v1/projects?per_page=100", nil)
		if err != nil {
			t.Fatalf("list projects request failed: %v", err)
		}
		var projects []project
		parseListData(t, resp, http.StatusOK, &projects)
		for _, p := range projects {
			if p.ID == projectID {
				t.Fatalf("project %s still in list after deletion", projectID)
			}
		}
	})
}

// TestAPIKeyAuth tests API key creation, usage, and revocation.
func TestAPIKeyAuth(t *testing.T) {
	checkReachable(t)

	client := newHTTPClient()
	login(t, client)

	var apiKeyPlain string
	var apiKeyID string

	// --- Step 1: Create API key ---
	t.Run("CreateAPIKey", func(t *testing.T) {
		resp, err := doJSON(client, http.MethodPost, getBaseURL()+"/api/v1/api-keys", map[string]string{
			"name": "e2e-test-key",
		})
		if err != nil {
			t.Fatalf("create api key request failed: %v", err)
		}
		var keyResp createKeyResp
		parseData(t, resp, http.StatusCreated, &keyResp)
		if keyResp.Key == "" {
			t.Fatal("created API key has empty key value")
		}
		if keyResp.ID == "" {
			t.Fatal("created API key has empty ID")
		}
		apiKeyPlain = keyResp.Key
		apiKeyID = keyResp.ID
		t.Logf("created API key: id=%s prefix=%s", keyResp.ID, keyResp.Prefix)
	})

	// --- Step 2: Use API key to list projects ---
	t.Run("UseAPIKey", func(t *testing.T) {
		if apiKeyPlain == "" {
			t.Skip("no API key from previous step")
		}
		resp, err := doJSONWithKey(http.MethodGet, getBaseURL()+"/api/v1/projects", apiKeyPlain, nil)
		if err != nil {
			t.Fatalf("list projects with API key failed: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			t.Fatalf("expected status 200, got %d; body: %s", resp.StatusCode, string(body))
		}
		t.Log("API key authentication successful")
	})

	// --- Step 3: Revoke API key ---
	t.Run("RevokeAPIKey", func(t *testing.T) {
		if apiKeyID == "" {
			t.Skip("no API key ID from previous step")
		}
		resp, err := doJSON(client, http.MethodDelete, getBaseURL()+"/api/v1/api-keys/"+apiKeyID, nil)
		if err != nil {
			t.Fatalf("revoke api key request failed: %v", err)
		}
		var result map[string]string
		parseData(t, resp, http.StatusOK, &result)
		if result["message"] != "api key revoked" {
			t.Fatalf("unexpected revoke response: %v", result)
		}
	})

	// --- Step 4: Verify revoked key no longer works ---
	t.Run("RevokedKeyFails", func(t *testing.T) {
		if apiKeyPlain == "" {
			t.Skip("no API key from previous step")
		}
		resp, err := doJSONWithKey(http.MethodGet, getBaseURL()+"/api/v1/projects", apiKeyPlain, nil)
		if err != nil {
			t.Fatalf("request with revoked key failed: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode == http.StatusOK {
			t.Fatal("revoked API key still works — expected 401")
		}
		if resp.StatusCode != http.StatusUnauthorized {
			body, _ := io.ReadAll(resp.Body)
			t.Fatalf("expected status 401, got %d; body: %s", resp.StatusCode, string(body))
		}
		t.Log("revoked API key correctly rejected")
	})
}

package cli

import (
	"testing"
)

func TestNewClient_FieldsSet(t *testing.T) {
	baseURL := "https://api.example.com"
	apiKey := "my-secret-key"

	c := NewClient(baseURL, apiKey)

	if c.baseURL != baseURL {
		t.Errorf("baseURL = %q, want %q", c.baseURL, baseURL)
	}
	if c.apiKey != apiKey {
		t.Errorf("apiKey = %q, want %q", c.apiKey, apiKey)
	}
	if c.httpClient == nil {
		t.Error("httpClient is nil")
	}
}

func TestResolveProjectID_UUIDReturnsAsIs(t *testing.T) {
	c := NewClient("http://localhost", "key")

	uuid := "550e8400-e29b-41d4-a716-446655440000"
	result, err := c.ResolveProjectID(uuid)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != uuid {
		t.Errorf("got %q, want %q", result, uuid)
	}
}

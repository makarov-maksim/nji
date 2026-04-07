package service

import (
	"encoding/hex"
	"regexp"
	"testing"
)

func TestGenerateSlug_Basic(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"lowercase passthrough", "myproject", "myproject"},
		{"uppercase to lowercase", "MyProject", "myproject"},
		{"spaces to hyphens", "my project name", "my-project-name"},
		{"special chars to hyphens", "my@project#name!", "my-project-name"},
		{"multiple special chars collapsed", "my!!!project", "my-project"},
		{"leading/trailing special chars trimmed", "---hello---", "hello"},
		{"mixed unicode and ascii", "Hello Мир", "hello"},
		{"dots replaced", "my.project.name", "my-project-name"},
		{"underscores replaced", "my_project_name", "my-project-name"},
		{"empty string", "", ""},
		{"only special chars", "!@#$%", ""},
		{"numbers preserved", "project123", "project123"},
		{"hyphens preserved", "my-project", "my-project"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateSlug(tt.input)
			if got != tt.expected {
				t.Errorf("generateSlug(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

func TestGenerateSlug_LongString(t *testing.T) {
	// Create a string longer than 100 characters.
	long := ""
	for i := 0; i < 120; i++ {
		long += "a"
	}
	slug := generateSlug(long)
	if len(slug) > 100 {
		t.Errorf("slug length %d exceeds max 100", len(slug))
	}
	if len(slug) != 100 {
		t.Errorf("slug length = %d, want 100", len(slug))
	}
}

func TestGenerateSlug_LongStringTrailingHyphen(t *testing.T) {
	// Build a string that, after truncation at 100, ends with a hyphen.
	// 99 'a' chars + space + 'b' = "aaa...a-b", truncated at 100 = "aaa...a-"
	input := ""
	for i := 0; i < 99; i++ {
		input += "a"
	}
	input += " b"
	slug := generateSlug(input)
	if len(slug) > 100 {
		t.Errorf("slug length %d exceeds max 100", len(slug))
	}
	// The trailing hyphen at position 100 should be trimmed.
	if slug[len(slug)-1] == '-' {
		t.Error("slug should not end with a hyphen after truncation")
	}
}

func TestGenerateWebhookSecret_Length(t *testing.T) {
	secret, err := generateWebhookSecret()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(secret) != 64 {
		t.Errorf("webhook secret length = %d, want 64 hex chars", len(secret))
	}
}

func TestGenerateWebhookSecret_ValidHex(t *testing.T) {
	secret, err := generateWebhookSecret()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	_, err = hex.DecodeString(secret)
	if err != nil {
		t.Errorf("webhook secret is not valid hex: %v", err)
	}
}

func TestGenerateWebhookSecret_Unique(t *testing.T) {
	secret1, err := generateWebhookSecret()
	if err != nil {
		t.Fatal(err)
	}
	secret2, err := generateWebhookSecret()
	if err != nil {
		t.Fatal(err)
	}
	if secret1 == secret2 {
		t.Error("two generated secrets must not be equal")
	}
}

func TestNonAlphanumericRegex(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"abc123", "abc123"},
		{"abc 123", "abc-123"},
		{"abc!!!123", "abc-123"},
		{"abc---123", "abc-123"},
		{"a.b.c", "a-b-c"},
		{"a_b_c", "a-b-c"},
	}

	re := regexp.MustCompile(`[^a-z0-9]+`)
	for _, tt := range tests {
		got := re.ReplaceAllString(tt.input, "-")
		if got != tt.expected {
			t.Errorf("regex replace(%q) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}

package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadCLIConfig_FileNotExist(t *testing.T) {
	// Point HOME to a temp directory with no config file.
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)

	cfg, err := LoadCLIConfig()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Host != "" {
		t.Errorf("expected empty Host, got %q", cfg.Host)
	}
	if cfg.APIKey != "" {
		t.Errorf("expected empty APIKey, got %q", cfg.APIKey)
	}
}

func TestSaveThenLoadCLIConfig_Roundtrip(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)

	original := &CLIConfig{
		Host:   "https://example.com",
		APIKey: "test-key-12345",
	}

	if err := SaveCLIConfig(original); err != nil {
		t.Fatalf("SaveCLIConfig failed: %v", err)
	}

	loaded, err := LoadCLIConfig()
	if err != nil {
		t.Fatalf("LoadCLIConfig failed: %v", err)
	}

	if loaded.Host != original.Host {
		t.Errorf("Host mismatch: got %q, want %q", loaded.Host, original.Host)
	}
	if loaded.APIKey != original.APIKey {
		t.Errorf("APIKey mismatch: got %q, want %q", loaded.APIKey, original.APIKey)
	}
}

func TestSaveCLIConfig_FilePermissions(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)

	cfg := &CLIConfig{
		Host:   "https://example.com",
		APIKey: "secret",
	}

	if err := SaveCLIConfig(cfg); err != nil {
		t.Fatalf("SaveCLIConfig failed: %v", err)
	}

	configFile := filepath.Join(tmp, ".nji", "config.json")
	info, err := os.Stat(configFile)
	if err != nil {
		t.Fatalf("stat config file: %v", err)
	}

	perm := info.Mode().Perm()
	if perm != 0600 {
		t.Errorf("expected file permissions 0600, got %04o", perm)
	}
}

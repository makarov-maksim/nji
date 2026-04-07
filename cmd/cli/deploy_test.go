package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

func TestShouldIgnore(t *testing.T) {
	tests := []struct {
		name     string
		relPath  string
		patterns []string
		want     bool
	}{
		{
			name:     "node_modules exact match",
			relPath:  "node_modules",
			patterns: []string{"node_modules"},
			want:     true,
		},
		{
			name:     "node_modules nested match",
			relPath:  "foo/node_modules",
			patterns: []string{"node_modules"},
			want:     true,
		},
		{
			name:     "dot git match",
			relPath:  ".git",
			patterns: []string{".git"},
			want:     true,
		},
		{
			name:     "wildcard log match",
			relPath:  "app.log",
			patterns: []string{"*.log"},
			want:     true,
		},
		{
			name:     "no match for unrelated file",
			relPath:  "src/index.js",
			patterns: []string{"node_modules", ".git", "*.log"},
			want:     false,
		},
		{
			name:     "pattern with trailing slash",
			relPath:  "dist",
			patterns: []string{"dist/"},
			want:     true,
		},
		{
			name:     "deeply nested node_modules",
			relPath:  "packages/app/node_modules/lodash/index.js",
			patterns: []string{"node_modules"},
			want:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := shouldIgnore(tt.relPath, tt.patterns)
			if got != tt.want {
				t.Errorf("shouldIgnore(%q, %v) = %v, want %v", tt.relPath, tt.patterns, got, tt.want)
			}
		})
	}
}

func TestLoadIgnorePatterns(t *testing.T) {
	tmp := t.TempDir()

	gitignore := "build\n# comment\n\n*.tmp\n"
	if err := os.WriteFile(filepath.Join(tmp, ".gitignore"), []byte(gitignore), 0644); err != nil {
		t.Fatalf("writing .gitignore: %v", err)
	}

	patterns := loadIgnorePatterns(tmp)

	// Should contain patterns from .gitignore.
	found := map[string]bool{}
	for _, p := range patterns {
		found[p] = true
	}

	if !found["build"] {
		t.Error("expected 'build' pattern from .gitignore")
	}
	if !found["*.tmp"] {
		t.Error("expected '*.tmp' pattern from .gitignore")
	}

	// Should also contain the built-in defaults.
	for _, def := range []string{".git", ".nji", "node_modules", ".next"} {
		if !found[def] {
			t.Errorf("expected built-in pattern %q", def)
		}
	}

	// Comments and blank lines should NOT be present.
	if found["# comment"] {
		t.Error("comment line should not be in patterns")
	}
	if found[""] {
		t.Error("blank line should not be in patterns")
	}
}

func TestCreateTarGz(t *testing.T) {
	// Create a temp source directory with some files.
	srcDir := t.TempDir()

	// Create files and a subdirectory.
	files := map[string]string{
		"hello.txt":        "hello world",
		"sub/nested.txt":   "nested content",
		"keep.js":          "console.log('keep')",
		"node_modules/x.js": "should be ignored",
	}
	for relPath, content := range files {
		full := filepath.Join(srcDir, relPath)
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(full, []byte(content), 0644); err != nil {
			t.Fatalf("write file: %v", err)
		}
	}

	// Create the archive.
	var buf bytes.Buffer
	patterns := []string{"node_modules"}
	if err := createTarGz(&buf, srcDir, patterns); err != nil {
		t.Fatalf("createTarGz failed: %v", err)
	}

	// Extract and verify.
	gr, err := gzip.NewReader(&buf)
	if err != nil {
		t.Fatalf("gzip reader: %v", err)
	}
	defer gr.Close()

	tr := tar.NewReader(gr)
	extracted := map[string]string{}
	var names []string

	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("tar next: %v", err)
		}

		names = append(names, hdr.Name)

		if !hdr.FileInfo().IsDir() {
			data, err := io.ReadAll(tr)
			if err != nil {
				t.Fatalf("reading %s: %v", hdr.Name, err)
			}
			extracted[hdr.Name] = string(data)
		}
	}

	// Verify expected files are present.
	for _, want := range []string{"hello.txt", "keep.js", "sub/nested.txt"} {
		content, ok := extracted[want]
		if !ok {
			t.Errorf("expected %q in archive, got entries: %v", want, names)
			continue
		}
		if content != files[want] {
			t.Errorf("%s content = %q, want %q", want, content, files[want])
		}
	}

	// Verify ignored files are absent.
	sort.Strings(names)
	for _, name := range names {
		if name == "node_modules" || filepath.Dir(name) == "node_modules" {
			t.Errorf("node_modules entry %q should have been ignored", name)
		}
	}
}

package service

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"text/template"

	"lp.ag-media.ru/internal/domain"
)

// ---------------------------------------------------------------------------
// isValidSource
// ---------------------------------------------------------------------------

func TestIsValidSource(t *testing.T) {
	valid := []string{
		domain.DeploySourceGit,
		domain.DeploySourceArchive,
		domain.DeploySourceCLI,
		domain.DeploySourceImage,
	}
	for _, src := range valid {
		if !isValidSource(src) {
			t.Errorf("expected %q to be a valid source", src)
		}
	}

	invalid := []string{"", "ftp", "manual", "docker", "GIT", "Archive"}
	for _, src := range invalid {
		if isValidSource(src) {
			t.Errorf("expected %q to be an invalid source", src)
		}
	}
}

// ---------------------------------------------------------------------------
// extractTarGz
// ---------------------------------------------------------------------------

// createTarGz builds an in-memory tar.gz archive containing the supplied
// file entries (path -> content) and writes it to a temporary file.
func createTarGz(t *testing.T, files map[string]string) string {
	t.Helper()

	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gw)

	for name, content := range files {
		hdr := &tar.Header{
			Name: name,
			Mode: 0o644,
			Size: int64(len(content)),
		}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatalf("tar write header %s: %v", name, err)
		}
		if _, err := tw.Write([]byte(content)); err != nil {
			t.Fatalf("tar write body %s: %v", name, err)
		}
	}

	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gw.Close(); err != nil {
		t.Fatal(err)
	}

	archivePath := filepath.Join(t.TempDir(), "test.tar.gz")
	if err := os.WriteFile(archivePath, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return archivePath
}

func TestExtractTarGz(t *testing.T) {
	files := map[string]string{
		"package.json":    `{"name":"app"}`,
		"src/index.js":    `console.log("hello")`,
		"src/utils/log.js": `module.exports = {}`,
	}

	archivePath := createTarGz(t, files)
	destDir := t.TempDir()

	if err := extractTarGz(archivePath, destDir); err != nil {
		t.Fatalf("extractTarGz: %v", err)
	}

	for name, expectedContent := range files {
		target := filepath.Join(destDir, name)
		data, err := os.ReadFile(target)
		if err != nil {
			t.Fatalf("expected file %s to exist: %v", name, err)
		}
		if string(data) != expectedContent {
			t.Errorf("file %s: expected %q, got %q", name, expectedContent, string(data))
		}
	}
}

func TestExtractTarGz_PathTraversal(t *testing.T) {
	// Create a tar.gz with a path-traversal entry.
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gw)

	hdr := &tar.Header{
		Name: "../../../etc/passwd",
		Mode: 0o644,
		Size: 4,
	}
	if err := tw.WriteHeader(hdr); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write([]byte("evil")); err != nil {
		t.Fatal(err)
	}
	tw.Close()
	gw.Close()

	archivePath := filepath.Join(t.TempDir(), "evil.tar.gz")
	if err := os.WriteFile(archivePath, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}

	destDir := t.TempDir()
	if err := extractTarGz(archivePath, destDir); err != nil {
		t.Fatalf("extractTarGz should not error on traversal entries (it skips them): %v", err)
	}

	// The traversal file must NOT have been written outside destDir.
	traversalTarget := filepath.Join(destDir, "..", "..", "..", "etc", "passwd")
	if _, err := os.Stat(traversalTarget); err == nil {
		t.Fatal("path-traversal file should not be extracted")
	}
}

func TestExtractTarGz_InvalidPath(t *testing.T) {
	err := extractTarGz("/nonexistent/archive.tar.gz", t.TempDir())
	if err == nil {
		t.Fatal("expected error for nonexistent archive")
	}
}

// ---------------------------------------------------------------------------
// extractZip
// ---------------------------------------------------------------------------

// createZipArchive builds an in-memory zip archive and writes it to a temp file.
func createZipArchive(t *testing.T, files map[string]string) string {
	t.Helper()

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	for name, content := range files {
		fw, err := zw.Create(name)
		if err != nil {
			t.Fatalf("zip create %s: %v", name, err)
		}
		if _, err := fw.Write([]byte(content)); err != nil {
			t.Fatalf("zip write %s: %v", name, err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}

	archivePath := filepath.Join(t.TempDir(), "test.zip")
	if err := os.WriteFile(archivePath, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return archivePath
}

func TestExtractZip(t *testing.T) {
	files := map[string]string{
		"package.json":     `{"name":"myapp"}`,
		"pages/index.tsx":  `export default function Home() {}`,
		"lib/utils.ts":     `export const add = (a: number, b: number) => a + b`,
	}

	archivePath := createZipArchive(t, files)
	destDir := t.TempDir()

	if err := extractZip(archivePath, destDir); err != nil {
		t.Fatalf("extractZip: %v", err)
	}

	for name, expectedContent := range files {
		target := filepath.Join(destDir, name)
		data, err := os.ReadFile(target)
		if err != nil {
			t.Fatalf("expected file %s to exist: %v", name, err)
		}
		if string(data) != expectedContent {
			t.Errorf("file %s: expected %q, got %q", name, expectedContent, string(data))
		}
	}
}

func TestExtractZip_EmptyArchive(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}

	archivePath := filepath.Join(t.TempDir(), "empty.zip")
	if err := os.WriteFile(archivePath, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}

	destDir := t.TempDir()
	if err := extractZip(archivePath, destDir); err != nil {
		t.Fatalf("extractZip on empty archive should succeed: %v", err)
	}
}

func TestExtractZip_InvalidPath(t *testing.T) {
	err := extractZip("/nonexistent/archive.zip", t.TempDir())
	if err == nil {
		t.Fatal("expected error for nonexistent archive")
	}
}

// ---------------------------------------------------------------------------
// extractArchive (dispatch)
// ---------------------------------------------------------------------------

func TestExtractArchive_DispatchTarGz(t *testing.T) {
	files := map[string]string{"hello.txt": "world"}
	archivePath := createTarGz(t, files)

	// Rename to .tgz to exercise that suffix branch.
	tgzPath := filepath.Join(t.TempDir(), "test.tgz")
	data, _ := os.ReadFile(archivePath)
	if err := os.WriteFile(tgzPath, data, 0o644); err != nil {
		t.Fatal(err)
	}

	destDir := t.TempDir()
	if err := extractArchive(tgzPath, destDir); err != nil {
		t.Fatalf("extractArchive .tgz: %v", err)
	}
	if _, err := os.Stat(filepath.Join(destDir, "hello.txt")); err != nil {
		t.Fatal("file not extracted via .tgz dispatch")
	}
}

func TestExtractArchive_DispatchZip(t *testing.T) {
	files := map[string]string{"hello.txt": "zip-world"}
	archivePath := createZipArchive(t, files)

	destDir := t.TempDir()
	if err := extractArchive(archivePath, destDir); err != nil {
		t.Fatalf("extractArchive .zip: %v", err)
	}
	if _, err := os.Stat(filepath.Join(destDir, "hello.txt")); err != nil {
		t.Fatal("file not extracted via .zip dispatch")
	}
}

func TestExtractArchive_DefaultToTarGz(t *testing.T) {
	// An archive with no recognized extension should default to tar.gz extraction.
	files := map[string]string{"default.txt": "contents"}
	archivePath := createTarGz(t, files)

	// Rename to something without a tar.gz/zip extension.
	noExtPath := filepath.Join(t.TempDir(), "archive.bin")
	data, _ := os.ReadFile(archivePath)
	if err := os.WriteFile(noExtPath, data, 0o644); err != nil {
		t.Fatal(err)
	}

	destDir := t.TempDir()
	if err := extractArchive(noExtPath, destDir); err != nil {
		t.Fatalf("extractArchive default: %v", err)
	}
	if _, err := os.Stat(filepath.Join(destDir, "default.txt")); err != nil {
		t.Fatal("file not extracted via default tar.gz dispatch")
	}
}

// ---------------------------------------------------------------------------
// renderDockerfile — template rendering logic
// ---------------------------------------------------------------------------

// Since renderDockerfile reads from /app/templates/nextjs.Dockerfile, we test
// the template rendering logic directly by creating a temporary template file
// and using the same template data structure the real function uses.

func TestRenderDockerfile_TemplateOutput(t *testing.T) {
	// Create a temporary template that mirrors the real one.
	tmplContent := `FROM node:{{.NodeVersion}}-alpine AS deps
RUN {{.BuildCommand}}
EXPOSE {{.Port}}
{{range .BuildEnvArgs}}ENV {{.Key}}={{.Value}}
{{end}}`

	tmplDir := t.TempDir()
	tmplPath := filepath.Join(tmplDir, "nextjs.Dockerfile")
	if err := os.WriteFile(tmplPath, []byte(tmplContent), 0o644); err != nil {
		t.Fatal(err)
	}

	tmpl, err := template.New("Dockerfile").Parse(tmplContent)
	if err != nil {
		t.Fatalf("parse template: %v", err)
	}

	data := struct {
		NodeVersion  string
		BuildCommand string
		Port         int
		BuildEnvArgs []domain.EnvVarEntry
	}{
		NodeVersion:  "20",
		BuildCommand: "npm run build",
		Port:         3000,
		BuildEnvArgs: []domain.EnvVarEntry{
			{Key: "NEXT_PUBLIC_API", Value: "https://api.example.com"},
			{Key: "NODE_ENV", Value: "production"},
		},
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		t.Fatalf("execute template: %v", err)
	}

	output := buf.String()

	checks := []struct {
		label    string
		contains string
	}{
		{"NodeVersion", "node:20-alpine"},
		{"BuildCommand", "npm run build"},
		{"Port", "EXPOSE 3000"},
		{"BuildEnvArg1", "ENV NEXT_PUBLIC_API=https://api.example.com"},
		{"BuildEnvArg2", "ENV NODE_ENV=production"},
	}

	for _, c := range checks {
		if !strings.Contains(output, c.contains) {
			t.Errorf("%s: expected output to contain %q\nGot:\n%s", c.label, c.contains, output)
		}
	}
}

func TestRenderDockerfile_NoBuildArgs(t *testing.T) {
	tmplContent := `FROM node:{{.NodeVersion}}-alpine
{{range .BuildEnvArgs}}ENV {{.Key}}={{.Value}}
{{end}}EXPOSE {{.Port}}`

	tmpl, err := template.New("Dockerfile").Parse(tmplContent)
	if err != nil {
		t.Fatalf("parse template: %v", err)
	}

	data := struct {
		NodeVersion  string
		BuildCommand string
		Port         int
		BuildEnvArgs []domain.EnvVarEntry
	}{
		NodeVersion:  "18",
		BuildCommand: "yarn build",
		Port:         8080,
		BuildEnvArgs: nil,
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		t.Fatalf("execute template: %v", err)
	}

	output := buf.String()

	if strings.Contains(output, "ENV ") {
		t.Errorf("expected no ENV lines when BuildEnvArgs is nil, got:\n%s", output)
	}
	if !strings.Contains(output, "node:18-alpine") {
		t.Error("expected node:18-alpine in output")
	}
	if !strings.Contains(output, "EXPOSE 8080") {
		t.Error("expected EXPOSE 8080 in output")
	}
}

func TestRenderDockerfile_RealFunction(t *testing.T) {
	// Test the actual renderDockerfile function by setting up a temp template
	// at the path it expects. We patch via a symlink or by creating the dir.
	// Since renderDockerfile hardcodes /app/templates/nextjs.Dockerfile which
	// is not available in test environment, we verify it returns an error
	// when the template file does not exist.
	outputPath := filepath.Join(t.TempDir(), "Dockerfile")
	project := &domain.Project{
		NodeVersion:  "20",
		BuildCommand: "npm run build",
		Port:         3000,
	}

	err := renderDockerfile(outputPath, project, nil)
	if err == nil {
		t.Fatal("expected error when template file does not exist at /app/templates/nextjs.Dockerfile")
	}
	if !strings.Contains(err.Error(), "read dockerfile template") {
		t.Errorf("unexpected error message: %v", err)
	}
}

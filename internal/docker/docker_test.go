//go:build integration

package docker

import (
	"context"
	"crypto/rand"
	"fmt"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/go-connections/nat"
)

// randomSuffix returns a short random hex string for unique naming.
func randomSuffix() string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%x", b)
}

// newTestClient creates a Client and skips the test if Docker is not available.
func newTestClient(t *testing.T) *Client {
	t.Helper()
	c, err := NewClient()
	if err != nil {
		t.Skipf("Docker daemon not available: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := c.Ping(ctx); err != nil {
		c.Close()
		t.Skipf("Docker daemon not available: %v", err)
	}
	return c
}

// ensureAlpine pulls alpine:latest if it is not already present.
func ensureAlpine(t *testing.T, c *Client) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	reader, err := c.cli.ImagePull(ctx, "alpine:latest", image.PullOptions{})
	if err != nil {
		t.Fatalf("pull alpine:latest: %v", err)
	}
	defer reader.Close()
	_, _ = io.Copy(io.Discard, reader)
}

// createTestContainer creates and starts an alpine container with the given
// command. It uses the underlying Docker client directly so we can specify Cmd.
// ReadonlyRootfs is set to false for test containers (alpine commands like
// "echo" and "sleep" don't need the Next.js tmpfs layout).
func createTestContainer(t *testing.T, c *Client, name string, cmd []string, labels map[string]string) string {
	t.Helper()
	ctx := context.Background()

	if labels == nil {
		labels = map[string]string{"nji-test": "true"}
	}

	exposedPort := nat.Port("8080/tcp")
	containerCfg := &container.Config{
		Image:  "alpine:latest",
		Cmd:    cmd,
		Labels: labels,
		ExposedPorts: nat.PortSet{
			exposedPort: struct{}{},
		},
	}

	pidsLimit := int64(256)
	hostCfg := &container.HostConfig{
		Resources: container.Resources{
			NanoCPUs:  int64(0.5 * 1e9),
			Memory:    67108864, // 64 MB
			PidsLimit: &pidsLimit,
		},
	}

	resp, err := c.cli.ContainerCreate(ctx, containerCfg, hostCfg, nil, nil, name)
	if err != nil {
		t.Fatalf("create container %s: %v", name, err)
	}

	if err := c.cli.ContainerStart(ctx, resp.ID, container.StartOptions{}); err != nil {
		_ = c.cli.ContainerRemove(ctx, resp.ID, container.RemoveOptions{Force: true})
		t.Fatalf("start container %s: %v", name, err)
	}

	return resp.ID
}

// ---------------------------------------------------------------------------
// Client tests
// ---------------------------------------------------------------------------

func TestNewClient(t *testing.T) {
	c := newTestClient(t)
	defer c.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := c.Ping(ctx); err != nil {
		t.Fatalf("Ping failed after NewClient: %v", err)
	}
}

func TestPing(t *testing.T) {
	c := newTestClient(t)
	defer c.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := c.Ping(ctx); err != nil {
		t.Fatalf("Ping returned error: %v", err)
	}
}

// ---------------------------------------------------------------------------
// Network tests
// ---------------------------------------------------------------------------

func TestEnsureNetwork(t *testing.T) {
	c := newTestClient(t)
	defer c.Close()

	netName := "nji-test-net-" + randomSuffix()
	ctx := context.Background()

	if err := c.EnsureNetwork(ctx, netName); err != nil {
		t.Fatalf("EnsureNetwork: %v", err)
	}
	defer func() {
		_ = c.RemoveNetwork(ctx, netName)
	}()

	// Verify it exists by calling EnsureNetwork again (no-op expected).
	if err := c.EnsureNetwork(ctx, netName); err != nil {
		t.Fatalf("EnsureNetwork (verify existence): %v", err)
	}
}

func TestEnsureNetwork_Idempotent(t *testing.T) {
	c := newTestClient(t)
	defer c.Close()

	netName := "nji-test-net-" + randomSuffix()
	ctx := context.Background()

	if err := c.EnsureNetwork(ctx, netName); err != nil {
		t.Fatalf("EnsureNetwork first call: %v", err)
	}
	defer func() {
		_ = c.RemoveNetwork(ctx, netName)
	}()

	if err := c.EnsureNetwork(ctx, netName); err != nil {
		t.Fatalf("EnsureNetwork second call should not error: %v", err)
	}
}

func TestRemoveNetwork(t *testing.T) {
	c := newTestClient(t)
	defer c.Close()

	netName := "nji-test-net-" + randomSuffix()
	ctx := context.Background()

	if err := c.EnsureNetwork(ctx, netName); err != nil {
		t.Fatalf("EnsureNetwork: %v", err)
	}

	if err := c.RemoveNetwork(ctx, netName); err != nil {
		t.Fatalf("RemoveNetwork: %v", err)
	}

	// Removing again should fail because the network no longer exists.
	err := c.RemoveNetwork(ctx, netName)
	if err == nil {
		t.Fatal("expected error when removing non-existent network, got nil")
	}
}

// ---------------------------------------------------------------------------
// Container tests
// ---------------------------------------------------------------------------

func TestCreateAndStart(t *testing.T) {
	c := newTestClient(t)
	defer c.Close()
	ensureAlpine(t, c)

	ctx := context.Background()
	name := "nji-test-" + randomSuffix()
	id := createTestContainer(t, c, name, []string{"sleep", "30"}, nil)
	defer func() {
		_ = c.Stop(ctx, id, 2)
		_ = c.Remove(ctx, id)
	}()

	status, err := c.InspectStatus(ctx, id)
	if err != nil {
		t.Fatalf("InspectStatus: %v", err)
	}
	if status != "running" {
		t.Fatalf("expected status 'running', got %q", status)
	}
}

func TestContainerConfig(t *testing.T) {
	c := newTestClient(t)
	defer c.Close()
	ensureAlpine(t, c)

	ctx := context.Background()
	name := "nji-test-" + randomSuffix()
	id := createTestContainer(t, c, name, []string{"sleep", "30"}, nil)
	defer func() {
		_ = c.Stop(ctx, id, 2)
		_ = c.Remove(ctx, id)
	}()

	// Inspect the container to verify resource limits.
	info, err := c.cli.ContainerInspect(ctx, id)
	if err != nil {
		t.Fatalf("ContainerInspect: %v", err)
	}

	expectedCPU := int64(0.5 * 1e9)
	if info.HostConfig.NanoCPUs != expectedCPU {
		t.Errorf("NanoCPUs: got %d, want %d", info.HostConfig.NanoCPUs, expectedCPU)
	}

	expectedMem := int64(67108864)
	if info.HostConfig.Memory != expectedMem {
		t.Errorf("Memory: got %d, want %d", info.HostConfig.Memory, expectedMem)
	}
}

func TestStopAndRemove(t *testing.T) {
	c := newTestClient(t)
	defer c.Close()
	ensureAlpine(t, c)

	ctx := context.Background()
	name := "nji-test-" + randomSuffix()
	id := createTestContainer(t, c, name, []string{"sleep", "30"}, nil)

	// Stop the container.
	if err := c.Stop(ctx, id, 2); err != nil {
		t.Fatalf("Stop: %v", err)
	}

	status, err := c.InspectStatus(ctx, id)
	if err != nil {
		t.Fatalf("InspectStatus after stop: %v", err)
	}
	if status != "exited" {
		t.Fatalf("expected status 'exited' after stop, got %q", status)
	}

	// Remove the container.
	if err := c.Remove(ctx, id); err != nil {
		t.Fatalf("Remove: %v", err)
	}

	// Verify the container is gone.
	_, err = c.InspectStatus(ctx, id)
	if err == nil {
		t.Fatal("expected error inspecting removed container, got nil")
	}
}

func TestRename(t *testing.T) {
	c := newTestClient(t)
	defer c.Close()
	ensureAlpine(t, c)

	ctx := context.Background()
	name := "nji-test-" + randomSuffix()
	id := createTestContainer(t, c, name, []string{"sleep", "30"}, nil)
	defer func() {
		_ = c.Stop(ctx, id, 2)
		_ = c.Remove(ctx, id)
	}()

	newName := "nji-test-renamed-" + randomSuffix()
	if err := c.Rename(ctx, id, newName); err != nil {
		t.Fatalf("Rename: %v", err)
	}

	// Verify the new name by inspecting the container.
	info, err := c.cli.ContainerInspect(ctx, id)
	if err != nil {
		t.Fatalf("ContainerInspect after rename: %v", err)
	}
	// Docker prepends "/" to container names.
	if info.Name != "/"+newName {
		t.Fatalf("expected name '/%s', got %q", newName, info.Name)
	}
}

func TestLogs(t *testing.T) {
	c := newTestClient(t)
	defer c.Close()
	ensureAlpine(t, c)

	ctx := context.Background()
	name := "nji-test-" + randomSuffix()
	id := createTestContainer(t, c, name, []string{"echo", "hello"}, nil)
	defer func() {
		_ = c.Remove(ctx, id)
	}()

	// Give the container a moment to finish executing.
	time.Sleep(2 * time.Second)

	reader, err := c.Logs(ctx, id, false, "all")
	if err != nil {
		t.Fatalf("Logs: %v", err)
	}
	defer reader.Close()

	data, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("read logs: %v", err)
	}

	if !strings.Contains(string(data), "hello") {
		t.Fatalf("expected logs to contain 'hello', got %q", string(data))
	}
}

func TestStats(t *testing.T) {
	c := newTestClient(t)
	defer c.Close()
	ensureAlpine(t, c)

	ctx := context.Background()
	name := "nji-test-" + randomSuffix()
	id := createTestContainer(t, c, name, []string{"sleep", "30"}, nil)
	defer func() {
		_ = c.Stop(ctx, id, 2)
		_ = c.Remove(ctx, id)
	}()

	// Give the container a moment to produce stats.
	time.Sleep(1 * time.Second)

	stats, err := c.Stats(ctx, id)
	if err != nil {
		t.Fatalf("Stats: %v", err)
	}
	if stats == nil {
		t.Fatal("Stats returned nil")
	}
	if stats.MemoryLimit <= 0 {
		t.Fatalf("expected MemoryLimit > 0, got %d", stats.MemoryLimit)
	}
}

func TestInspectStatus(t *testing.T) {
	c := newTestClient(t)
	defer c.Close()
	ensureAlpine(t, c)

	ctx := context.Background()
	name := "nji-test-" + randomSuffix()
	id := createTestContainer(t, c, name, []string{"sleep", "30"}, nil)
	defer func() {
		_ = c.Stop(ctx, id, 2)
		_ = c.Remove(ctx, id)
	}()

	// Check status is "running".
	status, err := c.InspectStatus(ctx, id)
	if err != nil {
		t.Fatalf("InspectStatus: %v", err)
	}
	if status != "running" {
		t.Fatalf("expected 'running', got %q", status)
	}

	// Stop the container and verify status changes.
	if err := c.Stop(ctx, id, 2); err != nil {
		t.Fatalf("Stop: %v", err)
	}

	status, err = c.InspectStatus(ctx, id)
	if err != nil {
		t.Fatalf("InspectStatus after stop: %v", err)
	}
	if status != "exited" {
		t.Fatalf("expected 'exited' after stop, got %q", status)
	}
}

func TestListByLabel(t *testing.T) {
	c := newTestClient(t)
	defer c.Close()
	ensureAlpine(t, c)

	ctx := context.Background()
	name := "nji-test-" + randomSuffix()
	labelKey := "nji-test-label"
	labelValue := "val-" + randomSuffix()

	labels := map[string]string{
		labelKey: labelValue,
	}
	id := createTestContainer(t, c, name, []string{"sleep", "30"}, labels)
	defer func() {
		_ = c.Stop(ctx, id, 2)
		_ = c.Remove(ctx, id)
	}()

	containers, err := c.ListByLabel(ctx, labelKey, labelValue)
	if err != nil {
		t.Fatalf("ListByLabel: %v", err)
	}

	if len(containers) == 0 {
		t.Fatal("ListByLabel returned no containers, expected at least 1")
	}

	found := false
	for _, ctr := range containers {
		if ctr.ID == id {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("container %s not found in ListByLabel results", id)
	}
}

package docker

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strconv"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/api/types/network"
	"github.com/docker/go-connections/nat"
)

// ContainerConfig holds the configuration for creating a container.
type ContainerConfig struct {
	Name        string
	Image       string
	Port        int
	Env         []string // KEY=VALUE pairs
	Labels      map[string]string
	CPULimit    float64
	MemoryLimit int64
	NetworkName string
}

// ContainerStats holds runtime resource usage statistics for a container.
type ContainerStats struct {
	CPUPercent  float64
	MemoryUsage int64
	MemoryLimit int64
	NetworkRx   int64
	NetworkTx   int64
}

// CreateAndStart creates a container with the given configuration and starts it.
// It returns the container ID.
func (c *Client) CreateAndStart(ctx context.Context, cfg ContainerConfig) (string, error) {
	portStr := strconv.Itoa(cfg.Port)
	exposedPort := nat.Port(portStr + "/tcp")

	containerCfg := &container.Config{
		Image:  cfg.Image,
		Env:    cfg.Env,
		Labels: cfg.Labels,
		ExposedPorts: nat.PortSet{
			exposedPort: struct{}{},
		},
	}

	pidsLimit := int64(256)

	hostCfg := &container.HostConfig{
		// No PortBindings — Traefik routes traffic via Docker network
		RestartPolicy: container.RestartPolicy{
			Name:              container.RestartPolicyOnFailure,
			MaximumRetryCount: 5,
		},
		Resources: container.Resources{
			NanoCPUs: int64(cfg.CPULimit * 1e9),
			Memory:   cfg.MemoryLimit,
			PidsLimit: &pidsLimit,
		},
		SecurityOpt:    []string{"no-new-privileges"},
		ReadonlyRootfs: true,
		Tmpfs: map[string]string{
			"/tmp":              "rw,noexec,nosuid,size=65536k",
			"/app/.next/cache":  "rw,noexec,nosuid,size=131072k",
		},
	}

	networkCfg := &network.NetworkingConfig{}
	if cfg.NetworkName != "" {
		networkCfg.EndpointsConfig = map[string]*network.EndpointSettings{
			cfg.NetworkName: {},
		}
	}

	resp, err := c.cli.ContainerCreate(ctx, containerCfg, hostCfg, networkCfg, nil, cfg.Name)
	if err != nil {
		return "", fmt.Errorf("create container: %w", err)
	}

	if err := c.cli.ContainerStart(ctx, resp.ID, container.StartOptions{}); err != nil {
		// Attempt cleanup on start failure.
		_ = c.cli.ContainerRemove(ctx, resp.ID, container.RemoveOptions{Force: true})
		return "", fmt.Errorf("start container: %w", err)
	}

	return resp.ID, nil
}

// Stop gracefully stops a container with the given timeout in seconds.
func (c *Client) Stop(ctx context.Context, containerID string, timeout int) error {
	stopOpts := container.StopOptions{
		Timeout: &timeout,
	}
	if err := c.cli.ContainerStop(ctx, containerID, stopOpts); err != nil {
		return fmt.Errorf("stop container %s: %w", containerID, err)
	}
	return nil
}

// Remove force-removes a container.
func (c *Client) Remove(ctx context.Context, containerID string) error {
	if err := c.cli.ContainerRemove(ctx, containerID, container.RemoveOptions{Force: true}); err != nil {
		return fmt.Errorf("remove container %s: %w", containerID, err)
	}
	return nil
}

// Rename renames a container.
func (c *Client) Rename(ctx context.Context, containerID, newName string) error {
	if err := c.cli.ContainerRename(ctx, containerID, newName); err != nil {
		return fmt.Errorf("rename container %s to %s: %w", containerID, newName, err)
	}
	return nil
}

// Logs returns a log stream for the given container.
// If follow is true, the stream will continue to emit new log entries.
// The tail parameter specifies how many lines from the end to return (e.g. "100", "all").
func (c *Client) Logs(ctx context.Context, containerID string, follow bool, tail string) (io.ReadCloser, error) {
	opts := container.LogsOptions{
		ShowStdout: true,
		ShowStderr: true,
		Follow:     follow,
		Tail:       tail,
	}
	reader, err := c.cli.ContainerLogs(ctx, containerID, opts)
	if err != nil {
		return nil, fmt.Errorf("container logs %s: %w", containerID, err)
	}
	return reader, nil
}

// Stats returns current resource usage statistics for a container.
func (c *Client) Stats(ctx context.Context, containerID string) (*ContainerStats, error) {
	resp, err := c.cli.ContainerStats(ctx, containerID, false)
	if err != nil {
		return nil, fmt.Errorf("container stats %s: %w", containerID, err)
	}
	defer resp.Body.Close()

	var statsResp container.StatsResponse
	if err := json.NewDecoder(resp.Body).Decode(&statsResp); err != nil {
		return nil, fmt.Errorf("decode stats %s: %w", containerID, err)
	}

	cpuPercent := calculateCPUPercent(&statsResp)

	var netRx, netTx int64
	for _, v := range statsResp.Networks {
		netRx += int64(v.RxBytes)
		netTx += int64(v.TxBytes)
	}

	return &ContainerStats{
		CPUPercent:  cpuPercent,
		MemoryUsage: int64(statsResp.MemoryStats.Usage),
		MemoryLimit: int64(statsResp.MemoryStats.Limit),
		NetworkRx:   netRx,
		NetworkTx:   netTx,
	}, nil
}

// calculateCPUPercent computes CPU usage percentage from a stats response.
func calculateCPUPercent(stats *container.StatsResponse) float64 {
	cpuDelta := float64(stats.CPUStats.CPUUsage.TotalUsage) - float64(stats.PreCPUStats.CPUUsage.TotalUsage)
	systemDelta := float64(stats.CPUStats.SystemUsage) - float64(stats.PreCPUStats.SystemUsage)

	if systemDelta > 0 && cpuDelta >= 0 {
		onlineCPUs := float64(stats.CPUStats.OnlineCPUs)
		if onlineCPUs == 0 {
			onlineCPUs = 1
		}
		return (cpuDelta / systemDelta) * onlineCPUs * 100.0
	}
	return 0
}

// InspectStatus returns the current state of a container (e.g. "running", "exited").
func (c *Client) InspectStatus(ctx context.Context, containerID string) (string, error) {
	info, err := c.cli.ContainerInspect(ctx, containerID)
	if err != nil {
		return "", fmt.Errorf("inspect container %s: %w", containerID, err)
	}
	if info.State == nil {
		return "", fmt.Errorf("container %s: state is nil", containerID)
	}
	return string(info.State.Status), nil
}

// ListByLabel returns containers matching a specific label key-value pair.
func (c *Client) ListByLabel(ctx context.Context, labelKey, labelValue string) ([]container.Summary, error) {
	label := labelKey + "=" + labelValue
	listed, err := c.cli.ContainerList(ctx, container.ListOptions{
		All:     true,
		Filters: filters.NewArgs(filters.Arg("label", label)),
	})
	if err != nil {
		return nil, fmt.Errorf("list containers by label %s: %w", label, err)
	}
	return listed, nil
}

// RemoveImage removes a Docker image by ID or reference.
func (c *Client) RemoveImage(ctx context.Context, imageID string) error {
	_, err := c.cli.ImageRemove(ctx, imageID, image.RemoveOptions{Force: true, PruneChildren: true})
	if err != nil {
		return fmt.Errorf("remove image %s: %w", imageID, err)
	}
	return nil
}

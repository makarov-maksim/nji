package docker

import (
	"context"
	"fmt"

	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/api/types/network"
)

// EnsureNetwork creates a Docker network with the given name if it does not
// already exist. The network uses the bridge driver.
func (c *Client) EnsureNetwork(ctx context.Context, name string) error {
	listed, err := c.cli.NetworkList(ctx, network.ListOptions{
		Filters: filters.NewArgs(filters.Arg("name", name)),
	})
	if err != nil {
		return fmt.Errorf("list networks: %w", err)
	}

	for _, n := range listed {
		if n.Name == name {
			return nil
		}
	}

	_, err = c.cli.NetworkCreate(ctx, name, network.CreateOptions{
		Driver: "bridge",
	})
	if err != nil {
		return fmt.Errorf("create network %s: %w", name, err)
	}
	return nil
}

// RemoveNetwork removes a Docker network by name.
func (c *Client) RemoveNetwork(ctx context.Context, name string) error {
	if err := c.cli.NetworkRemove(ctx, name); err != nil {
		return fmt.Errorf("remove network %s: %w", name, err)
	}
	return nil
}

// ConnectContainer connects a container to a network.
func (c *Client) ConnectContainer(ctx context.Context, networkID, containerID string) error {
	if err := c.cli.NetworkConnect(ctx, networkID, containerID, nil); err != nil {
		return fmt.Errorf("connect container %s to network %s: %w", containerID, networkID, err)
	}
	return nil
}

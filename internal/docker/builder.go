package docker

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/docker/docker/api/types/build"
	archive "github.com/moby/go-archive"
)

// BuildOptions holds parameters for building a Docker image.
type BuildOptions struct {
	ContextDir     string
	DockerfilePath string
	ImageTag       string
	BuildArgs      map[string]*string
}

// buildMessage represents a single JSON message from the Docker build output stream.
type buildMessage struct {
	Stream      string       `json:"stream"`
	Error       string       `json:"error"`
	ErrorDetail *errorDetail `json:"errorDetail"`
}

type errorDetail struct {
	Message string `json:"message"`
}

// Build builds a Docker image using the Docker SDK ImageBuild API.
// It returns the collected build log and any error encountered.
func (c *Client) Build(ctx context.Context, opts BuildOptions) (string, error) {
	buildCtx, err := archive.TarWithOptions(opts.ContextDir, &archive.TarOptions{})
	if err != nil {
		return "", fmt.Errorf("create build context: %w", err)
	}
	defer buildCtx.Close()

	dockerfile := opts.DockerfilePath
	if dockerfile == "" {
		dockerfile = "Dockerfile"
	}

	resp, err := c.cli.ImageBuild(ctx, buildCtx, build.ImageBuildOptions{
		Tags:       []string{opts.ImageTag},
		Dockerfile: dockerfile,
		BuildArgs:  opts.BuildArgs,
		Remove:     true,
	})
	if err != nil {
		return "", fmt.Errorf("image build: %w", err)
	}
	defer resp.Body.Close()

	var log strings.Builder
	scanner := bufio.NewScanner(resp.Body)
	// Increase buffer size to handle long lines from build output.
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	for scanner.Scan() {
		var msg buildMessage
		if err := json.Unmarshal(scanner.Bytes(), &msg); err != nil {
			// If the line is not valid JSON, append it as-is.
			log.WriteString(scanner.Text())
			log.WriteByte('\n')
			continue
		}
		if msg.Stream != "" {
			log.WriteString(msg.Stream)
		}
		if msg.Error != "" {
			return log.String(), fmt.Errorf("build error: %s", msg.Error)
		}
	}
	if err := scanner.Err(); err != nil && err != io.EOF {
		return log.String(), fmt.Errorf("read build output: %w", err)
	}

	// Discard any remaining data to ensure the response body is fully consumed.
	_, _ = io.Copy(io.Discard, resp.Body)

	return log.String(), nil
}


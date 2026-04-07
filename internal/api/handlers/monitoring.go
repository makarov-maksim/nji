package handlers

import (
	"bufio"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"

	"lp.ag-media.ru/internal/docker"
	"lp.ag-media.ru/internal/monitor"
)

// ContainerLookupFunc resolves a project ID to its running container ID.
type ContainerLookupFunc func(projectID string) (containerID string, err error)

// MonitoringHandler handles HTTP requests for monitoring endpoints.
type MonitoringHandler struct {
	collector       *monitor.MetricsCollector
	healthChecker   *monitor.HealthChecker
	dockerClient    *docker.Client
	containerLookup ContainerLookupFunc
}

// NewMonitoringHandler creates a new MonitoringHandler.
func NewMonitoringHandler(
	collector *monitor.MetricsCollector,
	healthChecker *monitor.HealthChecker,
	dockerClient *docker.Client,
	containerLookup ContainerLookupFunc,
) *MonitoringHandler {
	return &MonitoringHandler{
		collector:       collector,
		healthChecker:   healthChecker,
		dockerClient:    dockerClient,
		containerLookup: containerLookup,
	}
}

// Routes registers monitoring routes on the given router.
func (h *MonitoringHandler) Routes(r chi.Router) {
	r.Get("/logs", h.Logs)
	r.Get("/metrics", h.Metrics)
	r.Get("/health", h.Health)
}

// Logs handles GET /api/v1/projects/{projectID}/logs.
// It streams container logs as Server-Sent Events (SSE).
func (h *MonitoringHandler) Logs(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "projectID")

	containerID, err := h.containerLookup(projectID)
	if err != nil {
		respondError(w, http.StatusNotFound, "not_found", "container not found for project")
		return
	}

	logReader, err := h.dockerClient.Logs(r.Context(), containerID, true, "100")
	if err != nil {
		slog.Error("failed to get container logs",
			"project_id", projectID,
			"container_id", containerID,
			"error", err,
		)
		respondError(w, http.StatusInternalServerError, "internal_error", "failed to read logs")
		return
	}
	defer logReader.Close()

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no") // Disable buffering in reverse proxies
	w.WriteHeader(http.StatusOK)

	// Use ResponseController for flushing (works with wrapped ResponseWriters)
	rc := http.NewResponseController(w)
	rc.Flush()

	scanner := bufio.NewScanner(logReader)
	// Docker log lines can contain an 8-byte header for multiplexed streams.
	// bufio.Scanner with default buffer is usually sufficient for log lines.
	scanner.Buffer(make([]byte, 0, 64*1024), 256*1024)

	for scanner.Scan() {
		select {
		case <-r.Context().Done():
			return
		default:
		}

		line := scanner.Text()
		// Docker multiplexed log stream has an 8-byte header per line.
		// Strip it if present (header bytes are non-printable).
		if len(line) > 8 && (line[0] == 1 || line[0] == 2) {
			line = line[8:]
		}

		fmt.Fprintf(w, "data: %s\n\n", line)
		rc.Flush()
	}

	if err := scanner.Err(); err != nil {
		slog.Warn("log stream scanner error",
			"container_id", containerID,
			"error", err,
		)
	}
}

// Metrics handles GET /api/v1/projects/{projectID}/metrics.
// It returns the latest collected metrics for the project's container.
func (h *MonitoringHandler) Metrics(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "projectID")

	containerID, err := h.containerLookup(projectID)
	if err != nil {
		respondError(w, http.StatusNotFound, "not_found", "container not found for project")
		return
	}

	// Auto-register container if not yet tracked
	h.collector.Register(containerID, projectID)

	latest := h.collector.GetLatest(containerID)
	if latest == nil {
		// Fallback: fetch stats directly from Docker
		directStats, err := h.dockerClient.Stats(r.Context(), containerID)
		if err == nil && directStats != nil {
			latest = directStats
		} else {
			respondJSON(w, http.StatusOK, map[string]interface{}{
				"container_id": containerID,
				"metrics":      nil,
				"history":      []monitor.MetricPoint{},
			})
			return
		}
	}

	history := h.collector.GetMetrics(containerID)
	if history == nil {
		history = []monitor.MetricPoint{}
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"container_id": containerID,
		"metrics": map[string]interface{}{
			"cpu_percent":  latest.CPUPercent,
			"memory_usage": latest.MemoryUsage,
			"memory_limit": latest.MemoryLimit,
			"network_rx":   latest.NetworkRx,
			"network_tx":   latest.NetworkTx,
		},
		"history": history,
	})
}

// Health handles GET /api/v1/projects/{projectID}/health.
// It returns the current health status of the project's container.
func (h *MonitoringHandler) Health(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "projectID")

	containerID, err := h.containerLookup(projectID)
	if err != nil {
		respondError(w, http.StatusNotFound, "not_found", "container not found for project")
		return
	}

	status := h.healthChecker.GetStatus(containerID)

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"container_id": containerID,
		"healthy":      status.Healthy,
		"status":       status.Status,
		"details": map[string]interface{}{
			"consecutive_failures": status.ConsecutiveFailures,
			"restart_count":        status.RestartCount,
			"last_check":           status.LastCheck,
		},
	})
}

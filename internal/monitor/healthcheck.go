package monitor

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"lp.ag-media.ru/internal/docker"
)

// HealthStatus represents the current health state of a monitored container.
type HealthStatus struct {
	Healthy             bool      `json:"healthy"`
	ConsecutiveFailures int       `json:"consecutive_failures"`
	RestartCount        int       `json:"restart_count"`
	LastCheck           time.Time `json:"last_check"`
	Status              string    `json:"status"` // "healthy", "unhealthy", "error"
}

// restartRecord tracks when a restart occurred for sliding window counting.
type restartRecord struct {
	timestamp time.Time
}

// healthTarget tracks the state for one monitored container.
type healthTarget struct {
	projectID           string
	port                int
	consecutiveFailures int
	restarts            []restartRecord
	status              string // "healthy", "unhealthy", "error"
	lastCheck           time.Time
	stopped             bool // true if this target reached the error state and should no longer be checked
}

// HealthChecker periodically checks container health and triggers restarts on failure.
type HealthChecker struct {
	dockerClient  *docker.Client
	interval      time.Duration
	maxRestarts   int
	restartWindow time.Duration
	httpClient    *http.Client

	mu      sync.RWMutex
	targets map[string]*healthTarget // keyed by containerID

	// OnRestart is called when a container is restarted due to health check failures.
	OnRestart func(projectID, containerID string)
	// OnError is called when a container exceeds the maximum restart count and is marked as error.
	OnError func(projectID, containerID string, err error)

	cancel context.CancelFunc
	done   chan struct{}
}

// NewHealthChecker creates a new HealthChecker.
func NewHealthChecker(
	dockerClient *docker.Client,
	interval time.Duration,
	maxRestarts int,
	restartWindow time.Duration,
) *HealthChecker {
	return &HealthChecker{
		dockerClient:  dockerClient,
		interval:      interval,
		maxRestarts:   maxRestarts,
		restartWindow: restartWindow,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
		targets: make(map[string]*healthTarget),
	}
}

// Register adds a container to be health-checked.
func (hc *HealthChecker) Register(containerID, projectID string, port int) {
	hc.mu.Lock()
	defer hc.mu.Unlock()
	hc.targets[containerID] = &healthTarget{
		projectID: projectID,
		port:      port,
		status:    "healthy",
	}
}

// Unregister removes a container from health checking.
func (hc *HealthChecker) Unregister(containerID string) {
	hc.mu.Lock()
	defer hc.mu.Unlock()
	delete(hc.targets, containerID)
}

// GetStatus returns the current health status of a container.
func (hc *HealthChecker) GetStatus(containerID string) HealthStatus {
	hc.mu.RLock()
	defer hc.mu.RUnlock()

	t, ok := hc.targets[containerID]
	if !ok {
		return HealthStatus{Status: "unknown"}
	}

	restartsInWindow := hc.countRestartsInWindow(t)

	return HealthStatus{
		Healthy:             t.status == "healthy",
		ConsecutiveFailures: t.consecutiveFailures,
		RestartCount:        restartsInWindow,
		LastCheck:           t.lastCheck,
		Status:              t.status,
	}
}

// Start begins the background health-checking loop.
func (hc *HealthChecker) Start(ctx context.Context) {
	ctx, hc.cancel = context.WithCancel(ctx)
	hc.done = make(chan struct{})

	go hc.run(ctx)
}

// Stop halts the background health-checking loop and waits for it to finish.
func (hc *HealthChecker) Stop() {
	if hc.cancel != nil {
		hc.cancel()
		<-hc.done
	}
}

func (hc *HealthChecker) run(ctx context.Context) {
	defer close(hc.done)

	ticker := time.NewTicker(hc.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			hc.checkAll(ctx)
		}
	}
}

func (hc *HealthChecker) checkAll(ctx context.Context) {
	hc.mu.RLock()
	ids := make([]string, 0, len(hc.targets))
	for id, t := range hc.targets {
		if !t.stopped {
			ids = append(ids, id)
		}
	}
	hc.mu.RUnlock()

	for _, containerID := range ids {
		hc.checkOne(ctx, containerID)
	}
}

func (hc *HealthChecker) checkOne(ctx context.Context, containerID string) {
	hc.mu.RLock()
	t, ok := hc.targets[containerID]
	if !ok || t.stopped {
		hc.mu.RUnlock()
		return
	}
	port := t.port
	shortID := containerID
	if len(shortID) > 12 {
		shortID = shortID[:12]
	}
	hc.mu.RUnlock()

	url := fmt.Sprintf("http://%s:%d/", shortID, port)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		slog.Warn("failed to create health check request",
			"container_id", containerID,
			"error", err,
		)
		return
	}

	resp, err := hc.httpClient.Do(req)

	hc.mu.Lock()
	defer hc.mu.Unlock()

	// Re-check target still exists and is not stopped after acquiring write lock.
	t, ok = hc.targets[containerID]
	if !ok || t.stopped {
		return
	}

	t.lastCheck = time.Now()

	if err != nil || resp.StatusCode < 200 || resp.StatusCode >= 400 {
		if resp != nil {
			resp.Body.Close()
		}
		t.consecutiveFailures++
		t.status = "unhealthy"

		slog.Warn("health check failed",
			"container_id", containerID,
			"project_id", t.projectID,
			"consecutive_failures", t.consecutiveFailures,
			"error", err,
		)

		if t.consecutiveFailures >= 3 {
			hc.handleRestart(ctx, containerID, t)
		}
		return
	}
	resp.Body.Close()

	// Success: reset failure counter.
	t.consecutiveFailures = 0
	t.status = "healthy"
}

// handleRestart attempts to restart the container and checks the restart budget.
// Must be called with hc.mu held.
func (hc *HealthChecker) handleRestart(ctx context.Context, containerID string, t *healthTarget) {
	// Prune old restart records and count recent ones.
	restartsInWindow := hc.countRestartsInWindow(t)

	if restartsInWindow >= hc.maxRestarts {
		t.status = "error"
		t.stopped = true
		projectID := t.projectID

		slog.Error("container exceeded max restarts, marking as error",
			"container_id", containerID,
			"project_id", projectID,
			"restarts_in_window", restartsInWindow,
		)

		if hc.OnError != nil {
			go hc.OnError(projectID, containerID, fmt.Errorf(
				"container %s exceeded %d restarts within %s",
				containerID, hc.maxRestarts, hc.restartWindow,
			))
		}
		return
	}

	// Record this restart.
	t.restarts = append(t.restarts, restartRecord{timestamp: time.Now()})
	t.consecutiveFailures = 0
	projectID := t.projectID

	slog.Info("restarting unhealthy container",
		"container_id", containerID,
		"project_id", projectID,
	)

	// Perform restart outside the lock to avoid blocking other checks.
	go func() {
		if err := hc.dockerClient.Stop(ctx, containerID, 10); err != nil {
			slog.Error("failed to stop container for restart",
				"container_id", containerID,
				"error", err,
			)
		}

		if hc.OnRestart != nil {
			hc.OnRestart(projectID, containerID)
		}
	}()
}

// countRestartsInWindow counts how many restarts occurred within the restart window.
// Must be called with hc.mu held (at least RLock).
func (hc *HealthChecker) countRestartsInWindow(t *healthTarget) int {
	cutoff := time.Now().Add(-hc.restartWindow)
	count := 0
	for _, r := range t.restarts {
		if r.timestamp.After(cutoff) {
			count++
		}
	}
	return count
}

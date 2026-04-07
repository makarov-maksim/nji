package monitor

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"lp.ag-media.ru/internal/docker"
)

const ringBufferSize = 360

// MetricPoint holds a single metrics snapshot at a point in time.
type MetricPoint struct {
	Timestamp   time.Time `json:"timestamp"`
	CPUPercent  float64   `json:"cpu_percent"`
	MemoryUsage int64     `json:"memory_usage"`
	MemoryLimit int64     `json:"memory_limit"`
	NetworkRx   int64     `json:"network_rx"`
	NetworkTx   int64     `json:"network_tx"`
}

// containerMetrics holds the ring buffer and latest stats for a single container.
type containerMetrics struct {
	projectID string
	buffer    [ringBufferSize]MetricPoint
	index     int
	count     int
	latest    *docker.ContainerStats
}

// MetricsCollector periodically collects resource metrics from registered containers.
type MetricsCollector struct {
	client   *docker.Client
	interval time.Duration

	mu         sync.RWMutex
	containers map[string]*containerMetrics // keyed by containerID

	cancel context.CancelFunc
	done   chan struct{}
}

// NewMetricsCollector creates a new MetricsCollector.
func NewMetricsCollector(client *docker.Client, interval time.Duration) *MetricsCollector {
	return &MetricsCollector{
		client:     client,
		interval:   interval,
		containers: make(map[string]*containerMetrics),
	}
}

// Register adds a container to be monitored for metrics collection.
func (mc *MetricsCollector) Register(containerID, projectID string) {
	mc.mu.Lock()
	defer mc.mu.Unlock()
	mc.containers[containerID] = &containerMetrics{
		projectID: projectID,
	}
}

// Unregister removes a container from metrics collection.
func (mc *MetricsCollector) Unregister(containerID string) {
	mc.mu.Lock()
	defer mc.mu.Unlock()
	delete(mc.containers, containerID)
}

// GetMetrics returns the ring buffer contents for a container, ordered oldest to newest.
func (mc *MetricsCollector) GetMetrics(containerID string) []MetricPoint {
	mc.mu.RLock()
	defer mc.mu.RUnlock()

	cm, ok := mc.containers[containerID]
	if !ok {
		return nil
	}

	if cm.count == 0 {
		return nil
	}

	result := make([]MetricPoint, 0, cm.count)

	if cm.count < ringBufferSize {
		// Buffer hasn't wrapped yet; entries are [0, count).
		result = append(result, cm.buffer[:cm.count]...)
	} else {
		// Buffer has wrapped; oldest entry is at cm.index.
		result = append(result, cm.buffer[cm.index:]...)
		result = append(result, cm.buffer[:cm.index]...)
	}

	return result
}

// GetLatest returns the most recent metrics for a container, or nil if none available.
func (mc *MetricsCollector) GetLatest(containerID string) *docker.ContainerStats {
	mc.mu.RLock()
	defer mc.mu.RUnlock()

	cm, ok := mc.containers[containerID]
	if !ok || cm.latest == nil {
		return nil
	}

	// Return a copy to avoid data races.
	stats := *cm.latest
	return &stats
}

// Start begins the background metrics collection loop.
func (mc *MetricsCollector) Start(ctx context.Context) {
	ctx, mc.cancel = context.WithCancel(ctx)
	mc.done = make(chan struct{})

	go mc.run(ctx)
}

// Stop halts the background metrics collection loop and waits for it to finish.
func (mc *MetricsCollector) Stop() {
	if mc.cancel != nil {
		mc.cancel()
		<-mc.done
	}
}

func (mc *MetricsCollector) run(ctx context.Context) {
	defer close(mc.done)

	ticker := time.NewTicker(mc.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			mc.collect(ctx)
		}
	}
}

func (mc *MetricsCollector) collect(ctx context.Context) {
	mc.mu.RLock()
	ids := make([]string, 0, len(mc.containers))
	for id := range mc.containers {
		ids = append(ids, id)
	}
	mc.mu.RUnlock()

	for _, containerID := range ids {
		stats, err := mc.client.Stats(ctx, containerID)
		if err != nil {
			slog.Warn("failed to collect metrics",
				"container_id", containerID,
				"error", err,
			)
			continue
		}

		point := MetricPoint{
			Timestamp:   time.Now(),
			CPUPercent:  stats.CPUPercent,
			MemoryUsage: stats.MemoryUsage,
			MemoryLimit: stats.MemoryLimit,
			NetworkRx:   stats.NetworkRx,
			NetworkTx:   stats.NetworkTx,
		}

		mc.mu.Lock()
		cm, ok := mc.containers[containerID]
		if ok {
			cm.buffer[cm.index] = point
			cm.index = (cm.index + 1) % ringBufferSize
			if cm.count < ringBufferSize {
				cm.count++
			}
			cm.latest = stats
		}
		mc.mu.Unlock()
	}
}

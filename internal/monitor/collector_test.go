package monitor

import (
	"testing"
	"time"

	"lp.ag-media.ru/internal/docker"
)

func TestRegisterAndUnregister(t *testing.T) {
	mc := NewMetricsCollector(nil, 10*time.Second)

	mc.Register("container-1", "project-a")
	mc.Register("container-2", "project-b")

	// Both should be tracked.
	mc.mu.RLock()
	if len(mc.containers) != 2 {
		t.Fatalf("expected 2 containers, got %d", len(mc.containers))
	}
	mc.mu.RUnlock()

	mc.Unregister("container-1")

	mc.mu.RLock()
	if len(mc.containers) != 1 {
		t.Fatalf("expected 1 container after unregister, got %d", len(mc.containers))
	}
	if _, ok := mc.containers["container-1"]; ok {
		t.Fatal("container-1 should have been removed")
	}
	if _, ok := mc.containers["container-2"]; !ok {
		t.Fatal("container-2 should still be present")
	}
	mc.mu.RUnlock()
}

func TestUnregisterNonexistent(t *testing.T) {
	mc := NewMetricsCollector(nil, 10*time.Second)

	// Should not panic.
	mc.Unregister("nonexistent")

	mc.mu.RLock()
	if len(mc.containers) != 0 {
		t.Fatalf("expected 0 containers, got %d", len(mc.containers))
	}
	mc.mu.RUnlock()
}

func TestGetLatest_UnregisteredContainer(t *testing.T) {
	mc := NewMetricsCollector(nil, 10*time.Second)

	result := mc.GetLatest("nonexistent")
	if result != nil {
		t.Fatal("expected nil for unregistered container")
	}
}

func TestGetLatest_RegisteredButNoData(t *testing.T) {
	mc := NewMetricsCollector(nil, 10*time.Second)
	mc.Register("container-1", "project-a")

	result := mc.GetLatest("container-1")
	if result != nil {
		t.Fatal("expected nil when no metrics have been collected yet")
	}
}

func TestGetLatest_WithData(t *testing.T) {
	mc := NewMetricsCollector(nil, 10*time.Second)
	mc.Register("container-1", "project-a")

	// Manually set latest stats (simulating what collect() would do).
	mc.mu.Lock()
	mc.containers["container-1"].latest = &docker.ContainerStats{
		CPUPercent:  25.5,
		MemoryUsage: 1024 * 1024 * 100,
		MemoryLimit: 1024 * 1024 * 512,
		NetworkRx:   5000,
		NetworkTx:   3000,
	}
	mc.mu.Unlock()

	result := mc.GetLatest("container-1")
	if result == nil {
		t.Fatal("expected non-nil result")
	}
	if result.CPUPercent != 25.5 {
		t.Errorf("expected CPUPercent 25.5, got %f", result.CPUPercent)
	}
	if result.MemoryUsage != 1024*1024*100 {
		t.Errorf("expected MemoryUsage %d, got %d", 1024*1024*100, result.MemoryUsage)
	}
	if result.NetworkRx != 5000 {
		t.Errorf("expected NetworkRx 5000, got %d", result.NetworkRx)
	}
}

func TestGetLatest_ReturnsCopy(t *testing.T) {
	mc := NewMetricsCollector(nil, 10*time.Second)
	mc.Register("container-1", "project-a")

	mc.mu.Lock()
	mc.containers["container-1"].latest = &docker.ContainerStats{
		CPUPercent: 10.0,
	}
	mc.mu.Unlock()

	result := mc.GetLatest("container-1")
	result.CPUPercent = 99.9

	// Original should not be modified.
	mc.mu.RLock()
	original := mc.containers["container-1"].latest.CPUPercent
	mc.mu.RUnlock()

	if original == 99.9 {
		t.Fatal("GetLatest should return a copy, not a reference")
	}
	if original != 10.0 {
		t.Errorf("original CPUPercent should be 10.0, got %f", original)
	}
}

func TestGetMetrics_UnregisteredContainer(t *testing.T) {
	mc := NewMetricsCollector(nil, 10*time.Second)

	result := mc.GetMetrics("nonexistent")
	if result != nil {
		t.Fatal("expected nil for unregistered container")
	}
}

func TestGetMetrics_EmptyBuffer(t *testing.T) {
	mc := NewMetricsCollector(nil, 10*time.Second)
	mc.Register("container-1", "project-a")

	result := mc.GetMetrics("container-1")
	if result != nil {
		t.Fatal("expected nil for empty buffer")
	}
}

func TestRingBuffer_PartialFill(t *testing.T) {
	mc := NewMetricsCollector(nil, 10*time.Second)
	mc.Register("container-1", "project-a")

	// Manually insert 5 metric points.
	mc.mu.Lock()
	cm := mc.containers["container-1"]
	for i := 0; i < 5; i++ {
		cm.buffer[cm.index] = MetricPoint{
			Timestamp:  time.Now().Add(time.Duration(i) * time.Second),
			CPUPercent: float64(i),
		}
		cm.index = (cm.index + 1) % ringBufferSize
		cm.count++
	}
	mc.mu.Unlock()

	result := mc.GetMetrics("container-1")
	if len(result) != 5 {
		t.Fatalf("expected 5 metric points, got %d", len(result))
	}

	// Verify order: oldest first.
	for i := 0; i < 5; i++ {
		if result[i].CPUPercent != float64(i) {
			t.Errorf("point %d: expected CPUPercent %f, got %f", i, float64(i), result[i].CPUPercent)
		}
	}
}

func TestRingBuffer_WrapAround(t *testing.T) {
	mc := NewMetricsCollector(nil, 10*time.Second)
	mc.Register("container-1", "project-a")

	// Fill the entire buffer and add a few more to wrap.
	totalPoints := ringBufferSize + 10

	mc.mu.Lock()
	cm := mc.containers["container-1"]
	for i := 0; i < totalPoints; i++ {
		cm.buffer[cm.index] = MetricPoint{
			Timestamp:  time.Now().Add(time.Duration(i) * time.Second),
			CPUPercent: float64(i),
		}
		cm.index = (cm.index + 1) % ringBufferSize
		if cm.count < ringBufferSize {
			cm.count++
		}
	}
	mc.mu.Unlock()

	result := mc.GetMetrics("container-1")
	if len(result) != ringBufferSize {
		t.Fatalf("expected %d metric points after wrap, got %d", ringBufferSize, len(result))
	}

	// The oldest point should be at index 10 (first 10 were overwritten).
	expectedFirstCPU := float64(totalPoints - ringBufferSize)
	if result[0].CPUPercent != expectedFirstCPU {
		t.Errorf("expected first point CPUPercent %f, got %f", expectedFirstCPU, result[0].CPUPercent)
	}

	// The newest point should be the last one inserted.
	expectedLastCPU := float64(totalPoints - 1)
	if result[len(result)-1].CPUPercent != expectedLastCPU {
		t.Errorf("expected last point CPUPercent %f, got %f", expectedLastCPU, result[len(result)-1].CPUPercent)
	}

	// Verify monotonic ordering.
	for i := 1; i < len(result); i++ {
		if result[i].CPUPercent <= result[i-1].CPUPercent {
			t.Errorf("points not in ascending order at index %d: %f <= %f",
				i, result[i].CPUPercent, result[i-1].CPUPercent)
		}
	}
}

func TestRegister_OverwriteExisting(t *testing.T) {
	mc := NewMetricsCollector(nil, 10*time.Second)
	mc.Register("container-1", "project-a")

	// Add some data.
	mc.mu.Lock()
	mc.containers["container-1"].count = 3
	mc.mu.Unlock()

	// Re-register with a different project ID — should reset data.
	mc.Register("container-1", "project-b")

	mc.mu.RLock()
	cm := mc.containers["container-1"]
	if cm.projectID != "project-b" {
		t.Errorf("expected projectID 'project-b', got %q", cm.projectID)
	}
	if cm.count != 0 {
		t.Errorf("expected count 0 after re-register, got %d", cm.count)
	}
	mc.mu.RUnlock()
}

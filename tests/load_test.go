//go:build e2e

package tests

import (
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"sort"
	"strconv"
	"sync"
	"testing"
	"time"
)

// BenchmarkHealthEndpoint measures the latency of GET /api/v1/system/health.
func BenchmarkHealthEndpoint(b *testing.B) {
	baseURL := getBaseURL()
	client := &http.Client{Timeout: 10 * time.Second}

	// Verify reachability
	resp, err := client.Get(baseURL + "/api/v1/system/health")
	if err != nil {
		b.Skipf("platform not reachable: %v", err)
	}
	resp.Body.Close()

	latencies := make([]time.Duration, 0, b.N)
	var mu sync.Mutex

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		start := time.Now()
		resp, err := client.Get(baseURL + "/api/v1/system/health")
		elapsed := time.Since(start)
		if err != nil {
			b.Fatalf("health request failed: %v", err)
		}
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()

		mu.Lock()
		latencies = append(latencies, elapsed)
		mu.Unlock()
	}
	b.StopTimer()

	if len(latencies) > 0 {
		sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })
		p99Index := int(math.Ceil(float64(len(latencies))*0.99)) - 1
		if p99Index < 0 {
			p99Index = 0
		}
		if p99Index >= len(latencies) {
			p99Index = len(latencies) - 1
		}
		b.ReportMetric(float64(latencies[p99Index].Microseconds()), "p99_us")
	}
}

// BenchmarkProjectList measures the latency of authenticated GET /api/v1/projects.
func BenchmarkProjectList(b *testing.B) {
	baseURL := getBaseURL()
	client := newHTTPClient()

	// Verify reachability
	resp, err := client.Get(baseURL + "/api/v1/system/health")
	if err != nil {
		b.Skipf("platform not reachable: %v", err)
	}
	resp.Body.Close()

	// Login
	resp, err = doJSON(client, http.MethodPost, baseURL+"/api/v1/auth/login", map[string]string{
		"email":    "admin@nji.local",
		"password": "admin123",
	})
	if err != nil {
		b.Fatalf("login failed: %v", err)
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b.Fatalf("login returned status %d", resp.StatusCode)
	}

	latencies := make([]time.Duration, 0, b.N)
	var mu sync.Mutex

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		start := time.Now()
		resp, err := doJSON(client, http.MethodGet, baseURL+"/api/v1/projects", nil)
		elapsed := time.Since(start)
		if err != nil {
			b.Fatalf("list projects request failed: %v", err)
		}
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()

		mu.Lock()
		latencies = append(latencies, elapsed)
		mu.Unlock()
	}
	b.StopTimer()

	if len(latencies) > 0 {
		sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })
		p99Index := int(math.Ceil(float64(len(latencies))*0.99)) - 1
		if p99Index < 0 {
			p99Index = 0
		}
		if p99Index >= len(latencies) {
			p99Index = len(latencies) - 1
		}
		b.ReportMetric(float64(latencies[p99Index].Microseconds()), "p99_us")
	}
}

// TestHealthEndpointLatency calls the health endpoint 100 times and reports latency statistics.
func TestHealthEndpointLatency(t *testing.T) {
	checkReachable(t)

	baseURL := getBaseURL()
	client := &http.Client{Timeout: 10 * time.Second}
	const iterations = 100

	latencies := make([]time.Duration, 0, iterations)

	for i := 0; i < iterations; i++ {
		start := time.Now()
		resp, err := client.Get(baseURL + "/api/v1/system/health")
		elapsed := time.Since(start)
		if err != nil {
			t.Fatalf("health request %d failed: %v", i, err)
		}
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("health returned status %d on iteration %d", resp.StatusCode, i)
		}
		latencies = append(latencies, elapsed)
	}

	sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })

	// Calculate statistics
	var total time.Duration
	for _, l := range latencies {
		total += l
	}
	avg := total / time.Duration(iterations)
	p50 := percentile(latencies, 0.50)
	p95 := percentile(latencies, 0.95)
	p99 := percentile(latencies, 0.99)

	t.Logf("Health endpoint latency (n=%d):", iterations)
	t.Logf("  avg:  %s", avg)
	t.Logf("  p50:  %s", p50)
	t.Logf("  p95:  %s", p95)
	t.Logf("  p99:  %s", p99)
	t.Logf("  min:  %s", latencies[0])
	t.Logf("  max:  %s", latencies[len(latencies)-1])

	// NFR: average latency threshold.
	// Server-side overhead target is <10ms, but we account for network RTT
	// to the remote server. Default threshold 500ms; override with
	// E2E_HEALTH_MAX_AVG_MS env var (e.g. "50" for local testing).
	maxAvgMs := 500
	if v := os.Getenv("E2E_HEALTH_MAX_AVG_MS"); v != "" {
		if m, err := strconv.Atoi(v); err == nil && m > 0 {
			maxAvgMs = m
		}
	}
	maxAvg := time.Duration(maxAvgMs) * time.Millisecond
	if avg > maxAvg {
		t.Errorf("average latency %s exceeds threshold %s", avg, maxAvg)
	}
}

// percentile returns the value at the given percentile from a sorted slice.
func percentile(sorted []time.Duration, p float64) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(math.Ceil(float64(len(sorted))*p)) - 1
	if idx < 0 {
		idx = 0
	}
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}

// TestConcurrentHealthCheck tests the health endpoint under concurrent load.
func TestConcurrentHealthCheck(t *testing.T) {
	checkReachable(t)

	baseURL := getBaseURL()
	const concurrency = 10
	const requestsPerWorker = 20

	var (
		mu        sync.Mutex
		latencies []time.Duration
		errors    int
	)

	var wg sync.WaitGroup
	for w := 0; w < concurrency; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			client := &http.Client{Timeout: 10 * time.Second}
			for i := 0; i < requestsPerWorker; i++ {
				start := time.Now()
				resp, err := client.Get(baseURL + "/api/v1/system/health")
				elapsed := time.Since(start)
				if err != nil {
					mu.Lock()
					errors++
					mu.Unlock()
					continue
				}
				io.Copy(io.Discard, resp.Body)
				resp.Body.Close()

				mu.Lock()
				latencies = append(latencies, elapsed)
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	totalRequests := concurrency * requestsPerWorker
	t.Logf("Concurrent health check: %d/%d successful, %d errors",
		len(latencies), totalRequests, errors)

	if errors > 0 {
		// Allow up to 5% error rate (rate limiting may reject some)
		errorRate := float64(errors) / float64(totalRequests)
		t.Logf("error rate: %.1f%%", errorRate*100)
		if errorRate > 0.05 {
			t.Errorf("error rate %.1f%% exceeds 5%% threshold", errorRate*100)
		}
	}

	if len(latencies) > 0 {
		sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })
		var total time.Duration
		for _, l := range latencies {
			total += l
		}
		avg := total / time.Duration(len(latencies))
		p99 := percentile(latencies, 0.99)
		t.Logf("  avg: %s, p99: %s, min: %s, max: %s",
			avg, p99, latencies[0], latencies[len(latencies)-1])
	}

	// Print summary for any rate-limited requests
	if errors > 0 {
		t.Logf("note: some errors may be due to rate limiting (%d req/s per IP, burst %d)",
			20, 40)
		_ = fmt.Sprintf("placeholder") // suppress unused import
	}
}

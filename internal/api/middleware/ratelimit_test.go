package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// dummyHandler is a no-op handler that records whether it was called.
type dummyHandler struct {
	called bool
}

func (h *dummyHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.called = true
	w.WriteHeader(http.StatusOK)
}

func TestRateLimiter_AllowsRequestsUnderLimit(t *testing.T) {
	// Allow 10 requests per second with burst of 5.
	mw := NewRateLimiter(10, 5)

	handler := &dummyHandler{}
	wrapped := mw(handler)

	for i := 0; i < 5; i++ {
		handler.called = false
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = "192.168.1.1:12345"
		rec := httptest.NewRecorder()

		wrapped.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("request %d: expected 200, got %d", i+1, rec.Code)
		}
		if !handler.called {
			t.Fatalf("request %d: handler was not called", i+1)
		}
	}
}

func TestRateLimiter_BlocksRequestsOverLimit(t *testing.T) {
	// Allow 1 request per second with burst of 1.
	// This means only 1 request is allowed before rate limiting kicks in.
	mw := NewRateLimiter(1, 1)

	handler := &dummyHandler{}
	wrapped := mw(handler)

	// First request should succeed.
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "10.0.0.1:9999"
	rec := httptest.NewRecorder()
	wrapped.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("first request: expected 200, got %d", rec.Code)
	}

	// Subsequent requests from the same IP should be rate limited.
	blocked := false
	for i := 0; i < 10; i++ {
		handler.called = false
		req = httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = "10.0.0.1:9999"
		rec = httptest.NewRecorder()
		wrapped.ServeHTTP(rec, req)

		if rec.Code == http.StatusTooManyRequests {
			blocked = true
			break
		}
	}

	if !blocked {
		t.Fatal("rate limiter should have blocked at least one request")
	}
}

func TestRateLimiter_DifferentIPsAreIndependent(t *testing.T) {
	// Allow 1 request per second, burst of 1.
	mw := NewRateLimiter(1, 1)

	handler := &dummyHandler{}
	wrapped := mw(handler)

	// First IP: use up the burst.
	req1 := httptest.NewRequest(http.MethodGet, "/", nil)
	req1.RemoteAddr = "1.1.1.1:1111"
	rec1 := httptest.NewRecorder()
	wrapped.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusOK {
		t.Fatalf("IP1 first request: expected 200, got %d", rec1.Code)
	}

	// Second IP: should still be allowed (independent bucket).
	req2 := httptest.NewRequest(http.MethodGet, "/", nil)
	req2.RemoteAddr = "2.2.2.2:2222"
	rec2 := httptest.NewRecorder()
	wrapped.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("IP2 first request: expected 200, got %d", rec2.Code)
	}
}

func TestRateLimiter_Returns429WithJSON(t *testing.T) {
	mw := NewRateLimiter(1, 1)

	handler := &dummyHandler{}
	wrapped := mw(handler)

	// Exhaust the burst.
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "3.3.3.3:3333"
	rec := httptest.NewRecorder()
	wrapped.ServeHTTP(rec, req)

	// This request should be blocked.
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "3.3.3.3:3333"
	rec = httptest.NewRecorder()
	wrapped.ServeHTTP(rec, req)

	if rec.Code != http.StatusTooManyRequests {
		// It's possible the second request still passes depending on timing;
		// send more to guarantee a block.
		for i := 0; i < 20; i++ {
			req = httptest.NewRequest(http.MethodGet, "/", nil)
			req.RemoteAddr = "3.3.3.3:3333"
			rec = httptest.NewRecorder()
			wrapped.ServeHTTP(rec, req)
			if rec.Code == http.StatusTooManyRequests {
				break
			}
		}
	}

	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429, got %d", rec.Code)
	}

	body := rec.Body.String()
	if body == "" {
		t.Fatal("429 response body should not be empty")
	}
	// Check that the response contains the expected error structure.
	if !contains(body, "rate_limited") {
		t.Fatalf("429 response should contain 'rate_limited', got: %s", body)
	}
}

func TestRateLimiter_HandlesMalformedRemoteAddr(t *testing.T) {
	// RemoteAddr without a port — net.SplitHostPort will fail and the
	// middleware falls back to using r.RemoteAddr as-is.
	mw := NewRateLimiter(10, 5)

	handler := &dummyHandler{}
	wrapped := mw(handler)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "192.168.1.1" // no port
	rec := httptest.NewRecorder()

	wrapped.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("malformed RemoteAddr: expected 200, got %d", rec.Code)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchSubstring(s, substr)
}

func searchSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

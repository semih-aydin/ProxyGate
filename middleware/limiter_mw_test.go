package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"rate-limited-proxy/limiter"
)

func TestRateLimitMiddleware_AllowAndReject(t *testing.T) {
	// Capacity: 2, Refill: 1.0 token/sec
	store := limiter.NewBucketStore(2.0, 1.0)
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	})

	handler := RateLimitMiddleware(store, []string{}, false, nextHandler)

	// 1st request (Allowed)
	req1 := httptest.NewRequest("GET", "/", nil)
	req1.RemoteAddr = "1.2.3.4:12345"
	rr1 := httptest.NewRecorder()
	handler.ServeHTTP(rr1, req1)

	if rr1.Code != http.StatusOK {
		t.Fatalf("Expected 200 OK, got %d", rr1.Code)
	}
	if rr1.Header().Get("X-RateLimit-Limit") != "2" {
		t.Errorf("Expected X-RateLimit-Limit 2, got %s", rr1.Header().Get("X-RateLimit-Limit"))
	}
	if rr1.Header().Get("X-RateLimit-Remaining") != "1" {
		t.Errorf("Expected X-RateLimit-Remaining 1, got %s", rr1.Header().Get("X-RateLimit-Remaining"))
	}

	// 2nd request (Allowed)
	req2 := httptest.NewRequest("GET", "/", nil)
	req2.RemoteAddr = "1.2.3.4:12345"
	rr2 := httptest.NewRecorder()
	handler.ServeHTTP(rr2, req2)

	if rr2.Code != http.StatusOK {
		t.Fatalf("Expected 200 OK on 2nd request, got %d", rr2.Code)
	}

	// 3rd request (Rejected 429)
	req3 := httptest.NewRequest("GET", "/", nil)
	req3.RemoteAddr = "1.2.3.4:12345"
	rr3 := httptest.NewRecorder()
	handler.ServeHTTP(rr3, req3)

	if rr3.Code != http.StatusTooManyRequests {
		t.Fatalf("Expected 429 Too Many Requests, got %d", rr3.Code)
	}
	if rr3.Header().Get("Retry-After") == "" {
		t.Errorf("Expected Retry-After header to be set")
	}

	var resp RateLimitResponse
	if err := json.NewDecoder(rr3.Body).Decode(&resp); err != nil {
		t.Fatalf("Failed to decode 429 JSON response: %v", err)
	}
	if resp.Error != "Too Many Requests" {
		t.Errorf("Expected error 'Too Many Requests', got %s", resp.Error)
	}
}

func TestRateLimitMiddleware_IPWhitelist(t *testing.T) {
	store := limiter.NewBucketStore(1.0, 1.0)
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	whitelist := []string{"10.0.0.1"}
	handler := RateLimitMiddleware(store, whitelist, false, nextHandler)

	// Send 5 requests from whitelisted IP
	for i := 0; i < 5; i++ {
		req := httptest.NewRequest("GET", "/", nil)
		req.RemoteAddr = "10.0.0.1:54321"
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Fatalf("Expected 200 OK for whitelisted IP on attempt %d, got %d", i+1, rr.Code)
		}
	}
}

func TestExtractClientIP(t *testing.T) {
	req := httptest.NewRequest("GET", "/", nil)
	req.RemoteAddr = "192.168.1.50:1234"
	req.Header.Set("X-Forwarded-For", "203.0.113.195, 70.41.3.18, 150.172.238.178")

	// Untrusted proxy should ignore X-Forwarded-For
	ipUntrusted := ExtractClientIP(req, false)
	if ipUntrusted != "192.168.1.50" {
		t.Errorf("Expected untrusted IP 192.168.1.50, got %s", ipUntrusted)
	}

	// Trusted proxy should parse leftmost client IP from X-Forwarded-For
	ipTrusted := ExtractClientIP(req, true)
	if ipTrusted != "203.0.113.195" {
		t.Errorf("Expected trusted IP 203.0.113.195, got %s", ipTrusted)
	}
}

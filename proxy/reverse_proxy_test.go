package proxy

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestReverseProxy_Forwarding(t *testing.T) {
	// Mock upstream server
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Via") == "" {
			t.Errorf("Expected Via header to be set by reverse proxy")
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("Upstream Response"))
	}))
	defer upstream.Close()

	targetURL, err := url.Parse(upstream.URL)
	if err != nil {
		t.Fatalf("Failed to parse upstream URL: %v", err)
	}

	proxyHandler := NewSingleHostProxy(targetURL)

	req := httptest.NewRequest("GET", "/test", nil)
	rr := httptest.NewRecorder()

	proxyHandler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("Expected 200 OK from proxied request, got %d", rr.Code)
	}
	if rr.Body.String() != "Upstream Response" {
		t.Errorf("Expected body 'Upstream Response', got '%s'", rr.Body.String())
	}
}

func TestReverseProxy_UpstreamDown(t *testing.T) {
	// Invalid / closed target URL
	targetURL, _ := url.Parse("http://127.0.0.1:59999") // Unreachable port

	proxyHandler := NewSingleHostProxy(targetURL)

	req := httptest.NewRequest("GET", "/test", nil)
	rr := httptest.NewRecorder()

	proxyHandler.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadGateway {
		t.Fatalf("Expected 502 Bad Gateway when upstream is down, got %d", rr.Code)
	}

	var resp ErrorResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("Failed to parse error response JSON: %v", err)
	}
	if resp.Error != "Bad Gateway" {
		t.Errorf("Expected Error 'Bad Gateway', got '%s'", resp.Error)
	}
	if resp.Message != "Upstream service unavailable" {
		t.Errorf("Expected Message 'Upstream service unavailable', got '%s'", resp.Message)
	}
}

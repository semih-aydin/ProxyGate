package limiter

import (
	"sync"
	"testing"
	"time"
)

func TestTokenBucket_BasicAllow(t *testing.T) {
	// Capacity: 3, Refill: 1.0 token/sec
	bucket := NewTokenBucket(3.0, 1.0)

	// Consume 3 tokens (capacity)
	for i := 0; i < 3; i++ {
		allowed, limit, remaining, _, _ := bucket.Allow()
		if !allowed {
			t.Fatalf("Expected request %d to be allowed", i+1)
		}
		if limit != 3 {
			t.Errorf("Expected limit 3, got %d", limit)
		}
		if remaining != 2-i {
			t.Errorf("Expected remaining %d, got %d", 2-i, remaining)
		}
	}

	// 4th request should be rejected
	allowed, _, remaining, _, retryAfter := bucket.Allow()
	if allowed {
		t.Fatalf("Expected 4th request to be rejected (rate limited)")
	}
	if remaining != 0 {
		t.Errorf("Expected remaining 0, got %d", remaining)
	}
	if retryAfter < 1 {
		t.Errorf("Expected retryAfter >= 1, got %d", retryAfter)
	}
}

func TestTokenBucket_Refill(t *testing.T) {
	// Capacity: 2, Refill: 10 tokens/sec (0.1 sec for 1 token)
	bucket := NewTokenBucket(2.0, 10.0)

	// Deplete bucket
	bucket.Allow()
	bucket.Allow()

	// 3rd request should fail
	allowed, _, _, _, _ := bucket.Allow()
	if allowed {
		t.Fatal("Expected request to be rejected")
	}

	// Sleep 150ms -> should refill ~1.5 tokens (capped at 2.0)
	time.Sleep(150 * time.Millisecond)

	allowed, _, remaining, _, _ := bucket.Allow()
	if !allowed {
		t.Fatal("Expected request to be allowed after refill")
	}
	if remaining != 0 { // 1 token refilled, 1 consumed -> 0 remaining
		t.Errorf("Expected remaining 0 after consuming refilled token, got %d", remaining)
	}
}

func TestTokenBucket_Concurrency(t *testing.T) {
	// Capacity 100, Refill 1.0 token/sec
	bucket := NewTokenBucket(100.0, 1.0)

	var wg sync.WaitGroup
	allowedCount := 0
	var mu sync.Mutex

	// Fire 200 concurrent goroutines
	for i := 0; i < 200; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			allowed, _, _, _, _ := bucket.Allow()
			if allowed {
				mu.Lock()
				allowedCount++
				mu.Unlock()
			}
		}()
	}

	wg.Wait()

	if allowedCount != 100 {
		t.Fatalf("Expected exactly 100 allowed requests out of 200 concurrent attempts, got %d", allowedCount)
	}
}

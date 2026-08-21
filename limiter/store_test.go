package limiter

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestBucketStore_GetBucket(t *testing.T) {
	store := NewBucketStore(10.0, 1.0)

	b1 := store.GetBucket("192.168.1.1")
	b2 := store.GetBucket("192.168.1.1")

	if b1 != b2 {
		t.Fatal("Expected same pointer for same IP key")
	}

	if store.Count() != 1 {
		t.Fatalf("Expected 1 active bucket in store, got %d", store.Count())
	}
}

func TestBucketStore_ConcurrentGet(t *testing.T) {
	store := NewBucketStore(10.0, 1.0)
	var wg sync.WaitGroup

	// Concurrently access 10 different IP keys multiple times
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			ip := fmt.Sprintf("10.0.0.%d", id%10)
			_ = store.GetBucket(ip)
		}(i)
	}

	wg.Wait()

	if store.Count() != 10 {
		t.Fatalf("Expected 10 unique buckets in store, got %d", store.Count())
	}
}

func TestBucketStore_Cleanup(t *testing.T) {
	store := NewBucketStore(5.0, 1.0)

	_ = store.GetBucket("192.168.1.1")
	_ = store.GetBucket("192.168.1.2")

	if store.Count() != 2 {
		t.Fatalf("Expected 2 buckets before cleanup")
	}

	// Sleep 50ms and cleanup with 20ms TTL
	time.Sleep(50 * time.Millisecond)
	evicted := store.Cleanup(20 * time.Millisecond)

	if evicted != 2 {
		t.Fatalf("Expected 2 evicted buckets, got %d", evicted)
	}

	if store.Count() != 0 {
		t.Fatalf("Expected 0 buckets after cleanup, got %d", store.Count())
	}
}

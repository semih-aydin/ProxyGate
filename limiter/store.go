package limiter

import (
	"sync"
	"time"
)

// Tum ip bucketlarini tutan harita yapisi
type BucketStore struct {
	buckets    map[string]*TokenBucket
	capacity   float64
	refillRate float64
	mu         sync.RWMutex
}

// store u olustur
func NewBucketStore(capacity float64, refillRate float64) *BucketStore {
	return &BucketStore{
		buckets:    make(map[string]*TokenBucket),
		capacity:   capacity,
		refillRate: refillRate,
	}
}

// ip ye ait kova varsa getir yoksa yenisini olustur
func (s *BucketStore) GetBucket(key string) *TokenBucket {
	s.mu.RLock()
	bucket, varMi := s.buckets[key]
	s.mu.RUnlock()

	if varMi {
		return bucket
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// tekrar kontrol et kilit alinca race olmasin
	if bucket, varMi = s.buckets[key]; varMi {
		return bucket
	}

	yeniBucket := NewTokenBucket(s.capacity, s.refillRate)
	s.buckets[key] = yeniBucket
	return yeniBucket
}

// eski/inaktif kovalari temizle (gc)
func (s *BucketStore) Cleanup(ttl time.Duration) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	suan := time.Now()
	silinen := 0

	for ip, bucket := range s.buckets {
		if suan.Sub(bucket.LastAccessTime()) > ttl {
			delete(s.buckets, ip)
			silinen++
		}
	}

	return silinen
}

// toplam bucket sayisi
func (s *BucketStore) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.buckets)
}

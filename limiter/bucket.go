package limiter

import (
	"math"
	"sync"
	"time"
)

// Her ip icin jeton kovani
type TokenBucket struct {
	capacity       float64
	tokens         float64
	refillRate     float64   // saniyede dolan jeton
	lastRefillTime time.Time
	lastAccessTime time.Time
	mu             sync.Mutex
}

// yeni bucket olustur
func NewTokenBucket(capacity float64, refillRate float64) *TokenBucket {
	simdi := time.Now()
	return &TokenBucket{
		capacity:       capacity,
		tokens:         capacity, // ilk basta kova dolu basliyo
		refillRate:     refillRate,
		lastRefillTime: simdi,
		lastAccessTime: simdi,
	}
}

// istek gelince jeton durumuna bakiyoz (lazy refill)
func (b *TokenBucket) Allow() (allowed bool, limit int, remaining int, resetUnix int64, retryAfter int) {
	b.mu.Lock()
	defer b.mu.Unlock()

	suan := time.Now()

	// ne kadar zaman gecti hesapla
	gecenSure := suan.Sub(b.lastRefillTime).Seconds()
	if gecenSure > 0 {
		eklenecekJeton := gecenSure * b.refillRate
		b.tokens = math.Min(b.capacity, b.tokens+eklenecekJeton)
		b.lastRefillTime = suan
	}
	b.lastAccessTime = suan

	limit = int(b.capacity)

	// jeton var mi kontrol et
	if b.tokens >= 1.0 {
		b.tokens -= 1.0
		allowed = true
	} else {
		allowed = false
		// 1 jeton icin kac sn beklemek lazim
		eksikJeton := 1.0 - b.tokens
		beklemeSuresi := math.Ceil(eksikJeton / b.refillRate)
		if beklemeSuresi < 1 {
			beklemeSuresi = 1
		}
		retryAfter = int(beklemeSuresi)
	}

	remaining = int(math.Floor(b.tokens))
	if remaining < 0 {
		remaining = 0
	}

	// kovanin tam dolacagi zaman (unix timestamp)
	fullIcinEksik := b.capacity - b.tokens
	fullSec := fullIcinEksik / b.refillRate
	resetZamani := suan.Add(time.Duration(fullSec * float64(time.Second)))
	resetUnix = resetZamani.Unix()

	return allowed, limit, remaining, resetUnix, retryAfter
}

// son erisim zamanini doner
func (b *TokenBucket) LastAccessTime() time.Time {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.lastAccessTime
}

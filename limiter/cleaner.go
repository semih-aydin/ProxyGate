package limiter

import (
	"log"
	"time"
)

// arkada calisip eski kovalari silen goroutine
func StartCleaner(store *BucketStore, interval time.Duration, ttl time.Duration, stopCh <-chan struct{}) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		log.Printf("[Cleaner] Arka plan temizlik baslatildi (interval: %v, ttl: %v)", interval, ttl)

		for {
			select {
			case <-ticker.C:
				silinenCount := store.Cleanup(ttl)
				if silinenCount > 0 {
					log.Printf("[Cleaner] %d adet inaktif bucket silindi, kalan: %d", silinenCount, store.Count())
				}
			case <-stopCh:
				log.Println("[Cleaner] Temizlik goroutine durduruldu")
				return
			}
		}
	}()
}

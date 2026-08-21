package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	"rate-limited-proxy/config"
	"rate-limited-proxy/limiter"
	"rate-limited-proxy/middleware"
	"rate-limited-proxy/proxy"
)

func main() {
	configPath := flag.String("config", "config.json", "config dosyasi yolu")
	flag.Parse()

	log.Printf("[Main] Config yukleniyor: %s...", *configPath)
	cfg, err := config.LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("[Hata] Config yuklenemedi: %v", err)
	}

	upstreamURL, err := url.Parse(cfg.Server.TargetUpstream)
	if err != nil {
		log.Fatalf("[Hata] Upstream URL patladi: %v", err)
	}

	// store ve arkaplan temizleyiciyi baslat
	store := limiter.NewBucketStore(cfg.RateLimiter.Capacity, cfg.RateLimiter.RefillRatePerSec)
	stopCh := make(chan struct{})

	limiter.StartCleaner(
		store,
		time.Duration(cfg.RateLimiter.CleanupIntervalSec)*time.Second,
		time.Duration(cfg.RateLimiter.BucketTTLSec)*time.Second,
		stopCh,
	)

	// reverse proxy handler ve middleware i bagla
	revProxy := proxy.NewSingleHostProxy(upstreamURL)
	handler := middleware.RateLimitMiddleware(
		store,
		cfg.RateLimiter.IPWhitelist,
		cfg.Server.TrustProxyHeaders,
		revProxy,
	)

	serverAddr := fmt.Sprintf(":%d", cfg.Server.Port)
	server := &http.Server{
		Addr:         serverAddr,
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	serverErrors := make(chan error, 1)

	// sunucuyu goroutine de kaldir
	go func() {
		log.Printf("[Server] Dinliyor: http://localhost%s (Hedef: %s)", serverAddr, cfg.Server.TargetUpstream)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
		}
	}()

	// ctrl+c veya kill sinyali bekle (graceful shutdown)
	shutdownSig := make(chan os.Signal, 1)
	signal.Notify(shutdownSig, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-serverErrors:
		log.Fatalf("[Server Hata] Sunucu acilamadi: %v", err)

	case sig := <-shutdownSig:
		log.Printf("[Server] Kapanma sinyali alindi (%v). Graceful shutdown yapiliyor...", sig)

		// arkaplan goroutine i durdur
		close(stopCh)

		// acik baglantilar icin 10sn bekle
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			log.Printf("[Server Hata] Shutdown basarisiz: %v", err)
			_ = server.Close()
		} else {
			log.Println("[Server] Kapanis tamamlandi, hoscakal!")
		}
	}
}

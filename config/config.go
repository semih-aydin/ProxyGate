package config

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
)

type ServerConfig struct {
	Port              int    `json:"port"`
	TargetUpstream    string `json:"target_upstream"`
	TrustProxyHeaders bool   `json:"trust_proxy_headers"`
}

type RateLimiterConfig struct {
	Capacity           float64  `json:"capacity"`
	RefillRatePerSec   float64  `json:"refill_rate_per_sec"`
	CleanupIntervalSec int      `json:"cleanup_interval_sec"`
	BucketTTLSec       int      `json:"bucket_ttl_sec"`
	IPWhitelist        []string `json:"ip_whitelist"`
}

type Config struct {
	Server      ServerConfig      `json:"server"`
	RateLimiter RateLimiterConfig `json:"rate_limiter"`
}

// json ayarlarini okuyoruz
func LoadConfig(filePath string) (*Config, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("config dosyasi acilamadi: %w", err)
	}
	defer file.Close()

	var cfg Config
	err = json.NewDecoder(file).Decode(&cfg)
	if err != nil {
		return nil, fmt.Errorf("json parse hatasi: %w", err)
	}

	// ayarları kontrol et
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("config patladi: %w", err)
	}

	return &cfg, nil
}

func (c *Config) Validate() error {
	if c.Server.Port <= 0 || c.Server.Port > 65535 {
		return fmt.Errorf("gecersiz port: %d", c.Server.Port)
	}
	if c.Server.TargetUpstream == "" {
		return fmt.Errorf("target_upstream bos olamaz")
	}
	_, err := url.ParseRequestURI(c.Server.TargetUpstream)
	if err != nil {
		return fmt.Errorf("upstream url hatali: %w", err)
	}
	if c.RateLimiter.Capacity <= 0 {
		return fmt.Errorf("capacity 0dan buyuk olmali")
	}
	if c.RateLimiter.RefillRatePerSec <= 0 {
		return fmt.Errorf("refill rate 0dan buyuk olmali")
	}
	if c.RateLimiter.CleanupIntervalSec <= 0 {
		c.RateLimiter.CleanupIntervalSec = 300 // default 5dk
	}
	if c.RateLimiter.BucketTTLSec <= 0 {
		c.RateLimiter.BucketTTLSec = 600 // default 10dk
	}
	return nil
}

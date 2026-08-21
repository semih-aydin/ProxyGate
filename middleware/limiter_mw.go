package middleware

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"

	"rate-limited-proxy/limiter"
)

type RateLimitResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// rate limit middleware katmani
func RateLimitMiddleware(
	store *limiter.BucketStore,
	whitelist []string,
	trustProxyHeaders bool,
	next http.Handler,
) http.Handler {
	// whitelist i map e cevirip hizli bakiyoz
	whiteMap := make(map[string]bool)
	for _, ip := range whitelist {
		whiteMap[strings.TrimSpace(ip)] = true
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clientIP := ExtractClientIP(r, trustProxyHeaders)

		// 1. whitelist kontrolu
		if whiteMap[clientIP] {
			next.ServeHTTP(w, r)
			return
		}

		// 2. bucket a sor
		bucket := store.GetBucket(clientIP)
		allowed, limit, remaining, resetUnix, retryAfter := bucket.Allow()

		// standart headerlar
		w.Header().Set("X-RateLimit-Limit", strconv.Itoa(limit))
		w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(remaining))
		w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(resetUnix, 10))

		// limit asildiysa 429 don
		if !allowed {
			w.Header().Set("Retry-After", strconv.Itoa(retryAfter))
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)

			hataResp := RateLimitResponse{
				Error:   "Too Many Requests",
				Message: fmt.Sprintf("Rate limit exceeded. Try again in %d seconds.", retryAfter),
			}
			_ = json.NewEncoder(w).Encode(hataResp)
			return
		}

		// limit icindeyse proxy et
		next.ServeHTTP(w, r)
	})
}

// client ip sini requestten ceken fonksiyon
func ExtractClientIP(r *http.Request, trustProxy bool) string {
	if trustProxy {
		// x-forwarded-for header varsa ilk ip yi al
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			ipList := strings.Split(xff, ",")
			if len(ipList) > 0 {
				ilkIP := strings.TrimSpace(ipList[0])
				if ilkIP != "" {
					return ilkIP
				}
			}
		}
		if xri := r.Header.Get("X-Real-IP"); xri != "" {
			return strings.TrimSpace(xri)
		}
	}

	// guvenli olan direct remote addr
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return strings.TrimSpace(r.RemoteAddr)
	}
	return host
}

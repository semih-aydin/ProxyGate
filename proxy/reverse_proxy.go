package proxy

import (
	"encoding/json"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
)

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// target url ye istekleri forward eden proxy
func NewSingleHostProxy(targetURL *url.URL) *httputil.ReverseProxy {
	proxy := httputil.NewSingleHostReverseProxy(targetURL)

	// director custom header lar icin
	eskiDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		eskiDirector(req)
		req.Header.Set("Via", "1.1 rate-limited-proxy")
	}

	// hedef sunucu cokukse temiz 502 hatasi don
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		log.Printf("[Proxy Hata] Upstream sunucuya ulasilamadi %s: %v", targetURL.String(), err)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)

		jsonErr := ErrorResponse{
			Error:   "Bad Gateway",
			Message: "Upstream service unavailable",
		}
		_ = json.NewEncoder(w).Encode(jsonErr)
	}

	return proxy
}

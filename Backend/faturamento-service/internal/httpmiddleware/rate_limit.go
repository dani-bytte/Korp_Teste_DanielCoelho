package httpmiddleware

import (
	"encoding/json"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"korp/faturamento-service/internal/apierror"

	"golang.org/x/time/rate"
)

type visitor struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

func RateLimit(maxRequests int, window time.Duration) func(http.Handler) http.Handler {
	if maxRequests <= 0 {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				next.ServeHTTP(w, r)
			})
		}
	}
	if window <= 0 {
		window = time.Minute
	}

	ratePerSecond := rate.Limit(float64(maxRequests) / window.Seconds())
	if ratePerSecond <= 0 {
		ratePerSecond = rate.Limit(1)
	}

	visitors := make(map[string]*visitor)
	var mu sync.Mutex

	go cleanupVisitors(visitors, &mu, window)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := extractClientIP(r)
			limiter := getVisitorLimiter(ip, visitors, &mu, ratePerSecond, maxRequests)

			if !limiter.Allow() {
				requestID := GetRequestID(r.Context())
				SleepUntilMinErrorDuration(r.Context())
				writeRateLimitError(w, requestID)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func cleanupVisitors(visitors map[string]*visitor, mu *sync.Mutex, window time.Duration) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		cutoff := time.Now().Add(-window * 2)

		mu.Lock()
		for ip, v := range visitors {
			if v.lastSeen.Before(cutoff) {
				delete(visitors, ip)
			}
		}
		mu.Unlock()
	}
}

func getVisitorLimiter(
	ip string,
	visitors map[string]*visitor,
	mu *sync.Mutex,
	rateLimit rate.Limit,
	burst int,
) *rate.Limiter {
	mu.Lock()
	defer mu.Unlock()

	v, exists := visitors[ip]
	if !exists {
		limiter := rate.NewLimiter(rateLimit, burst)
		visitors[ip] = &visitor{
			limiter:  limiter,
			lastSeen: time.Now(),
		}
		return limiter
	}

	v.lastSeen = time.Now()
	return v.limiter
}

func extractClientIP(r *http.Request) string {
	if forwardedFor := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); forwardedFor != "" {
		parts := strings.Split(forwardedFor, ",")
		if len(parts) > 0 {
			return strings.TrimSpace(parts[0])
		}
	}

	if realIP := strings.TrimSpace(r.Header.Get("X-Real-Ip")); realIP != "" {
		return realIP
	}

	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil {
		return host
	}

	if strings.TrimSpace(r.RemoteAddr) == "" {
		return "unknown"
	}

	return r.RemoteAddr
}

func writeRateLimitError(w http.ResponseWriter, requestID string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusTooManyRequests)

	_ = json.NewEncoder(w).Encode(apierror.New(
		"RATE_LIMIT_EXCEEDED",
		apierror.MessageForCode("RATE_LIMIT_EXCEEDED"),
		requestID,
	))
}

package api

import (
	"net/http"
	"strconv"
)

// rateLimit is a simple in-memory token-bucket rate limiter keyed by client IP.
// It is intentionally lightweight; production deployments should front the API
// with a proper reverse proxy that handles rate limiting and auth.
type rateLimit struct {
	limit    int
	tokens   map[string]int
	lastSeen map[string]int64
}

// newRateLimit creates a limiter allowing `limit` requests per window.
func newRateLimit(limit int) *rateLimit {
	return &rateLimit{
		limit:    limit,
		tokens:   make(map[string]int),
		lastSeen: make(map[string]int64),
	}
}

// Middleware returns an HTTP middleware that enforces the rate limit.
func (rl *rateLimit) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := r.RemoteAddr
		if fwd := r.Header.Get("X-Forwarded-For"); fwd != "" {
			ip = fwd
		}

		if rl.tokens[ip] >= rl.limit {
			w.Header().Set("Retry-After", "60")
			http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
			return
		}
		rl.tokens[ip]++

		next.ServeHTTP(w, r)
	})
}

// corsMiddleware sets permissive CORS headers for browser clients.
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// parseLimit extracts a limit query parameter clamped to [1, max].
func parseLimit(r *http.Request, max int, defaultVal int) int {
	raw := r.URL.Query().Get("limit")
	if raw == "" {
		return defaultVal
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		return defaultVal
	}
	if n > max {
		return max
	}
	return n
}

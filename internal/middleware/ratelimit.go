package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/Morgrace/notepad-backend-with-golang/internal/utils"
)

type visitor struct {
	lastSeen time.Time
	count    int
}

var (
	visitors = make(map[string]*visitor)
	mu       sync.RWMutex
)

// Simple rate limiter (requests per minute per IP)
func RateLimit(requestsPerMinute int) func(http.Handler) http.Handler {
	// Cleanup old visitors every minute
	go cleanupVisitors()

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := r.RemoteAddr

			mu.Lock()
			v, exists := visitors[ip]

			if !exists {
				visitors[ip] = &visitor{lastSeen: time.Now(), count: 1}
				mu.Unlock()
				next.ServeHTTP(w, r)
				return
			}

			// Reset count if last request was over a minute ago
			if time.Since(v.lastSeen) > time.Minute {
				v.count = 1
				v.lastSeen = time.Now()
				mu.Unlock()
				next.ServeHTTP(w, r)
				return
			}

			// Check if rate limit exceeded
			if v.count >= requestsPerMinute {
				mu.Unlock()
				utils.Error(w, http.StatusTooManyRequests, "Rate limit exceeded. Please try again later.")
				return
			}

			v.count++
			v.lastSeen = time.Now()
			mu.Unlock()

			next.ServeHTTP(w, r)
		})
	}
}

func cleanupVisitors() {
	for {
		time.Sleep(time.Minute)
		mu.Lock()
		for ip, v := range visitors {
			if time.Since(v.lastSeen) > 3*time.Minute {
				delete(visitors, ip)
			}
		}
		mu.Unlock()
	}
}

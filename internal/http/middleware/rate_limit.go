package middleware

import (
	"net"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

type visitor struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}


type RateLimiter struct {
	limit    rate.Limit
	burst    int
	ttl      time.Duration
	mu       sync.Mutex
	visitors map[string]*visitor
}


func NewRateLimiter(rps float64, burst int, ttl time.Duration) *RateLimiter {
	if rps <= 0 {
		rps = 10
	}
	if burst <= 0 {
		burst = int(rps)
	}
	if ttl <= 0 {
		ttl = 5 * time.Minute
	}

	rl := &RateLimiter{
		limit:    rate.Limit(rps),
		burst:    burst,
		ttl:      ttl,
		visitors: make(map[string]*visitor),
	}

	go rl.cleanupLoop()
	return rl
}


func (r *RateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		key := clientIP(c.ClientIP())
		limiter := r.getVisitor(key)

		if !limiter.Allow() {
			c.AbortWithStatusJSON(429, gin.H{
				"success": false,
				"message": "too many requests",
			})
			return
		}

		c.Next()
	}
}

func (r *RateLimiter) getVisitor(key string) *rate.Limiter {
	r.mu.Lock()
	defer r.mu.Unlock()

	if v, exists := r.visitors[key]; exists {
		v.lastSeen = time.Now()
		return v.limiter
	}

	limiter := rate.NewLimiter(r.limit, r.burst)
	r.visitors[key] = &visitor{limiter: limiter, lastSeen: time.Now()}
	return limiter
}

func (r *RateLimiter) cleanupLoop() {
	ticker := time.NewTicker(r.ttl)
	defer ticker.Stop()

	for range ticker.C {
		cutoff := time.Now().Add(-r.ttl)

		r.mu.Lock()
		for key, v := range r.visitors {
			if v.lastSeen.Before(cutoff) {
				delete(r.visitors, key)
			}
		}
		r.mu.Unlock()
	}
}

func clientIP(raw string) string {
	parsed := net.ParseIP(raw)
	if parsed == nil {
		return "unknown"
	}
	if ipv4 := parsed.To4(); ipv4 != nil {
		return ipv4.String()
	}
	return parsed.String()
}

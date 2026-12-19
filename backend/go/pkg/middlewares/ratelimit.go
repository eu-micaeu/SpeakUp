package middlewares

import (
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type rateLimitEntry struct {
	count   int
	resetAt time.Time
}

type rateLimiter struct {
	mu          sync.Mutex
	entries     map[string]*rateLimitEntry
	limit       int
	window      time.Duration
	lastCleanup time.Time
}

func newRateLimiter(limit int, window time.Duration) *rateLimiter {
	return &rateLimiter{
		entries:     make(map[string]*rateLimitEntry),
		limit:       limit,
		window:      window,
		lastCleanup: time.Now(),
	}
}

func (rl *rateLimiter) allow(key string, now time.Time) (bool, time.Duration) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	if now.Sub(rl.lastCleanup) > rl.window {
		for k, entry := range rl.entries {
			if now.After(entry.resetAt) {
				delete(rl.entries, k)
			}
		}
		rl.lastCleanup = now
	}

	entry, exists := rl.entries[key]
	if !exists || now.After(entry.resetAt) {
		rl.entries[key] = &rateLimitEntry{
			count:   1,
			resetAt: now.Add(rl.window),
		}
		return true, 0
	}

	if entry.count >= rl.limit {
		retryAfter := time.Until(entry.resetAt)
		if retryAfter < 0 {
			retryAfter = time.Second
		}
		return false, retryAfter
	}

	entry.count++
	return true, 0
}

// RateLimitByIP limits requests per client IP within the given window.
func RateLimitByIP(limit int, window time.Duration) gin.HandlerFunc {
	rl := newRateLimiter(limit, window)
	return func(c *gin.Context) {
		key := "ip:" + c.ClientIP()
		allowed, retryAfter := rl.allow(key, time.Now())
		if !allowed {
			c.Header("Retry-After", fmt.Sprintf("%d", int(retryAfter.Seconds())+1))
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "Muitas requisições. Tente novamente em alguns instantes.",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}

// RateLimitByUserOrIP limits requests per authenticated user_id (falling back to client IP).
func RateLimitByUserOrIP(limit int, window time.Duration) gin.HandlerFunc {
	rl := newRateLimiter(limit, window)
	return func(c *gin.Context) {
		key := GetUserIDFromContext(c)
		if key != "" {
			key = "user:" + key
		} else {
			key = "ip:" + c.ClientIP()
		}
		allowed, retryAfter := rl.allow(key, time.Now())
		if !allowed {
			c.Header("Retry-After", fmt.Sprintf("%d", int(retryAfter.Seconds())+1))
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "Limite de requisições atingido. Aguarde um momento antes de tentar novamente.",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}

package rest

import (
	"log/slog"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// Password guessing limit, per client address: a burst of passwordBurst
// requests, then one more every passwordRefill.
const (
	passwordBurst  = 5
	passwordRefill = 6 * time.Second // 10 a minute
)

type bucket struct {
	tokens float64
	seen   time.Time
}

// rateLimiter is a token bucket per key. It lives in memory, so every instance
// counts on its own; running several needs a shared store or a gateway limit.
type rateLimiter struct {
	mu      sync.Mutex
	buckets map[string]*bucket
	swept   time.Time
	now     func() time.Time
}

func newRateLimiter(now func() time.Time) *rateLimiter {
	return &rateLimiter{buckets: map[string]*bucket{}, swept: now(), now: now}
}

func (l *rateLimiter) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	// A bucket idle this long is full again, so forgetting it changes nothing.
	if full := passwordBurst * passwordRefill; now.Sub(l.swept) >= full {
		for k, b := range l.buckets {
			if now.Sub(b.seen) >= full {
				delete(l.buckets, k)
			}
		}
		l.swept = now
	}
	b := l.buckets[key]
	if b == nil {
		b = &bucket{tokens: passwordBurst, seen: now}
		l.buckets[key] = b
	}
	b.tokens = min(passwordBurst, b.tokens+float64(now.Sub(b.seen))/float64(passwordRefill))
	b.seen = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

// limit answers 429 once a client has used up its attempts. It is keyed by the
// connection address: forwarding headers can be forged by the client.
func (l *rateLimiter) limit() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !l.allow(c.RemoteIP()) {
			slog.Warn("rate limited", "path", c.FullPath(), "ip", c.RemoteIP())
			c.Header("Retry-After", strconv.Itoa(int(passwordRefill.Seconds())))
			abortError(c, http.StatusTooManyRequests, "Too many attempts, please wait a moment and try again")
			return
		}
		c.Next()
	}
}

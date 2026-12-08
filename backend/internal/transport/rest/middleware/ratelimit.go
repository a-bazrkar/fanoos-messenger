package middleware

import (
	"context"
	"sync"
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore/transport"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

// Limit is a token bucket. Rate is events per second.
// A non-positive Rate does not limit. Burst below 1 is treated as 1.
type Limit struct {
	Rate  float64
	Burst int
}

// RateLimit limits one route.
// Each call owns its own buckets, keyed by c.ClientIP, so two routes do not share a rate.
// With Gin's default trusted-proxy list, X-Forwarded-For or X-Real-IP is the key when present.
// Otherwise the key is the TCP peer address.
// An IP is dropped after it has been idle long enough for its bucket to refill.
// That wait is at least one second and at most one hour. A later request does the removal.
// A nil logger writes nothing. Rejection aborts with rate_limit.exceeded and the computed wait.
func RateLimit(log logger.Logger, limit Limit) gin.HandlerFunc {
	if log == nil {
		log = logger.Nop()
	}
	if limit.Rate <= 0 {
		return func(c *gin.Context) {
			if c != nil {
				c.Next()
			}
		}
	}
	table := &ipTable{
		limiters: map[string]*ipLimiter{},
		idle:     idleAfter(limit),
	}
	return func(c *gin.Context) {
		if c == nil {
			return
		}
		allowed, wait := table.allow(clientIP(c), limit, time.Now())
		if !allowed {
			transport.AbortWithError(c, log, errcore.New(requestContext(c), errs.RateLimitExceededKey).WithRetryAfter(wait))
			return
		}
		c.Next()
	}
}

func clientIP(c *gin.Context) string {
	if c == nil || c.Request == nil {
		return ""
	}
	return c.ClientIP()
}

func requestContext(c *gin.Context) context.Context {
	if c == nil || c.Request == nil {
		return nil
	}
	return c.Request.Context()
}

type ipLimiter struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

type ipTable struct {
	mu        sync.Mutex
	limiters  map[string]*ipLimiter
	idle      time.Duration
	lastSweep time.Time
}

func idleAfter(limit Limit) time.Duration {
	burst := limit.Burst
	if burst < 1 {
		burst = 1
	}
	seconds := float64(burst) / limit.Rate
	if seconds <= 0 || seconds > float64(time.Hour/time.Second) {
		return time.Hour
	}
	idle := time.Duration(seconds * float64(time.Second))
	if idle < time.Second {
		return time.Second
	}
	return idle
}

func (t *ipTable) allow(ip string, limit Limit, now time.Time) (bool, int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.lastSweep.IsZero() || now.Sub(t.lastSweep) >= t.idle {
		t.lastSweep = now
		for key, entry := range t.limiters {
			if now.Sub(entry.lastSeen) >= t.idle {
				delete(t.limiters, key)
			}
		}
	}
	entry := t.limiters[ip]
	if entry == nil {
		burst := limit.Burst
		if burst < 1 {
			burst = 1
		}
		entry = &ipLimiter{limiter: rate.NewLimiter(rate.Limit(limit.Rate), burst)}
		t.limiters[ip] = entry
	}
	entry.lastSeen = now
	reservation := entry.limiter.Reserve()
	delay := reservation.Delay()
	if delay > 0 {
		reservation.Cancel()
		ms := int(delay.Milliseconds())
		if ms < 1 {
			ms = 1
		}
		return false, ms
	}
	return true, 0
}

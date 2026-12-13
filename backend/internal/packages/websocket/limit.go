package websocket

import (
	"errors"

	"golang.org/x/time/rate"
)

// Limit is a token bucket. Rate is events per second.
// A non-positive Rate does not limit. Burst below 1 is treated as 1.
type Limit struct {
	Rate  float64
	Burst int
}

// Allow checks the per-connection rate limit bucket for key.
func (c *Conn) Allow(key string, limit Limit) (bool, int) {
	if c == nil {
		return false, 0
	}
	if limit.Rate <= 0 {
		return true, 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.limiters == nil {
		c.limiters = map[string]*rate.Limiter{}
	}
	limiter := c.limiters[key]
	if limiter == nil {
		burst := limit.Burst
		if burst < 1 {
			burst = 1
		}
		limiter = rate.NewLimiter(rate.Limit(limit.Rate), burst)
		c.limiters[key] = limiter
	}
	reservation := limiter.Reserve()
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

type loggedError struct{ error }

func (e loggedError) Unwrap() error { return e.error }

func (loggedError) alreadyLogged() {}

type logMark interface{ alreadyLogged() }

func isLogged(err error) bool {
	var mark logMark
	return errors.As(err, &mark)
}

// MarkLogged wraps err so connection error handling skips a second classify.Log.
func MarkLogged(err error) error {
	if err == nil {
		return nil
	}
	return loggedError{err}
}

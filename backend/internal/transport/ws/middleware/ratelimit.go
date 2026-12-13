package middleware

import (
	"strconv"
	"sync/atomic"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/websocket"
)

var limiterSeq atomic.Uint64

// RateLimit limits one connection.
// The bucket is per RateLimit instance and per method, so two methods do not
// share a rate and a router limit stays separate from a method limit.
func RateLimit(limit websocket.Limit) websocket.Middleware {
	if limit.Rate <= 0 {
		return func(next websocket.Handler) websocket.Handler { return next }
	}
	id := strconv.FormatUint(limiterSeq.Add(1), 10)
	return func(next websocket.Handler) websocket.Handler {
		return func(c *websocket.Context) (any, error) {
			keys := c.ErrorKeys()
			allowed, wait := c.Conn.Allow(id+"|"+c.Method(), limit)
			if !allowed {
				return nil, errcore.New(c.Context, keys.RateLimited).WithRetryAfter(wait)
			}
			return next(c)
		}
	}
}

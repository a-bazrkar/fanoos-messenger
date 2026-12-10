package wsmw

import (
	"strconv"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/websocket"
)

// RateLimit limits one connection.
// The bucket is per method, so two methods do not share a global rate.
// A router limit and a method limit both run when both are installed.
func RateLimit(limit websocket.Limit) websocket.Middleware {
	if limit.Rate <= 0 {
		return func(next websocket.Handler) websocket.Handler { return next }
	}
	return func(next websocket.Handler) websocket.Handler {
		return func(c *websocket.Context) (any, error) {
			keys := c.ErrorKeys()
			if c == nil || c.Conn == nil {
				return nil, errcore.New(contextOf(c), keys.InvalidMessage)
			}
			allowed, wait := c.Conn.Allow(limitKey(c.Method(), limit), limit)
			if !allowed {
				return nil, errcore.New(c.Context, keys.RateLimited).WithRetryAfter(wait)
			}
			return next(c)
		}
	}
}

func limitKey(method string, limit websocket.Limit) string {
	return method + "|" + strconv.FormatFloat(limit.Rate, 'g', -1, 64) + "|" + strconv.Itoa(limit.Burst)
}

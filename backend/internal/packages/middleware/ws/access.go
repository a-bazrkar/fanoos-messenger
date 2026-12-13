package wsmw

import (
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore/classify"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/websocket"
)

// Access writes one log line after the handler returns.
func Access(log logger.Logger) websocket.Middleware {
	if log == nil {
		log = logger.Nop()
	}
	return func(next websocket.Handler) websocket.Handler {
		return func(c *websocket.Context) (any, error) {
			start := time.Now()
			result, err := next(c)
			ev := log.WithLevel(logger.Info)
			if err != nil {
				ev = log.WithLevel(logger.Warn)
				class := classify.Classify(err)
				ev = ev.Int64("error_code", int64(class.Code)).Str("error_key", string(class.Key))
			}
			ev = ev.Str("type", methodOf(c)).Str("latency", time.Since(start).String())
			if c != nil && c.Conn != nil {
				ev = ev.Str("connection_id", c.Conn.ID()).Int64("user_id", c.Conn.UserID().Int64())
			}
			ev.Msg("websocket request")
			return result, err
		}
	}
}

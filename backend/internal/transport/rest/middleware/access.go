package middleware

import (
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/gin-gonic/gin"
)

// Access logs one line for each request after the handler returns.
func Access(log logger.Logger) gin.HandlerFunc {
	if log == nil {
		log = logger.Nop()
	}
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		status := c.Writer.Status()
		level := logger.Info
		if status >= 500 {
			level = logger.Error
		}
		ev := log.WithLevel(level).
			Str("method", c.Request.Method).
			Str("path", c.Request.URL.Path).
			Int64("status", int64(status)).
			Int64("latency_ms", time.Since(start).Milliseconds())
		if id, ok := errcore.RequestID(c.Request.Context()); ok {
			ev = ev.Str("request_id", id)
		}
		ev.Msg("request")
	}
}

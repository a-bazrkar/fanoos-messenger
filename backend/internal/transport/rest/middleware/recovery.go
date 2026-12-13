package middleware

import (
	"runtime/debug"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore/classify"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore/recovery"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore/transport"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/gin-gonic/gin"
)

// Recovery returns Gin's official recovery middleware.
// The nil writer skips Gin's own logger. The panic is logged once through the application logger.
// A body that was already written is left unchanged.
func Recovery(log logger.Logger) gin.HandlerFunc {
	if log == nil {
		log = logger.Nop()
	}
	return gin.CustomRecoveryWithWriter(nil, func(c *gin.Context, recovered any) {
		class := recovery.Report(log, recovered, debug.Stack(), c.Request.Context(), classify.Scope{
			Transport: "http",
			Component: "gin",
			Method:    c.Request.Method,
			Path:      c.Request.URL.Path,
		})
		if c.Writer.Written() {
			c.Abort()
			return
		}
		transport.WriteHTTPError(c, class)
	})
}

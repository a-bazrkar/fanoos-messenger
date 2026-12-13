package middleware

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore/transport"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/gin-gonic/gin"
)

// Errors writes a leftover Gin error after the handler returns.
// AbortWithError from a handler marks the error handled, so this does not log it again.
func Errors(log logger.Logger) gin.HandlerFunc {
	if log == nil {
		log = logger.Nop()
	}
	return func(c *gin.Context) {
		c.Next()
		if c.Writer.Written() || len(c.Errors) == 0 {
			return
		}
		transport.AbortWithError(c, log, c.Errors.Last().Err)
	}
}

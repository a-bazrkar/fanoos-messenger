package transport

import (
	"context"

	"github.com/a-bazrkar/love-backend-go/internal/packages/errcore/classify"
	"github.com/a-bazrkar/love-backend-go/internal/packages/logger"
	"github.com/gin-gonic/gin"
)

const contextHandledKey = "errcore.transport.handled"

// AbortWithError classifies err, logs it once through log, writes the public JSON body, and aborts.
// A nil log writes nothing. A second call on the same request does not log again and does not replace a written body.
func AbortWithError(c *gin.Context, log logger.Logger, err error) {
	if c == nil || err == nil {
		return
	}
	class := classify.Classify(err)
	if !isHandled(c) {
		markHandled(c)
		classify.Log(log, class, requestContext(c), httpScope(c))
	}
	WriteHTTPError(c, class)
}

// WriteHTTPError writes the public JSON error and aborts the request.
// It does not log. Recovery uses it after the panic has already been logged.
// A response that has already been written is left unchanged.
func WriteHTTPError(c *gin.Context, class classify.Classification) {
	if c == nil {
		return
	}
	if c.Writer.Written() {
		c.Abort()
		return
	}
	class = maskInternal(prepare(class))
	c.AbortWithStatusJSON(class.HTTPStatus, HTTPBody{Error: publicReady(class)})
}

// httpScope names this write as HTTP. Method and path come from the request.
func httpScope(c *gin.Context) classify.Scope {
	scope := classify.Scope{Transport: "http", Component: "http"}
	if c == nil || c.Request == nil {
		return scope
	}
	scope.Method = c.Request.Method
	if c.Request.URL != nil {
		scope.Path = c.Request.URL.Path
	}
	return scope
}

// requestContext returns the request context, or Background when the request has none.
func requestContext(c *gin.Context) context.Context {
	if c == nil || c.Request == nil {
		return context.Background()
	}
	if c.Request.Context() == nil {
		return context.Background()
	}
	return c.Request.Context()
}

// isHandled reports whether this request already logged an error.
func isHandled(c *gin.Context) bool {
	v, ok := c.Get(contextHandledKey)
	if !ok {
		return false
	}
	handled, ok := v.(bool)
	return ok && handled
}

// markHandled records that this request already logged an error.
func markHandled(c *gin.Context) {
	c.Set(contextHandledKey, true)
}

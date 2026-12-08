package transport

import (
	"context"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore/classify"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/gin-gonic/gin"
)

// AbortWithError classifies err, logs it once through log, writes the public JSON body, and aborts.
// A nil log writes nothing. A second call on the same request does not log again and does not replace a written body.
func AbortWithError(ginCtx *gin.Context, log logger.Logger, err error) {
	if ginCtx == nil || err == nil {
		return
	}

	class := classify.Classify(err)

	// Log once per request, then write the public body.
	if !isHandled(ginCtx) {
		ginCtx.Set(contextHandledKey, true)
		classify.Log(log, class, requestContext(ginCtx), httpScope(ginCtx))
	}
	WriteHTTPError(ginCtx, class)
}

// WriteHTTPError writes the public JSON error and aborts the request.
// It does not log. Recovery uses it after the panic has already been logged.
// A response that has already been written is left unchanged.
func WriteHTTPError(ginCtx *gin.Context, class classify.Classification) {
	if ginCtx == nil {
		return
	}

	// Leave an already-written response alone.
	if ginCtx.Writer.Written() {
		ginCtx.Abort()
		return
	}

	class = maskInternal(prepare(class))
	ginCtx.AbortWithStatusJSON(class.HTTPStatus, HTTPBody{Error: publicReady(class)})
}

// httpScope names this write as HTTP. Method and path come from the request.
func httpScope(ginCtx *gin.Context) classify.Scope {
	scope := classify.Scope{Transport: "http", Component: "http"}
	if ginCtx == nil || ginCtx.Request == nil {
		return scope
	}
	scope.Method = ginCtx.Request.Method
	if ginCtx.Request.URL != nil {
		scope.Path = ginCtx.Request.URL.Path
	}
	return scope
}

// requestContext returns the request context, or Background when the request has none.
func requestContext(ginCtx *gin.Context) context.Context {
	if ginCtx == nil || ginCtx.Request == nil {
		return context.Background()
	}
	if ginCtx.Request.Context() == nil {
		return context.Background()
	}
	return ginCtx.Request.Context()
}

// isHandled reports whether this request already logged an error.
func isHandled(ginCtx *gin.Context) bool {
	v, ok := ginCtx.Get(contextHandledKey)
	if !ok {
		return false
	}
	handled, ok := v.(bool)
	return ok && handled
}

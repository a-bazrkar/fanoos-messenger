package classify

import (
	"context"

	"github.com/a-bazrkar/love-backend-go/internal/packages/errcore"
	"github.com/a-bazrkar/love-backend-go/internal/packages/logger"
)

// loggerLevel maps a definition level onto the logging library. An unknown level is Error.
func loggerLevel(level errcore.LogLevel) logger.Level {
	switch level {
	case errcore.LogDebug:
		return logger.Debug
	case errcore.LogInfo:
		return logger.Info
	case errcore.LogWarn:
		return logger.Warn
	case errcore.LogError:
		return logger.Error
	default:
		return logger.Error
	}
}

// Log writes one structured event for a classification. The client never sees this line.
// A field is taken from the operation captured when the error was built, then from ctx.
// scope.Method and scope.Path replace both. scope also supplies transport and component.
// A classification that should not be logged, a nil logger, or a disabled level writes nothing.
// Classify does not call Log.
func Log(log logger.Logger, class Classification, ctx context.Context, scope Scope) {
	if !class.ShouldLog || log == nil {
		return
	}
	ev := log.WithLevel(loggerLevel(class.LogLevel))
	ev.Int64("error_code", int64(class.Code))
	ev.Str("error_key", string(class.Key))
	ev.Str("error_category", class.Category.Name())
	if class.Cause != nil {
		ev.Err(class.Cause)
	}
	if id := firstString(class.Operation.RequestID, ctxString(errcore.RequestID(ctx))); id != "" {
		ev.Str("request_id", id)
	}
	if id := firstString(class.Operation.TraceID, ctxString(errcore.TraceID(ctx))); id != "" {
		ev.Str("trace_id", id)
	}
	if class.Operation.HasUserID {
		ev.Int64("user_id", class.Operation.UserID)
	} else if id, ok := errcore.UserID(ctx); ok {
		ev.Int64("user_id", id)
	}
	if class.Operation.HasConversationID {
		ev.Int64("conversation_id", class.Operation.ConversationID)
	} else if id, ok := errcore.ConversationID(ctx); ok {
		ev.Int64("conversation_id", id)
	}
	if id := firstString(class.Operation.ConnectionID, ctxString(errcore.ConnectionID(ctx))); id != "" {
		ev.Str("connection_id", id)
	}
	if scope.Transport != "" {
		ev.Str("transport", scope.Transport)
	}
	if scope.Component != "" && scope.Component != scope.Transport {
		ev.Str("component", scope.Component)
	}
	if method := firstString(scope.Method, firstString(class.Operation.Method, ctxString(errcore.Method(ctx)))); method != "" {
		ev.Str("method", method)
	}
	if path := firstString(scope.Path, firstString(class.Operation.Path, ctxString(errcore.Path(ctx)))); path != "" {
		ev.Str("path", path)
	}
	if len(class.Metadata) > 0 {
		ev.Interface("metadata", class.Metadata)
	}
	if class.Stack != "" {
		ev.Str("stack", class.Stack)
	}
	ev.Bool("alert", class.ShouldAlert)
	if class.RetrySend == errcore.SendServerOnly || class.RetrySend == errcore.SendClientAndServer {
		ev.Bool("retryable", class.Retryable)
		if class.RetryAfterMs > 0 {
			ev.Int64("retry_after_ms", int64(class.RetryAfterMs))
		}
	}
	ev.Msg("error")
}

func firstString(primary, fallback string) string {
	if primary != "" {
		return primary
	}
	return fallback
}

func ctxString(v string, _ bool) string {
	return v
}

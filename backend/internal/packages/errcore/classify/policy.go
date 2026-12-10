package classify

import (
	"context"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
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

	event := log.WithLevel(loggerLevel(class.LogLevel))

	// Base identity fields for the error.
	event.Int64("error_code", int64(class.Code))
	event.Str("error_key", string(class.Key))
	event.Str("error_category", class.Category.Name())
	if class.Cause != nil {
		event.Err(class.Cause)
	}

	// Prefer ids captured on the operation, then fall back to ctx values.
	requestID, _ := errcore.RequestID(ctx)
	if id := firstString(class.Operation.RequestID, requestID); id != "" {
		event.Str("request_id", id)
	}
	traceID, _ := errcore.TraceID(ctx)
	if id := firstString(class.Operation.TraceID, traceID); id != "" {
		event.Str("trace_id", id)
	}
	if class.Operation.HasUserID {
		event.Int64("user_id", class.Operation.UserID)
	} else if id, ok := errcore.UserID(ctx); ok {
		event.Int64("user_id", id)
	}
	if class.Operation.HasConversationID {
		event.Int64("conversation_id", class.Operation.ConversationID)
	} else if id, ok := errcore.ConversationID(ctx); ok {
		event.Int64("conversation_id", id)
	}
	connectionID, _ := errcore.ConnectionID(ctx)
	if id := firstString(class.Operation.ConnectionID, connectionID); id != "" {
		event.Str("connection_id", id)
	}

	// Scope labels for transport and route.
	if scope.Transport != "" {
		event.Str("transport", scope.Transport)
	}
	if scope.Component != "" && scope.Component != scope.Transport {
		event.Str("component", scope.Component)
	}
	methodValue, _ := errcore.Method(ctx)
	if method := firstString(scope.Method, firstString(class.Operation.Method, methodValue)); method != "" {
		event.Str("method", method)
	}
	pathValue, _ := errcore.Path(ctx)
	if path := firstString(scope.Path, firstString(class.Operation.Path, pathValue)); path != "" {
		event.Str("path", path)
	}

	// Optional detail fields (server-only bag; never confuse with client metadata).
	if len(class.ServerMetadata) > 0 {
		event.Interface("metadata", class.ServerMetadata)
	}
	if class.Stack != "" {
		event.Str("stack", class.Stack)
	}
	event.Bool("alert", class.ShouldAlert)
	if class.RetrySend == errcore.SendServerOnly || class.RetrySend == errcore.SendClientAndServer {
		event.Bool("retryable", class.Retryable)
		if class.RetryAfterMs > 0 {
			event.Int64("retry_after_ms", int64(class.RetryAfterMs))
		}
	}
	event.Msg("error")
}

func firstString(primary, fallback string) string {
	if primary != "" {
		return primary
	}
	return fallback
}

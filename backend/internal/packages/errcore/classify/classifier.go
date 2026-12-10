package classify

import (
	stderrors "errors"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
)

// Classify maps any error to a public classification.
// A nil error returns a zero classification and is not logged.
// Unknown errors use the internal.unexpected_error definition.
func Classify(err error) Classification {
	if err == nil {
		return Classification{}
	}
	var app *errcore.Error
	if !stderrors.As(err, &app) || app == nil {
		return fromDefinition(errcore.Fallback(), err, nil, nil, errcore.Operation{})
	}
	op := app.Operation()
	def, ok := errcore.Lookup(app.Key)
	if !ok {
		serverMetadata := make(map[string]any, len(app.ServerMetadata)+1)
		for k, v := range app.ServerMetadata {
			serverMetadata[k] = v
		}
		serverMetadata["unregistered_code"] = string(app.Key)
		return fromDefinition(errcore.Fallback(), err, serverMetadata, app.ClientMetadata, op)
	}
	return fromDefinition(def, err, app.ServerMetadata, app.ClientMetadata, op)
}

// fromDefinition copies the public contract and the log fields off def.
// ShouldLog is set because Classify is only called with a non-nil error.
func fromDefinition(def errcore.Definition, cause error, serverMetadata map[string]any, clientMetadata map[string]any, op errcore.Operation) Classification {
	return Classification{
		Code:               def.Code,
		Key:                def.Key,
		Category:           def.Category,
		Message:            def.Message,
		HTTPStatus:         def.HTTPStatus,
		LogLevel:           def.LogLevel,
		ShouldLog:          true,
		ShouldAlert:        def.ShouldAlert,
		Retryable:          def.Retryable,
		RetrySend:          def.RetrySend,
		RetryAfterMs:       retryAfter(def, cause),
		Socket:             def.Socket,
		CloseCode:          def.CloseCode,
		KeepOriginalStatus: def.KeepsOriginalStatus(),
		Cause:              cause,
		ServerMetadata:     serverMetadata,
		ClientMetadata:     clientMetadata,
		Operation:          op,
	}
}

// retryAfter resolves the wait in milliseconds.
// SendNone yields 0. A positive definition wait wins. Otherwise a rate-limit category uses Error.RetryAfter.
func retryAfter(def errcore.Definition, cause error) int {
	if def.RetrySend == errcore.SendNone {
		return 0
	}
	if def.RetryAfter > 0 {
		return def.RetryAfter
	}
	if !def.Category.HasRateLimit() {
		return 0
	}
	var app *errcore.Error
	if !stderrors.As(cause, &app) || app == nil {
		return 0
	}
	return app.RetryAfter()
}

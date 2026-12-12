package transport

import "github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"

const (
	// closeReasonLimit is the WebSocket control-frame budget for a close reason.
	closeReasonLimit = 123

	// EventTypeError is the application-level WebSocket error event type.
	EventTypeError = "error"

	// contextHandledKey marks that a Gin request already logged an error.
	contextHandledKey = "errcore.transport.handled"

	// CloseCodePanic is the private-use close code for a recovered panic.
	CloseCodePanic = errcore.CloseCodePanic
)

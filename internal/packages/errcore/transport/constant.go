package transport

const (
	// closeReasonLimit is the WebSocket control-frame budget for a close reason.
	closeReasonLimit = 123

	// EventTypeError is the application-level WebSocket error event type.
	EventTypeError = "error"

	// contextHandledKey marks that a Gin request already logged an error.
	contextHandledKey = "errcore.transport.handled"
)

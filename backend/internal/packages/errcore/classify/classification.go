package classify

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
)

// Classification is the transport-neutral result of inspecting an error.
// Message and ClientMetadata are safe for clients.
// Cause, ServerMetadata, and Stack are for logs.
type Classification struct {
	Code       errcore.Code
	Key        errcore.Key
	Category   errcore.Category
	Message    string
	HTTPStatus int

	LogLevel     errcore.LogLevel
	ShouldLog    bool
	ShouldAlert  bool
	Retryable    bool
	RetrySend    errcore.RetrySend
	RetryAfterMs int

	// Socket and CloseCode are copied from the definition.
	// The WebSocket transport reads them. Classify does not open or close a connection.
	Socket             errcore.SocketPolicy
	CloseCode          int
	KeepOriginalStatus bool

	Cause          error
	ServerMetadata map[string]any
	ClientMetadata map[string]any
	Stack          string
	Operation      errcore.Operation
}

// Scope identifies where a log event came from.
// Method and Path are the HTTP verb and path, or the WebSocket message type.
// Empty fields are omitted. A set Method replaces the method stored on the operation.
type Scope struct {
	Transport string
	Component string
	Method    string
	Path      string
}

// MetricKey is the low-cardinality set suitable for a counter label.
// User, request, and conversation identifiers are intentionally absent.
type MetricKey struct {
	Code      string
	Category  string
	Transport string
}

// MetricKey returns labels for a future counter. transport is supplied by the caller.
func (c Classification) MetricKey(transport string) MetricKey {
	return MetricKey{
		Code:      string(c.Key),
		Category:  c.Category.Name(),
		Transport: transport,
	}
}

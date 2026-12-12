package errcore

// LogLevel is the severity stored on a definition.
// The classifier maps it to the logging library.
type LogLevel string

const (
	LogDebug LogLevel = "debug"
	LogInfo  LogLevel = "info"
	LogWarn  LogLevel = "warn"
	LogError LogLevel = "error"
)

// SocketPolicy tells the WebSocket transport how to present one error.
// It is a plain string so this package does not import Gorilla.
type SocketPolicy string

const (
	// sendEvent sends an application-level error event and leaves the connection open.
	// Def selects this policy. Callers do not set it. CloseSocket replaces it.
	sendEvent SocketPolicy = "event"
	// CloseWithoutEvent closes the connection and does not send an error event.
	CloseWithoutEvent SocketPolicy = "close"
	// CloseWithEvent sends an error event and then closes the connection.
	CloseWithEvent SocketPolicy = "event_close"
)

// RetrySend decides where retryable and retry_after_ms are written.
type RetrySend string

const (
	// SendNone writes retry fields nowhere.
	// Def selects this policy. SetRetryable replaces it.
	SendNone RetrySend = "none"
	// SendServerOnly writes retry fields on the log line.
	SendServerOnly RetrySend = "server"
	// SendClientAndServer writes retry fields on the log line and in the client JSON.
	SendClientAndServer RetrySend = "client_server"
)

const (
	// InternalUnexpectedErrorCode is the numeric code for an unrecognized failure.
	InternalUnexpectedErrorCode Code = 10161
	// InternalPanicRecoveredCode is the numeric code for a recovered panic.
	InternalPanicRecoveredCode Code = 10162

	// InternalUnexpectedErrorKey is the public key for an unrecognized failure.
	InternalUnexpectedErrorKey Key = "internal.unexpected_error"
	// InternalPanicRecoveredKey is the public key for a recovered panic.
	InternalPanicRecoveredKey Key = "internal.panic_recovered"

	// CloseCodePanic is the private-use close code for a recovered panic.
	// Pump recovery uses it. It is not a category close code.
	CloseCodePanic = 4000

	// HTTPStatusMin and HTTPStatusMax are the inclusive HTTP error status range.
	HTTPStatusMin = 400
	HTTPStatusMax = 599

	// WebSocketCloseCodeMin and WebSocketCloseCodeMax are the private-use close range.
	WebSocketCloseCodeMin = 4000
	WebSocketCloseCodeMax = 4999

	// AppErrorCodeMin and AppErrorCodeMax are the inclusive application error code range.
	AppErrorCodeMin Code = 10000
	AppErrorCodeMax Code = 19999

	// MaxStackFrames is how many caller frames captureFrames keeps.
	MaxStackFrames = 32
	// MaxPanicStackLines is how many panic stack lines splitStack keeps.
	MaxPanicStackLines = 64
)

type ctxKey int

const (
	keyRequestID ctxKey = iota
	keyTraceID
	keyUserID
	keyConversationID
	keyConnectionID
	keyMethod
	keyPath
)

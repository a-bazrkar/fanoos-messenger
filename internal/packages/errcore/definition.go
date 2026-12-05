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

// CloseCodePanic is the private-use close code for a recovered panic.
// It is not derived from an HTTP status. WSCloseCode never returns it.
const CloseCodePanic = 4000

// WSCloseCode maps an HTTP status onto a private-use WebSocket close code.
func WSCloseCode(httpStatus int) int {
	return 4000 + httpStatus
}

// Definition is the public contract for one error code.
// Message is safe to return to clients. HTTPStatus and LogLevel come from the category
// unless OverrideLogLevel replaces the level. Socket stays the open-connection default unless CloseSocket replaces it.
type Definition struct {
	Code        Code
	Key         Key
	Category    Category
	Message     string
	HTTPStatus  int
	RetrySend   RetrySend
	RetryAfter  int
	Retryable   bool
	LogLevel    LogLevel
	ShouldAlert bool
	Socket      SocketPolicy
	CloseCode   int
	// keepOriginalStatus leaves HTTPStatus and CloseCode in place when the category masks the client identity.
	keepOriginalStatus bool
}

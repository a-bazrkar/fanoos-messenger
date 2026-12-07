package errcore

// Definition is the public contract for one error code.
// Message is safe to return to clients. HTTPStatus and LogLevel come from the category
// unless OverrideLogLevel replaces the level. Socket stays the open-connection default unless CloseSocket replaces it.
// CloseSocket copies the category's close code; the application sets that code on the category.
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

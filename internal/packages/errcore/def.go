package errcore

// Def builds one definition. The socket stays open.
func Def(code Code, category Category, message string, status int, level LogLevel, retryable, alert bool) Definition {
	return Definition{
		Code:        code,
		Category:    category,
		Message:     message,
		HTTPStatus:  status,
		Retryable:   retryable,
		LogLevel:    level,
		ShouldAlert: alert,
	}
}

// DefClose builds one definition that closes the WebSocket and sends no error event.
func DefClose(code Code, category Category, message string, status int, level LogLevel, retryable, alert bool, closeCode int) Definition {
	def := Def(code, category, message, status, level, retryable, alert)
	def.Socket = SocketClose
	def.CloseCode = closeCode
	return def
}

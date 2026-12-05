package errcore

// Def builds one definition. Status and log level come from category.
// The socket stays open, nothing is alerted, and retry fields are not sent.
func Def(code Code, key Key, category Category, message string) Definition {
	return Definition{
		Code:       code,
		Key:        key,
		Category:   category,
		Message:    message,
		HTTPStatus: category.Status(),
		LogLevel:   category.Level(),
		Socket:     sendEvent,
		RetrySend:  SendNone,
		Retryable:  false,
	}
}

// OverrideLogLevel replaces the level the category bound.
func (d Definition) OverrideLogLevel(level LogLevel) Definition {
	d.LogLevel = level
	return d
}

// WithAlert marks the definition for a later alert hook. The flag is written on the log line.
func (d Definition) WithAlert() Definition {
	d.ShouldAlert = true
	return d
}

// SetRetryable chooses where retryable and retry_after_ms are written.
// SendNone clears them. Any other policy marks the definition retryable.
func (d Definition) SetRetryable(policy RetrySend) Definition {
	switch policy {
	case SendNone, SendServerOnly, SendClientAndServer:
	default:
		panic("errcore: invalid retry policy " + string(policy))
	}
	d.RetrySend = policy
	d.Retryable = policy != SendNone
	return d
}

// RetryAfterMillis sets a fixed retry wait in milliseconds.
// A positive value replaces the wait computed from a limiter. Zero is omitted.
func (d Definition) RetryAfterMillis(ms int) Definition {
	if ms < 0 {
		ms = 0
	}
	d.RetryAfter = ms
	return d
}

// KeepOriginalStatus leaves this definition's HTTP status and WebSocket close code in place
// when its category masks the client identity as internal.unexpected_error.
func (d Definition) KeepOriginalStatus() Definition {
	d.keepOriginalStatus = true
	return d
}

// KeepsOriginalStatus reports whether KeepOriginalStatus was set.
func (d Definition) KeepsOriginalStatus() bool {
	return d.keepOriginalStatus
}

// CloseSocket closes the WebSocket with WSCloseCode of the definition's HTTP status.
// CloseWithoutEvent sends no error event. CloseWithEvent sends the error event, then the close frame.
func (d Definition) CloseSocket(policy SocketPolicy) Definition {
	if policy != CloseWithoutEvent && policy != CloseWithEvent {
		panic("errcore: CloseSocket requires a closing policy")
	}
	d.Socket = policy
	d.CloseCode = WSCloseCode(d.HTTPStatus)
	return d
}

package errcore

// Code is the numeric identifier sent to clients.
type Code int

// Key is the stable, lowercase, dot-separated identifier.
// Call sites match on a key. They must not branch on the public message.
type Key string

const (
	// InternalUnexpectedErrorCode is the numeric code for an unrecognized failure.
	InternalUnexpectedErrorCode Code = 10161
	// InternalPanicRecoveredCode is the numeric code for a recovered panic.
	InternalPanicRecoveredCode Code = 10162

	// InternalUnexpectedErrorKey is the public key for an unrecognized failure.
	InternalUnexpectedErrorKey Key = "internal.unexpected_error"
	// InternalPanicRecoveredKey is the public key for a recovered panic.
	InternalPanicRecoveredKey Key = "internal.panic_recovered"
)

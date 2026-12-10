package transport

import (
	"strings"
	"unicode/utf8"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore/classify"
)

// PublicError is the only error object returned to clients.
// Stack is present only when debug is on and a stack was captured.
// Metadata is client-safe field detail (e.g. validation field→message).
type PublicError struct {
	Code         int               `json:"code"`
	Key          string            `json:"key"`
	Message      string            `json:"message"`
	Metadata     map[string]any    `json:"metadata,omitempty"`
	Stack        []string          `json:"stack,omitempty"`
	Retryable    bool              `json:"retryable,omitempty"`
	RetryAfterMs int               `json:"retry_after_ms,omitempty"`
}

// HTTPBody is the JSON body for an HTTP error response.
type HTTPBody struct {
	Error PublicError `json:"error"`
}

// Event is the application-level WebSocket error event.
type Event struct {
	Type  string      `json:"type"`
	Error PublicError `json:"error"`
}

// Public returns the client-visible code and message.
// A stack is included only when debug is on.
// A category marked WithInternalServerError is shown as internal.unexpected_error.
func Public(class classify.Classification) PublicError {
	return publicReady(maskInternal(prepare(class)))
}

// publicReady builds the client object from an already prepared and masked class.
func publicReady(class classify.Classification) PublicError {
	publicError := PublicError{Code: int(class.Code), Key: string(class.Key), Message: class.Message}
	if len(class.ClientMetadata) > 0 {
		publicError.Metadata = class.ClientMetadata
	}

	// Client retry fields only when the definition sends them to the client.
	if class.RetrySend == errcore.SendClientAndServer {
		publicError.Retryable = class.Retryable
		if class.RetryAfterMs > 0 {
			publicError.RetryAfterMs = class.RetryAfterMs
		}
	}

	if !errcore.Debug() {
		return publicError
	}

	// Prefer an attached panic stack; otherwise use captured caller frames.
	if class.Stack != "" {
		publicError.Stack = splitStack(class.Stack)
		return publicError
	}
	if len(class.Operation.Frames) > 0 {
		publicError.Stack = class.Operation.Frames
	}
	return publicError
}

// splitStack turns a panic stack into lines and keeps at most MaxPanicStackLines.
func splitStack(stack string) []string {
	lines := strings.Split(strings.TrimRight(stack, "\n"), "\n")
	if len(lines) > errcore.MaxPanicStackLines {
		return lines[:errcore.MaxPanicStackLines]
	}
	return lines
}

// EventFrom builds a recoverable WebSocket error event.
func EventFrom(class classify.Classification) Event {
	class = maskInternal(prepare(class))
	return Event{Type: EventTypeError, Error: publicReady(class)}
}

// maskInternal replaces the client identity with the registered internal.unexpected_error definition.
// Code, key, and message always come from that definition. HTTP status and close code do too,
// unless the original definition called KeepOriginalStatus. Retry, socket policy, stack, and frames
// stay on the classification, because each definition decides those. This does not call Public.
func maskInternal(class classify.Classification) classify.Classification {
	if !class.Category.HasInternalServerError() {
		return class
	}

	// Swap public identity for the registered fallback definition.
	fallback := errcore.Fallback()
	class.Code = fallback.Code
	class.Key = fallback.Key
	class.Message = fallback.Message
	class.ClientMetadata = nil

	if class.KeepOriginalStatus {
		return class
	}

	// Also replace status and close code unless the definition kept them.
	class.HTTPStatus = fallback.HTTPStatus
	if class.Socket == errcore.CloseWithoutEvent || class.Socket == errcore.CloseWithEvent {
		class.CloseCode = fallback.Category.CloseCode()
	}
	return class
}

// prepare fills an empty code, key, message, or status from the registered fallback.
// Classify already fills these. This is the last guard before a client body.
func prepare(class classify.Classification) classify.Classification {
	fallback := errcore.Fallback()
	if class.Code == 0 {
		class.Code = fallback.Code
	}
	if class.Key == "" {
		class.Key = fallback.Key
	}
	if class.Message == "" {
		class.Message = fallback.Message
	}
	if class.HTTPStatus < errcore.HTTPStatusMin || class.HTTPStatus > errcore.HTTPStatusMax {
		class.HTTPStatus = fallback.HTTPStatus
	}
	return class
}

// truncateReason limits a close reason to the WebSocket control-frame budget, on a rune boundary.
func truncateReason(reason string) string {
	if len(reason) <= closeReasonLimit {
		return reason
	}
	cut := reason[:closeReasonLimit]
	for len(cut) > 0 && !utf8.ValidString(cut) {
		cut = cut[:len(cut)-1]
	}
	return cut
}

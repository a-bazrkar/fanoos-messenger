package transport

import (
	"strings"
	"unicode/utf8"

	"github.com/a-bazrkar/love-backend-go/internal/packages/errcore"
	"github.com/a-bazrkar/love-backend-go/internal/packages/errcore/classify"
)

const closeReasonLimit = 123

// PublicError is the only error object returned to clients.
// Stack is present only when debug is on and a stack was captured.
type PublicError struct {
	Code         int      `json:"code"`
	Key          string   `json:"key"`
	Message      string   `json:"message"`
	Stack        []string `json:"stack,omitempty"`
	Retryable    bool     `json:"retryable,omitempty"`
	RetryAfterMs int      `json:"retry_after_ms,omitempty"`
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

const EventTypeError = "error"

// Public returns the client-visible code and message.
// A stack is included only when debug is on.
// A category marked WithInternalServerError is shown as internal.unexpected_error.
func Public(class classify.Classification) PublicError {
	return publicReady(maskInternal(prepare(class)))
}

// publicReady builds the client object from an already prepared and masked class.
func publicReady(class classify.Classification) PublicError {
	out := PublicError{Code: int(class.Code), Key: string(class.Key), Message: class.Message}
	if class.RetrySend == errcore.SendClientAndServer {
		out.Retryable = class.Retryable
		if class.RetryAfterMs > 0 {
			out.RetryAfterMs = class.RetryAfterMs
		}
	}
	if !errcore.Debug() {
		return out
	}
	if class.Stack != "" {
		out.Stack = splitStack(class.Stack)
		return out
	}
	if len(class.Operation.Frames) > 0 {
		out.Stack = class.Operation.Frames
	}
	return out
}

// splitStack turns a panic stack into lines and keeps at most 64.
func splitStack(stack string) []string {
	lines := strings.Split(strings.TrimRight(stack, "\n"), "\n")
	if len(lines) > 64 {
		return lines[:64]
	}
	return lines
}

// HTTPBodyFrom builds the HTTP JSON body.
func HTTPBodyFrom(class classify.Classification) HTTPBody {
	return HTTPBody{Error: Public(class)}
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
	fb := errcore.Fallback()
	class.Code = fb.Code
	class.Key = fb.Key
	class.Message = fb.Message
	if class.KeepOriginalStatus {
		return class
	}
	class.HTTPStatus = fb.HTTPStatus
	if class.Socket == errcore.CloseWithoutEvent || class.Socket == errcore.CloseWithEvent {
		// Use the fallback category's explicit close code, not a derived 4000+status.
		class.CloseCode = fb.Category.CloseCode()
	}
	return class
}

// prepare fills an empty code, key, message, or status from the registered fallback.
// Classify already fills these. This is the last guard before a client body.
func prepare(class classify.Classification) classify.Classification {
	fb := errcore.Fallback()
	if class.Code == 0 {
		class.Code = fb.Code
	}
	if class.Key == "" {
		class.Key = fb.Key
	}
	if class.Message == "" {
		class.Message = fb.Message
	}
	if class.HTTPStatus < 400 || class.HTTPStatus > 599 {
		class.HTTPStatus = fb.HTTPStatus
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

package transport

import (
	stderrors "errors"
	"fmt"
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore/classify"
	"github.com/gorilla/websocket"
)

const (
	// CloseCodePanic is the private-use close code for a recovered panic.
	CloseCodePanic = errcore.CloseCodePanic
)

// JSONWriter is the single data-frame writer for an error event.
// The caller serializes writes. This package does not take a write lock.
type JSONWriter interface {
	WriteJSON(v any) error
}

// Close is the decision to end a WebSocket connection.
type Close struct {
	Code   int
	Reason string
}

// CloseDecision reports whether class ends the connection.
// The decision comes from the definition's socket policy, not from its category.
func CloseDecision(class classify.Classification) (Close, bool) {
	return closeDecision(maskInternal(prepare(class)))
}

func closeDecision(class classify.Classification) (Close, bool) {
	if class.Socket != errcore.CloseWithoutEvent && class.Socket != errcore.CloseWithEvent {
		return Close{}, false
	}
	return Close{Code: class.CloseCode, Reason: truncateReason(publicReady(class).Message)}, true
}

// Respond applies the definition's socket policy on the caller's goroutine.
// The caller must already be the only goroutine writing data frames on conn.
// CloseWithoutEvent sends a close frame. CloseWithEvent sends the error event, then the close frame.
// Any other policy sends the error event and leaves the connection open.
func Respond(conn *websocket.Conn, class classify.Classification) error {
	if conn == nil {
		return stderrors.New("transport: nil connection")
	}

	// Prepare and mask once, then branch on socket policy.
	class = maskInternal(prepare(class))
	switch class.Socket {
	case errcore.CloseWithoutEvent:
		decision, _ := closeDecision(class)
		return WriteClose(conn, decision.Code, decision.Reason)
	case errcore.CloseWithEvent:
		if err := conn.WriteJSON(Event{Type: EventTypeError, Error: publicReady(class)}); err != nil {
			return err
		}
		decision, _ := closeDecision(class)
		return WriteClose(conn, decision.Code, decision.Reason)
	default:
		return conn.WriteJSON(Event{Type: EventTypeError, Error: publicReady(class)})
	}
}

// WriteEvent writes one error event through the single data writer.
// A write error is returned to the caller. This function does not write again.
func WriteEvent(w JSONWriter, class classify.Classification) error {
	if w == nil {
		return stderrors.New("transport: nil writer")
	}
	class = maskInternal(prepare(class))
	return w.WriteJSON(Event{Type: EventTypeError, Error: publicReady(class)})
}

// CloseConn sends a close frame when the classification's socket policy closes.
// WriteControl is safe to call while another goroutine writes data frames.
// Classifications that keep the connection open return an error and write nothing.
func CloseConn(conn *websocket.Conn, class classify.Classification) error {
	decision, ok := CloseDecision(class)
	if !ok {
		return stderrors.New("transport: classification does not close the connection")
	}
	return WriteClose(conn, decision.Code, decision.Reason)
}

// WriteClose sends a private-use close frame. code must be in the private-use range.
// The reason is truncated to the protocol limit and is safe to show to the client.
func WriteClose(conn *websocket.Conn, code int, reason string) error {
	if conn == nil {
		return stderrors.New("transport: nil connection")
	}
	if code < errcore.WebSocketCloseCodeMin || code > errcore.WebSocketCloseCodeMax {
		return fmt.Errorf("transport: close code %d is outside %d-%d", code, errcore.WebSocketCloseCodeMin, errcore.WebSocketCloseCodeMax)
	}
	reason = truncateReason(reason)
	if reason == "" {
		reason = errcore.Fallback().Message
	}
	payload := websocket.FormatCloseMessage(code, reason)
	return conn.WriteControl(websocket.CloseMessage, payload, time.Now().Add(time.Second))
}

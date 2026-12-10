package errcore

import "context"

// Error is an application error. Message is the registry text captured at
// construction. detail is an internal note and is never a client response.
// Cause and ServerMetadata are for logs. ClientMetadata is safe for clients.
type Error struct {
	Code           Code
	Key            Key
	Category       Category
	Message        string
	Cause          error
	ServerMetadata map[string]any
	ClientMetadata map[string]any

	detail     string
	op         Operation
	retryAfter int
}

// Operation is the request identity copied from a context at construction.
// Frames is set only when debug is on. The context value itself is not stored.
type Operation struct {
	RequestID         string
	TraceID           string
	UserID            int64
	HasUserID         bool
	ConversationID    int64
	HasConversationID bool
	ConnectionID      string
	Method            string
	Path              string
	Frames            []string
}

// Error returns an internal description. It includes the cause so logs can
// show the failure chain. Client responses must use the registry message.
func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	msg := string(e.Key)
	if e.Message != "" {
		msg += ": " + e.Message
	}
	if e.detail != "" {
		msg += ": " + e.detail
	}
	if e.Cause != nil {
		msg += ": " + e.Cause.Error()
	}
	return msg
}

// Unwrap returns the wrapped cause.
func (e *Error) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

// Is reports whether target is an application error with the same key.
func (e *Error) Is(target error) bool {
	if e == nil || target == nil || e.Key == "" {
		return false
	}
	other, ok := target.(*Error)
	if !ok || other == nil || other.Key == "" {
		return false
	}
	return e.Key == other.Key
}

// WithServerMetadata returns a copy that includes kv for structured logs.
// The receiver is left unchanged. Empty keys are skipped. Values are never
// written to client responses.
func (e *Error) WithServerMetadata(kv map[string]any) *Error {
	if e == nil {
		return nil
	}
	cp := *e
	cp.ServerMetadata = make(map[string]any, len(e.ServerMetadata)+len(kv))
	for k, v := range e.ServerMetadata {
		cp.ServerMetadata[k] = v
	}
	for k, v := range kv {
		if k == "" {
			continue
		}
		cp.ServerMetadata[k] = v
	}
	if len(cp.ServerMetadata) == 0 {
		cp.ServerMetadata = nil
	}
	return &cp
}

// WithClientMetadata returns a copy that includes kv for client responses.
// The receiver is left unchanged. Empty keys are skipped.
func (e *Error) WithClientMetadata(kv map[string]any) *Error {
	if e == nil {
		return nil
	}
	cp := *e
	cp.ClientMetadata = make(map[string]any, len(e.ClientMetadata)+len(kv))
	for k, v := range e.ClientMetadata {
		cp.ClientMetadata[k] = v
	}
	for k, v := range kv {
		if k == "" {
			continue
		}
		cp.ClientMetadata[k] = v
	}
	if len(cp.ClientMetadata) == 0 {
		cp.ClientMetadata = nil
	}
	return &cp
}

// WithRetryAfter returns a copy that carries a computed retry wait in milliseconds.
// A non-positive wait leaves the receiver unchanged. The receiver itself is not modified.
func (e *Error) WithRetryAfter(ms int) *Error {
	if e == nil || ms <= 0 {
		return e
	}
	cp := *e
	cp.retryAfter = ms
	return &cp
}

// RetryAfter returns the computed retry wait in milliseconds.
func (e *Error) RetryAfter() int {
	if e == nil {
		return 0
	}
	return e.retryAfter
}

// Operation returns the ids and, when debug is on, the caller frames captured at construction.
func (e *Error) Operation() Operation {
	if e == nil {
		return Operation{}
	}
	return e.op
}

// build copies request ids off ctx and fills code, category, and message from the registry.
// A key that is not registered leaves those three fields empty. Classify maps that error to Fallback.
func build(ctx context.Context, key Key, cause error, detail string) *Error {
	e := &Error{
		Key:    key,
		Cause:  cause,
		detail: detail,
		op:     captureOperation(ctx),
	}
	if Debug() {
		e.op.Frames = captureFrames()
	}
	if def, ok := Lookup(key); ok {
		e.Code = def.Code
		e.Category = def.Category
		e.Message = def.Message
	}
	return e
}

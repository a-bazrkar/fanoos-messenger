package errcore

import (
	"context"
	"fmt"
	"runtime"
	"strings"
	"sync/atomic"
)

var debugOn atomic.Bool

// SetDebug records whether client responses may include a caller stack.
// Call it once at startup, before the server accepts traffic.
func SetDebug(on bool) {
	debugOn.Store(on)
}

// Debug reports whether client responses may include a caller stack.
func Debug() bool {
	return debugOn.Load()
}

// captureOperation copies the ids stored on ctx. The context itself is not retained.
func captureOperation(ctx context.Context) Operation {
	if ctx == nil {
		return Operation{}
	}

	var operation Operation

	// Copy request and trace ids when present.
	if id, ok := RequestID(ctx); ok {
		operation.RequestID = id
	}
	if id, ok := TraceID(ctx); ok {
		operation.TraceID = id
	}

	// Copy numeric entity ids and mark them present.
	if id, ok := UserID(ctx); ok {
		operation.UserID = id
		operation.HasUserID = true
	}
	if id, ok := ConversationID(ctx); ok {
		operation.ConversationID = id
		operation.HasConversationID = true
	}

	// Copy connection and route labels.
	if id, ok := ConnectionID(ctx); ok {
		operation.ConnectionID = id
	}
	if method, ok := Method(ctx); ok {
		operation.Method = method
	}
	if path, ok := Path(ctx); ok {
		operation.Path = path
	}

	return operation
}

// captureFrames records caller frames outside this package, up to MaxStackFrames.
func captureFrames() []string {
	var pcs [64]uintptr
	n := runtime.Callers(1, pcs[:])
	frames := runtime.CallersFrames(pcs[:n])
	captured := make([]string, 0, 16)
	for {
		frame, more := frames.Next()
		if !skipFrame(frame.Function) {
			// Keep path as runtime reported; only shorten the function name.
			captured = append(captured, fmt.Sprintf("%s:%d %s", frame.File, frame.Line, shortFunc(frame.Function)))
			if len(captured) == MaxStackFrames {
				break
			}
		}
		if !more {
			break
		}
	}
	return captured
}

// skipFrame drops runtime frames and frames inside this package.
func skipFrame(fn string) bool {
	return fn == "" || strings.HasPrefix(fn, "runtime.") || strings.Contains(fn, "/errcore.") || strings.Contains(fn, "/errcore/")
}

// shortFunc keeps the last package element and the function name.
func shortFunc(fn string) string {
	if i := strings.LastIndex(fn, "/"); i >= 0 {
		fn = fn[i+1:]
	}
	if i := strings.Index(fn, "."); i >= 0 {
		fn = fn[i+1:]
	}
	fn = strings.TrimPrefix(fn, "(*")
	fn = strings.ReplaceAll(fn, ").", ".")
	return fn
}

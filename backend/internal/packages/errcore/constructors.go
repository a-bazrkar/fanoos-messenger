package errcore

import (
	"context"
	"errors"
)

// IsKey reports whether err is an application error with the given key.
func IsKey(err error, key Key) bool {
    var app *Error
    return errors.As(err, &app) && app.Key == key
}

// New returns an application error for a registered code.
// Unknown codes still produce an error. The classifier hides them from clients.
// ctx may be nil. Its request ids are copied. The context itself is not stored.
func New(ctx context.Context, key Key) *Error {
	return build(ctx, key, nil, "")
}

// Wrap attaches cause to a registered code. The cause stays on the unwrap chain.
// ctx may be nil. Its request ids are copied. The context itself is not stored.
func Wrap(ctx context.Context, key Key, cause error) *Error {
	return build(ctx, key, cause, "")
}

// WrapWithMessage attaches cause and an internal detail.
// detail is included in Error for logs. The client message still comes from the registry.
// ctx may be nil. Its request ids are copied. The context itself is not stored.
func WrapWithMessage(ctx context.Context, key Key, cause error, detail string) *Error {
	return build(ctx, key, cause, detail)
}

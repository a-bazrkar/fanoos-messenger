// Package websocket is the connection, routing, and delivery core.
// A handler returns a result or an error. Errors use the same public event as the rest of the API.
// Who may receive an event after a database write belongs in a higher layer that calls PublishUser.
// This package does not import Gin. Server implements http.Handler.
//
// Construct with application catalog keys so this package stays free of internal/errs:
//
//	hub, err := websocket.NewHub(cfg, log, websocket.Keys{
//	    InvalidMessage:  errs.WebsocketInvalidMessageKey,
//	    MethodNotFound:  errs.WebsocketMethodNotFoundKey,
//	    ConnectionLimit: errs.WebsocketConnectionLimitKey,
//	    Unauthorized:    errs.AuthUnauthorizedKey,
//	    Forbidden:       errs.AuthForbiddenKey,
//	    TokenExpired:    errs.AuthTokenExpiredKey,
//	    InvalidInput:    errs.ValidationInvalidInputKey,
//	    MissingField:    errs.ValidationMissingFieldKey,
//	    RateLimited:     errs.RateLimitExceededKey,
//	    Unavailable:     errs.ExternalServiceUnavailableKey,
//	})
//
// Panic and logging:
//   - transport/ws/middleware Recovery: handler panic → error event, socket stays open, logged once via MarkLogged.
//   - Pump recovery.Do: panic in read/write/dispatch → close with CloseCodePanic.
//   - enqueueError skips classify.Log when the error is already wrapped via MarkLogged.
//
// The usage guide is docs/websocket.md.
package websocket

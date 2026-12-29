//nolint:all // test file
package websocket

import "github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"

func testKeys() Keys {
	return Keys{
		InvalidMessage:  errs.WebsocketInvalidMessageKey,
		MethodNotFound:  errs.WebsocketMethodNotFoundKey,
		ConnectionLimit: errs.WebsocketConnectionLimitKey,
		Unauthorized:    errs.AuthUnauthorizedKey,
		Forbidden:       errs.AuthForbiddenKey,
		TokenExpired:    errs.AuthTokenExpiredKey,
		InvalidInput:    errs.ValidationInvalidInputKey,
		MissingField:    errs.ValidationMissingFieldKey,
		RateLimited:     errs.RateLimitExceededKey,
		Unavailable:     errs.ExternalServiceUnavailableKey,
	}
}

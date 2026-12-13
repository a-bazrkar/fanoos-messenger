package wsmw

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/websocket"
)

// RequireUser rejects a connection that has no user id.
// The unauthorized definition closes the socket when the frame is written.
func RequireUser(next websocket.Handler) websocket.Handler {
	return func(c *websocket.Context) (any, error) {
		if c.Conn.UserID() == 0 {
			return nil, errcore.New(c.Context, c.ErrorKeys().Unauthorized)
		}
		return next(c)
	}
}

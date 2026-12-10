package wsmw

import (
	"context"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/websocket"
)

func contextOf(c *websocket.Context) context.Context {
	if c == nil || c.Context == nil {
		return context.Background()
	}
	return c.Context
}

func methodOf(c *websocket.Context) string {
	if c == nil {
		return ""
	}
	return c.Method()
}

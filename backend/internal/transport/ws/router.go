package ws

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/websocket"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/transport/ws/handler"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/transport/ws/middleware"
)

// SetupRoutes mounts inbound WebSocket methods and middleware on socket.
func SetupRoutes(socket *websocket.Server, h *handler.Handler, log logger.Logger) {
	if socket == nil {
		return
	}
	socket.Router().Use(
		middleware.Access(log),
		middleware.Recovery(log),
	)
	if h == nil {
		return
	}
	watchLimit := middleware.RateLimit(websocket.Limit{Rate: 10, Burst: 20})
	socket.Router().Handle("user.subscribe", h.WatchUsers, watchLimit)
	socket.Router().Handle("user.unsubscribe", h.UnwatchUsers, watchLimit)
	socket.Router().Handle("user.clear", h.ClearWatchedUsers, watchLimit)
	socket.Router().Handle("user.list", h.ListWatchedUsers, watchLimit)
}

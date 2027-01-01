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
	socket.Router().Handle("user.watch.set", h.SetWatchedUsers, watchLimit)
	socket.Router().Handle("user.watch.add", h.AddWatchedUsers, watchLimit)
	socket.Router().Handle("user.watch.remove", h.RemoveWatchedUsers, watchLimit)
	socket.Router().Handle("user.watch.get", h.GetWatchedUsers, watchLimit)
}

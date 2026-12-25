package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/transport/rest/handler"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/transport/rest/middleware"
)

// SetupRoutes registers the HTTP routes.
func (s *Server) SetupRoutes(h *handler.Handler, log logger.Logger, socket http.Handler) {
	authLimit := middleware.RateLimit(log, middleware.Limit{Rate: 1, Burst: 5})

	auth := s.engine.Group("/auth")
	auth.POST("/register", authLimit, h.Register)
	auth.POST("/login", authLimit, h.Login)
	auth.POST("/refresh", authLimit, h.Refresh)
	auth.POST("/login/sessions", authLimit, h.ListLoginSessions)
	auth.POST("/login/sessions/:id/logout", authLimit, h.LogoutLoginSession)

	protected := s.engine.Group("/auth", middleware.Auth(h.Service()))
	protected.POST("/logout", h.Logout)
	protected.POST("/logout-all", h.LogoutAll)
	protected.GET("/me", h.Me)
	protected.GET("/settings", h.GetSettings)
	protected.PATCH("/settings", h.UpdateSettings)
	protected.POST("/password", h.ChangePassword)
	protected.GET("/sessions", h.ListSessions)
	protected.POST("/sessions/logout-others", h.LogoutOtherSessions)
	protected.POST("/sessions/:id/logout", h.LogoutSession)

	s.engine.GET("/ws", gin.WrapH(socket))
}

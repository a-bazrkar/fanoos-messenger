package handler

import (
	"net/http"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/input"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/transport/rest/middleware"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/transport/rest/request"
	"github.com/gin-gonic/gin"
)

// Register creates an account and returns the first session.
func (h *Handler) Register(c *gin.Context) {
	var req request.Register
	if err := h.BindJSON(c, &req); err != nil {
		_ = c.Error(err)
		return
	}
	if err := h.validator.Validate(c.Request.Context(), &req); err != nil {
		_ = c.Error(err)
		return
	}
	result, err := h.service.Register(c.Request.Context(), req.ToInput(c.Request.UserAgent(), c.ClientIP()))
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusCreated, h.response.Auth(result))
}

// Login starts a session.
func (h *Handler) Login(c *gin.Context) {
	var req request.Login
	if err := h.BindJSON(c, &req); err != nil {
		_ = c.Error(err)
		return
	}
	if err := h.validator.Validate(c.Request.Context(), &req); err != nil {
		_ = c.Error(err)
		return
	}
	result, err := h.service.Login(c.Request.Context(), req.ToInput(c.Request.UserAgent(), c.ClientIP()))
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, h.response.Auth(result))
}

// Refresh rotates a refresh token.
// The client must single-flight refresh requests.
func (h *Handler) Refresh(c *gin.Context) {
	var req request.Refresh
	if err := h.BindJSON(c, &req); err != nil {
		_ = c.Error(err)
		return
	}
	if err := h.validator.Validate(c.Request.Context(), &req); err != nil {
		_ = c.Error(err)
		return
	}
	result, err := h.service.Refresh(c.Request.Context(), req.ToInput(c.Request.UserAgent(), c.ClientIP()))
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, h.response.Auth(result))
}

// Logout revokes the current session.
func (h *Handler) Logout(c *gin.Context) {
	err := h.service.Logout(c.Request.Context(), input.Logout{
		UserID:    middleware.UserID(c),
		SessionID: middleware.SessionID(c),
	})
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.Status(http.StatusNoContent)
}

// LogoutAll revokes every session for the user.
func (h *Handler) LogoutAll(c *gin.Context) {
	err := h.service.LogoutAll(c.Request.Context(), input.LogoutAll{UserID: middleware.UserID(c)})
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.Status(http.StatusNoContent)
}

// Me returns the authenticated account.
func (h *Handler) Me(c *gin.Context) {
	account, err := h.service.Account(c.Request.Context(), input.Me{UserID: middleware.UserID(c)})
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, h.response.Account(account.User, account.Status, account.LastSeenAt))
}

// GetSettings returns the authenticated user's settings.
func (h *Handler) GetSettings(c *gin.Context) {
	settings, err := h.service.GetSettings(c.Request.Context(), input.GetSettings{UserID: middleware.UserID(c)})
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, h.response.Settings(settings))
}

// UpdateSettings patches the authenticated user's settings.
func (h *Handler) UpdateSettings(c *gin.Context) {
	var req request.UpdateSettings
	if err := h.BindJSON(c, &req); err != nil {
		_ = c.Error(err)
		return
	}
	if err := h.validator.Validate(c.Request.Context(), &req); err != nil {
		_ = c.Error(err)
		return
	}
	settings, err := h.service.UpdateSettings(c.Request.Context(), req.ToInput(middleware.UserID(c)))
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, h.response.Settings(settings))
}

// ChangePassword updates the password.
func (h *Handler) ChangePassword(c *gin.Context) {
	var req request.ChangePassword
	if err := h.BindJSON(c, &req); err != nil {
		_ = c.Error(err)
		return
	}
	if err := h.validator.Validate(c.Request.Context(), &req); err != nil {
		_ = c.Error(err)
		return
	}
	err := h.service.ChangePassword(c.Request.Context(), req.ToInput(middleware.UserID(c), middleware.SessionID(c)))
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.Status(http.StatusNoContent)
}

// ListSessions lists active sessions.
func (h *Handler) ListSessions(c *gin.Context) {
	sessions, err := h.service.ListSessions(c.Request.Context(), input.ListSessions{
		UserID:    middleware.UserID(c),
		SessionID: middleware.SessionID(c),
	})
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, h.response.Sessions(sessions))
}

// LogoutSession revokes one other session.
func (h *Handler) LogoutSession(c *gin.Context) {
	var req request.LogoutSession
	if err := h.BindURI(c, &req); err != nil {
		_ = c.Error(err)
		return
	}
	if err := h.validator.Validate(c.Request.Context(), &req); err != nil {
		_ = c.Error(err)
		return
	}
	err := h.service.LogoutSession(c.Request.Context(), req.ToInput(middleware.UserID(c), middleware.SessionID(c)))
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.Status(http.StatusNoContent)
}

// LogoutOtherSessions revokes every session except the current one.
func (h *Handler) LogoutOtherSessions(c *gin.Context) {
	err := h.service.LogoutOtherSessions(c.Request.Context(), input.LogoutOtherSessions{
		UserID:    middleware.UserID(c),
		SessionID: middleware.SessionID(c),
	})
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.Status(http.StatusNoContent)
}

// ListLoginSessions lists active sessions after verifying credentials.
func (h *Handler) ListLoginSessions(c *gin.Context) {
	var req request.LoginSessions
	if err := h.BindJSON(c, &req); err != nil {
		_ = c.Error(err)
		return
	}
	if err := h.validator.Validate(c.Request.Context(), &req); err != nil {
		_ = c.Error(err)
		return
	}
	sessions, err := h.service.ListLoginSessions(c.Request.Context(), req.ToInput())
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, h.response.Sessions(sessions))
}

// LogoutLoginSession revokes one session after verifying credentials.
func (h *Handler) LogoutLoginSession(c *gin.Context) {
	var req request.LogoutLoginSession
	if err := h.BindURI(c, &req); err != nil {
		_ = c.Error(err)
		return
	}
	if err := h.BindJSON(c, &req); err != nil {
		_ = c.Error(err)
		return
	}
	if err := h.validator.Validate(c.Request.Context(), &req); err != nil {
		_ = c.Error(err)
		return
	}
	if err := h.service.LogoutLoginSession(c.Request.Context(), req.ToInput()); err != nil {
		_ = c.Error(err)
		return
	}
	c.Status(http.StatusNoContent)
}

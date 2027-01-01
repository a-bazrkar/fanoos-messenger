package handler

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/websocket"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/transport/ws/request"
)

// WatchUsers adds target users to this connection's watch list and returns their visible snapshot.
func (h *Handler) WatchUsers(c *websocket.Context) (any, error) {
	var req request.UserSubscription
	if err := c.Bind(&req); err != nil {
		return nil, err
	}
	if err := h.validator.Validate(c, &req); err != nil {
		return nil, err
	}
	res, err := h.service.WatchUsers(c, req.ToInput(id.User(c.Conn.UserID().Int64()), c.Conn.ID()))
	if err != nil {
		return nil, err
	}
	return h.response.WatchResult(res), nil
}

// UnwatchUsers removes target users from this connection's watch list.
func (h *Handler) UnwatchUsers(c *websocket.Context) (any, error) {
	var req request.UserSubscription
	if err := c.Bind(&req); err != nil {
		return nil, err
	}
	if err := h.validator.Validate(c, &req); err != nil {
		return nil, err
	}
	res := h.service.UnwatchUsers(req.ToInput(id.User(c.Conn.UserID().Int64()), c.Conn.ID()))
	return h.response.WatchCount(res), nil
}

// ClearWatchedUsers removes every user from this connection's watch list.
func (h *Handler) ClearWatchedUsers(c *websocket.Context) (any, error) {
	res := h.service.ClearWatchedUsers(c.Conn.ID())
	return h.response.WatchCount(res), nil
}

// ListWatchedUsers returns every user id currently watched by this connection.
func (h *Handler) ListWatchedUsers(c *websocket.Context) (any, error) {
	res := h.service.ListWatchedUsers(c.Conn.ID())
	return h.response.WatchList(res), nil
}

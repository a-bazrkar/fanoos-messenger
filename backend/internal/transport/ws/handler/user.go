package handler

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/websocket"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/transport/ws/request"
)

// SetWatchedUsers replaces this connection's watch list and returns snapshots for the resulting set.
func (h *Handler) SetWatchedUsers(c *websocket.Context) (any, error) {
	var req request.UserWatchSet
	if err := c.Bind(&req); err != nil {
		return nil, err
	}
	if err := h.validator.Validate(c, &req); err != nil {
		return nil, err
	}
	res, err := h.service.SetWatchedUsers(c, req.ToInput(id.User(c.Conn.UserID().Int64()), c.Conn.ID()))
	if err != nil {
		return nil, err
	}
	return h.response.WatchResult(res), nil
}

// AddWatchedUsers adds target users to this connection's watch list and returns snapshots for newcomers.
func (h *Handler) AddWatchedUsers(c *websocket.Context) (any, error) {
	var req request.UserSubscription
	if err := c.Bind(&req); err != nil {
		return nil, err
	}
	if err := h.validator.Validate(c, &req); err != nil {
		return nil, err
	}
	res, err := h.service.AddWatchedUsers(c, req.ToInput(id.User(c.Conn.UserID().Int64()), c.Conn.ID()))
	if err != nil {
		return nil, err
	}
	return h.response.WatchResult(res), nil
}

// RemoveWatchedUsers removes target users from this connection's watch list.
func (h *Handler) RemoveWatchedUsers(c *websocket.Context) (any, error) {
	var req request.UserSubscription
	if err := c.Bind(&req); err != nil {
		return nil, err
	}
	if err := h.validator.Validate(c, &req); err != nil {
		return nil, err
	}
	res := h.service.RemoveWatchedUsers(req.ToInput(id.User(c.Conn.UserID().Int64()), c.Conn.ID()))
	return h.response.WatchCount(res), nil
}

// GetWatchedUsers returns every user id currently watched by this connection.
func (h *Handler) GetWatchedUsers(c *websocket.Context) (any, error) {
	res := h.service.GetWatchedUsers(c.Conn.ID())
	return h.response.WatchList(res), nil
}

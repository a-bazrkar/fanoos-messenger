package handler

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/websocket"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/transport/response"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/transport/ws/request"
)

// SubscribePresence adds target users to this connection's presence watch list.
func (h *Handler) SubscribePresence(c *websocket.Context) (any, error) {
	var req request.PresenceSubscription
	if err := c.Bind(&req); err != nil {
		return nil, err
	}
	if err := h.validator.Validate(c, &req); err != nil {
		return nil, err
	}
	count, err := h.service.SubscribePresence(c, req.ToInput(id.User(c.Conn.UserID().Int64()), c.Conn.ID()))
	if err != nil {
		return nil, err
	}
	return response.PresenceSubscription{Count: count}, nil
}

// UnsubscribePresence removes target users from this connection's presence watch list.
func (h *Handler) UnsubscribePresence(c *websocket.Context) (any, error) {
	var req request.PresenceSubscription
	if err := c.Bind(&req); err != nil {
		return nil, err
	}
	if err := h.validator.Validate(c, &req); err != nil {
		return nil, err
	}
	count, err := h.service.UnsubscribePresence(c, req.ToInput(id.User(c.Conn.UserID().Int64()), c.Conn.ID()))
	if err != nil {
		return nil, err
	}
	return response.PresenceSubscription{Count: count}, nil
}

package publisher

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/event"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/websocket"
)

// Publisher sends event payloads through the websocket hub.
type Publisher struct {
	hub *websocket.Hub
}

// New returns a publisher backed by hub.
func New(hub *websocket.Hub) *Publisher {
	return &Publisher{hub: hub}
}

// PublishEvent sends e to every open socket owned by the given users.
func (p *Publisher) PublishEvent(to []id.User, e event.Event) {
	users := make([]websocket.UserID, len(to))
	for i, user := range to {
		users[i] = websocket.UserID(user)
	}
	p.hub.SendToUsers(users, websocket.Event{Type: string(e.Name), Data: e.Data})
}

// PublishEventToSession sends e to every open socket for user on session.
func (p *Publisher) PublishEventToSession(user id.User, session id.Session, e event.Event) {
	p.hub.SendToSession(websocket.UserID(user), websocket.SessionID(session.Int64()), websocket.Event{
		Type: string(e.Name),
		Data: e.Data,
	})
}

// PublishEventToConns sends e once to each open socket whose connection id is in conns.
func (p *Publisher) PublishEventToConns(conns []string, e event.Event) {
	p.hub.SendToConns(conns, websocket.Event{
		Type: string(e.Name),
		Data: e.Data,
	})
}

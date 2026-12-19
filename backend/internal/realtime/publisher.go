package realtime

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/event"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/websocket"
)

// Publisher sends event payloads through the websocket hub.
type Publisher struct {
	hub *websocket.Hub
}

// NewPublisher returns a publisher backed by hub.
func NewPublisher(hub *websocket.Hub) *Publisher {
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

// Disconnect closes every open socket for user.
func (p *Publisher) Disconnect(user id.User) {
	p.hub.KickUser(websocket.UserID(user))
}

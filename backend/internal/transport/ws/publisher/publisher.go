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

// PublishEventToDevice sends e to every open socket for user on device.
func (p *Publisher) PublishEventToDevice(user id.User, device id.Device, e event.Event) {
	p.hub.SendToDevice(websocket.UserID(user), websocket.DeviceID(device.Int64()), websocket.Event{
		Type: string(e.Name),
		Data: e.Data,
	})
}

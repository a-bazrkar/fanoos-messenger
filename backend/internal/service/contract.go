package service

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/event"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
)

// Publisher pushes events to connected users.
type Publisher interface {
	PublishEvent(to []id.User, e event.Event)
}

// Disconnector closes a user's open sockets.
type Disconnector interface {
	Disconnect(user id.User)
}

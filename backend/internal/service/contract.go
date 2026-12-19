package service

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/event"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
)

// Publisher pushes events to connected users.
type Publisher interface {
	PublishEvent(to []id.User, e event.Event)
}

// Sessions manages a user's live websocket connections.
type Sessions interface {
	Disconnect(user id.User)
	IsOnline(user id.User) bool
	CheckOnlineStatus(users []id.User) map[id.User]bool
}

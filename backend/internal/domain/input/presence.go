package input

import "github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"

// PresenceSubscription mutates a connection's presence watch list.
type PresenceSubscription struct {
	UserID    id.User
	ConnID    string
	TargetIDs []id.User
}

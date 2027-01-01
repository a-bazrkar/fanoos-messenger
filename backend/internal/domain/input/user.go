package input

import "github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"

// UserSubscription mutates a connection's watched user list.
type UserSubscription struct {
	UserID    id.User
	ConnID    string
	TargetIDs []id.User
}

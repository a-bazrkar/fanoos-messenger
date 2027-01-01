package input

import "github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"

// UserSubscription sets, adds, or removes users on a connection's watch list.
type UserSubscription struct {
	UserID    id.User
	ConnID    string
	TargetIDs []id.User
}

package domain

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
)

// WatchAccess is the resolved per-edge policy for one connection watching a target user.
// Even when all flags are false, the target stays in the connection's watch set so profile
// fields and future access transitions (unblock, friend accept, visibility change) stay in sync.
type WatchAccess struct {
	Presence bool
	LastSeen bool
	Blocked  bool
}

// WatchSnapshot is a watched user's current visible presence and last-seen state.
// Hidden fields are nil.
type WatchSnapshot struct {
	UserID     id.User
	Status     *constant.PresenceMode
	LastSeenAt *timer.Millis
}

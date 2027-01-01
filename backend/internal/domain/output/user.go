package output

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
)

// WatchResult is returned by Service.WatchUsers.
type WatchResult struct {
	Count int
	Limit int
	Items []domain.WatchSnapshot
}

// WatchCount is returned by Service.UnwatchUsers and Service.ClearWatchedUsers.
type WatchCount struct {
	Count int
	Limit int
}

// WatchList is returned by Service.ListWatchedUsers.
type WatchList struct {
	Count   int
	Limit   int
	UserIDs []id.User
}

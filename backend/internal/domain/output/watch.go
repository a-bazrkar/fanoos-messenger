package output

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
)

// WatchResult is returned by Service.SetWatchedUsers and Service.AddWatchedUsers.
type WatchResult struct {
	Count int
	Limit int
	Items []domain.WatchSnapshot
}

// WatchCount is returned by Service.RemoveWatchedUsers.
type WatchCount struct {
	Count int
	Limit int
}

// WatchList is returned by Service.GetWatchedUsers.
type WatchList struct {
	Count   int
	Limit   int
	UserIDs []id.User
}

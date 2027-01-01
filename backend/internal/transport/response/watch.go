package response

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/output"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
)

// WatchSnapshot is one watched user's visible presence and last seen inside a user.watch.set or user.watch.add reply.
type WatchSnapshot struct {
	UserID     id.User       `json:"user_id"`
	Status     *string       `json:"status"`
	LastSeenAt *timer.Millis `json:"last_seen_at"`
}

// UserWatchReply is the reply for user.watch.set and user.watch.add.
type UserWatchReply struct {
	Count int             `json:"count"`
	Limit int             `json:"limit"`
	Items []WatchSnapshot `json:"items"`
}

// UserWatchCount is the reply for user.watch.remove.
type UserWatchCount struct {
	Count int `json:"count"`
	Limit int `json:"limit"`
}

// UserWatchList is the reply for user.watch.get.
type UserWatchList struct {
	Count   int       `json:"count"`
	Limit   int       `json:"limit"`
	UserIDs []id.User `json:"user_ids"`
}

// WatchResult builds a user.watch.set or user.watch.add reply from a service WatchResult.
func (b *Builder) WatchResult(res output.WatchResult) UserWatchReply {
	items := make([]WatchSnapshot, 0, len(res.Items))
	for _, item := range res.Items {
		var status *string
		if item.Status != nil {
			s := string(*item.Status)
			status = &s
		}
		items = append(items, WatchSnapshot{
			UserID:     item.UserID,
			Status:     status,
			LastSeenAt: item.LastSeenAt,
		})
	}
	return UserWatchReply{
		Count: res.Count,
		Limit: res.Limit,
		Items: items,
	}
}

// WatchCount builds a user.watch.remove reply.
func (b *Builder) WatchCount(res output.WatchCount) UserWatchCount {
	return UserWatchCount{Count: res.Count, Limit: res.Limit}
}

// WatchList builds a user.watch.get reply.
func (b *Builder) WatchList(res output.WatchList) UserWatchList {
	ids := res.UserIDs
	if ids == nil {
		ids = []id.User{}
	}
	return UserWatchList{Count: res.Count, Limit: res.Limit, UserIDs: ids}
}

package response

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/output"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
)

// WatchSnapshot is one watched user's visible presence and last seen inside a user.subscribe reply.
type WatchSnapshot struct {
	UserID     id.User       `json:"user_id"`
	Status     *string       `json:"status"`
	LastSeenAt *timer.Millis `json:"last_seen_at"`
}

// UserSubscribeReply is the reply for user.subscribe.
type UserSubscribeReply struct {
	Count int             `json:"count"`
	Limit int             `json:"limit"`
	Items []WatchSnapshot `json:"items"`
}

// UserWatchCount is the reply for user.unsubscribe and user.clear.
type UserWatchCount struct {
	Count int `json:"count"`
	Limit int `json:"limit"`
}

// UserWatchList is the reply for user.list.
type UserWatchList struct {
	Count   int       `json:"count"`
	Limit   int       `json:"limit"`
	UserIDs []id.User `json:"user_ids"`
}

// WatchResult builds a user.subscribe reply from a service WatchResult.
func (b *Builder) WatchResult(res output.WatchResult) UserSubscribeReply {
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
	return UserSubscribeReply{
		Count: res.Count,
		Limit: res.Limit,
		Items: items,
	}
}

// WatchCount builds a user.unsubscribe or user.clear reply.
func (b *Builder) WatchCount(res output.WatchCount) UserWatchCount {
	return UserWatchCount{Count: res.Count, Limit: res.Limit}
}

// WatchList builds a user.list reply.
func (b *Builder) WatchList(res output.WatchList) UserWatchList {
	ids := res.UserIDs
	if ids == nil {
		ids = []id.User{}
	}
	return UserWatchList{Count: res.Count, Limit: res.Limit, UserIDs: ids}
}

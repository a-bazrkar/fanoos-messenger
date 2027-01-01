package request

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/input"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
)

// UserSubscription is the payload for user.watch.add and user.watch.remove.
type UserSubscription struct {
	UserIDs []id.User `json:"user_ids" validate:"required,min=1"`
}

func (r *UserSubscription) PrepareForValidation() {}

func (r UserSubscription) ToInput(userID id.User, connID string) input.UserSubscription {
	return input.UserSubscription{
		UserID:    userID,
		ConnID:    connID,
		TargetIDs: r.UserIDs,
	}
}

// UserWatchSet is the payload for user.watch.set. An empty user_ids list is valid and clears the set.
type UserWatchSet struct {
	UserIDs []id.User `json:"user_ids" validate:"required"`
}

func (r *UserWatchSet) PrepareForValidation() {}

func (r UserWatchSet) ToInput(userID id.User, connID string) input.UserSubscription {
	return input.UserSubscription{
		UserID:    userID,
		ConnID:    connID,
		TargetIDs: r.UserIDs,
	}
}

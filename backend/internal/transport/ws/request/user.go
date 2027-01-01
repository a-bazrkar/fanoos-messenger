package request

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/input"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
)

// UserSubscription is the payload for user.subscribe and user.unsubscribe.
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

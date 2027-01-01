package request

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/input"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
)

// PresenceSubscription is the payload for presence.subscribe and presence.unsubscribe.
type PresenceSubscription struct {
	UserIDs []id.User `json:"user_ids" validate:"required,min=1"`
}

func (r *PresenceSubscription) PrepareForValidation() {}

func (r PresenceSubscription) ToInput(userID id.User, connID string) input.PresenceSubscription {
	return input.PresenceSubscription{
		UserID:    userID,
		ConnID:    connID,
		TargetIDs: r.UserIDs,
	}
}

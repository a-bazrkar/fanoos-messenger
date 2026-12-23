package request

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/input"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
)

// UpdateSettings is the body for PATCH /auth/settings.
type UpdateSettings struct {
	PresenceMode        *string `json:"presence_mode" validate:"omitempty,presence_mode"`
	PresenceVisibility  *string `json:"presence_visibility" validate:"omitempty,visibility"`
	LastSeenVisibility  *string `json:"last_seen_visibility" validate:"omitempty,visibility"`
	WhoCanMessage       *string `json:"who_can_message" validate:"omitempty,who_can_message"`
	WhoCanFriendRequest *string `json:"who_can_friend_request" validate:"omitempty,who_can_friend_request"`
	WhoCanAddToGroups   *string `json:"who_can_add_to_groups" validate:"omitempty,who_can_add_to_groups"`
}

func (r *UpdateSettings) PrepareForValidation() {}

func (r UpdateSettings) ToInput(userID id.User) input.UpdateSettings {
	out := input.UpdateSettings{UserID: userID}
	if r.PresenceMode != nil {
		value := constant.PresenceMode(*r.PresenceMode)
		out.PresenceMode = &value
	}
	if r.PresenceVisibility != nil {
		value := constant.Visibility(*r.PresenceVisibility)
		out.PresenceVisibility = &value
	}
	if r.LastSeenVisibility != nil {
		value := constant.Visibility(*r.LastSeenVisibility)
		out.LastSeenVisibility = &value
	}
	if r.WhoCanMessage != nil {
		value := constant.WhoCanMessage(*r.WhoCanMessage)
		out.WhoCanMessage = &value
	}
	if r.WhoCanFriendRequest != nil {
		value := constant.WhoCanFriendRequest(*r.WhoCanFriendRequest)
		out.WhoCanFriendRequest = &value
	}
	if r.WhoCanAddToGroups != nil {
		value := constant.WhoCanAddToGroups(*r.WhoCanAddToGroups)
		out.WhoCanAddToGroups = &value
	}
	return out
}

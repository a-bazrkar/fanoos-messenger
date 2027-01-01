package service

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/input"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
)

type internalUser struct{ svc *Service }

// ✅ CHECKED
// connCount returns the number of connections for a user.
func (h internalUser) connCount(userID id.User) int {
	return h.svc.sessions.ConnCount(userID)
}

// ✅ CHECKED
// prepareSettingsValues prepares the settings values for the update.
func (h internalUser) prepareSettingsValues(in input.UpdateSettings) map[string]any {

	values := map[string]any{}

	if in.PresenceMode != nil {
		values["presence_mode"] = *in.PresenceMode
	}

	if in.PresenceVisibility != nil {
		values["presence_visibility"] = *in.PresenceVisibility
	}

	if in.LastSeenVisibility != nil {
		values["last_seen_visibility"] = *in.LastSeenVisibility
	}

	if in.WhoCanMessage != nil {
		values["who_can_message"] = *in.WhoCanMessage
	}

	if in.WhoCanSendFriendRequests != nil {
		values["who_can_send_friend_requests"] = *in.WhoCanSendFriendRequests
	}

	if in.WhoCanAddToGroups != nil {
		values["who_can_add_to_groups"] = *in.WhoCanAddToGroups
	}

	return values
}

// publishPresence broadcasts the presence event to watching connections allowed by WatchAccess.
func (h internalUser) publishPresence(userID id.User, status constant.PresenceMode) {
	h.svc.shared.watch.publishPresence(userID, status)
}

// publishLastSeen broadcasts the last seen event to watching connections allowed by WatchAccess.
func (h internalUser) publishLastSeen(userID id.User, lastSeenAt timer.Millis) {
	h.svc.shared.watch.publishLastSeen(userID, lastSeenAt)
}

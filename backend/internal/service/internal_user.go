package service

import (
	"context"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/input"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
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

// ✅ CHECKED
// publishPresence publishes the presence event to the audience.
func (h internalUser) publishPresence(ctx context.Context, userID id.User, status constant.PresenceMode) {

	// Get the user settings
	settings, err := h.svc.repo.User.Settings.Get(ctx, userID)
	if err != nil {

		h.svc.log.WithLevel(logger.Error).Err(err).Int64("user_id", int64(userID)).Msg("load presence settings failed")

		return
	}

	// Get presence audience (people who might see your presence) IDs
	audience, err := h.svc.repo.User.PresenceAudienceIDs(ctx, userID, settings.PresenceVisibility)
	if err != nil {

		h.svc.log.WithLevel(logger.Error).Err(err).Int64("user_id", int64(userID)).Msg("load presence audience failed")

		return
	}

	h.svc.pub.PublishEvent(audience, h.svc.events.UserPresenceChanged(userID, status))
}

// ✅ CHECKED
// publishLastSeen publishes the last seen event to the audience.
func (h internalUser) publishLastSeen(ctx context.Context, userID id.User, lastSeenAt timer.Millis) {

	// Get the user settings
	settings, err := h.svc.repo.User.Settings.Get(ctx, userID)
	if err != nil {

		h.svc.log.WithLevel(logger.Error).Err(err).Int64("user_id", int64(userID)).Msg("load last seen settings failed")

		return
	}

	// Get last seen audience (people who might see your last seen) IDs
	audience, err := h.svc.repo.User.PresenceAudienceIDs(ctx, userID, settings.LastSeenVisibility)
	if err != nil {

		h.svc.log.WithLevel(logger.Error).Err(err).Int64("user_id", int64(userID)).Msg("load last seen audience failed")

		return
	}

	h.svc.pub.PublishEvent(audience, h.svc.events.UserLastSeenUpdated(userID, lastSeenAt))
}

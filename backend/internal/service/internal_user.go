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

// publishPresence publishes the presence event to the audience.
func (h internalUser) publishPresence(ctx context.Context, userID id.User, status constant.PresenceMode) {

	// Get the user settings
	settings, err := h.svc.repo.User.Settings.Get(ctx, userID)
	if err != nil {

		h.svc.log.WithLevel(logger.Error).Err(err).Int64("user_id", int64(userID)).Msg("load presence settings failed")

		return
	}

	// Get presence audience (people who might see your presence) IDs
	audience, err := h.presenceAudience(ctx, userID, settings.PresenceVisibility)
	if err != nil {

		h.svc.log.WithLevel(logger.Error).Err(err).Int64("user_id", int64(userID)).Msg("load presence audience failed")

		return
	}
	if len(audience) == 0 {
		return
	}

	h.svc.pub.PublishEvent(audience, h.svc.events.UserPresenceChanged(userID, status))
}

// publishLastSeen publishes the last seen event to the audience.
func (h internalUser) publishLastSeen(ctx context.Context, userID id.User, lastSeenAt timer.Millis) {

	// Get the user settings
	settings, err := h.svc.repo.User.Settings.Get(ctx, userID)
	if err != nil {

		h.svc.log.WithLevel(logger.Error).Err(err).Int64("user_id", int64(userID)).Msg("load last seen settings failed")

		return
	}

	// Get last seen audience (people who might see your last seen) IDs
	audience, err := h.presenceAudience(ctx, userID, settings.LastSeenVisibility)
	if err != nil {

		h.svc.log.WithLevel(logger.Error).Err(err).Int64("user_id", int64(userID)).Msg("load last seen audience failed")

		return
	}
	if len(audience) == 0 {
		return
	}

	h.svc.pub.PublishEvent(audience, h.svc.events.UserLastSeenUpdated(userID, lastSeenAt))
}

// presenceAudience computes the effective recipients for a presence or last-seen event.
// When visibility is everyone, live presence subscribers are merged after excluding blocks
// in either direction.
func (h internalUser) presenceAudience(ctx context.Context, userID id.User, visibility constant.Visibility) ([]id.User, error) {
	if visibility == constant.VisibilityNobody {
		return nil, nil
	}

	audience, err := h.svc.repo.User.PresenceAudienceIDs(ctx, userID, visibility)
	if err != nil {
		return nil, err
	}
	if visibility != constant.VisibilityEveryone || h.svc.cache.Presence == nil {
		return audience, nil
	}

	subscribers := h.svc.cache.Presence.Subscribers(userID)
	if len(subscribers) == 0 {
		return audience, nil
	}

	seen := make(map[id.User]struct{}, len(audience)+1)
	seen[userID] = struct{}{}
	for _, uid := range audience {
		seen[uid] = struct{}{}
	}

	candidates := make([]id.User, 0, len(subscribers))
	for _, uid := range subscribers {
		if _, exists := seen[uid]; exists {
			continue
		}
		seen[uid] = struct{}{}
		candidates = append(candidates, uid)
	}
	if len(candidates) == 0 {
		return audience, nil
	}

	blockedIDs, err := h.svc.repo.User.Block.ListBlockedUserIDs(ctx, userID)
	if err != nil {
		return nil, err
	}
	if len(blockedIDs) == 0 {
		return append(audience, candidates...), nil
	}

	blocked := make(map[id.User]struct{}, len(blockedIDs))
	for _, uid := range blockedIDs {
		blocked[uid] = struct{}{}
	}
	for _, uid := range candidates {
		if _, isBlocked := blocked[uid]; !isBlocked {
			audience = append(audience, uid)
		}
	}
	return audience, nil
}

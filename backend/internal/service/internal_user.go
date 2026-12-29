package service

import (
	"context"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
)

type internalUser struct{ s *Service }

func (h internalUser) connCount(userID id.User) int {
	return h.s.sessions.ConnCount(userID)
}

func (h internalUser) publishPresence(ctx context.Context, userID id.User, status constant.PresenceMode) {
	settings, err := h.s.repo.User.Settings.Get(ctx, userID)
	if err != nil {
		h.s.log.WithLevel(logger.Error).Err(err).Int64("user_id", int64(userID)).Msg("load presence settings failed")
		return
	}
	audience, err := h.s.repo.User.PresenceAudienceIDs(ctx, userID, settings.PresenceVisibility)
	if err != nil {
		h.s.log.WithLevel(logger.Error).Err(err).Int64("user_id", int64(userID)).Msg("load presence audience failed")
		return
	}

	h.s.pub.PublishEvent(audience, h.s.events.UserPresenceChanged(userID, status))
}

func (h internalUser) publishLastSeen(ctx context.Context, userID id.User, lastSeenAt timer.Millis) {
	settings, err := h.s.repo.User.Settings.Get(ctx, userID)
	if err != nil {
		h.s.log.WithLevel(logger.Error).Err(err).Int64("user_id", int64(userID)).Msg("load last seen settings failed")
		return
	}
	audience, err := h.s.repo.User.PresenceAudienceIDs(ctx, userID, settings.LastSeenVisibility)
	if err != nil {
		h.s.log.WithLevel(logger.Error).Err(err).Int64("user_id", int64(userID)).Msg("load last seen audience failed")
		return
	}
	h.s.pub.PublishEvent(audience, h.s.events.UserLastSeenUpdated(userID, lastSeenAt))
}

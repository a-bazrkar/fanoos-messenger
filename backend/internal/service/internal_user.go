package service

import (
	"context"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
)

type internalUser struct{ svc *Service }

func (h internalUser) connCount(userID id.User) int {
	return h.svc.sessions.ConnCount(userID)
}

func (h internalUser) publishPresence(ctx context.Context, userID id.User, status constant.PresenceMode) {
	settings, err := h.svc.repo.User.Settings.Get(ctx, userID)
	if err != nil {
		h.svc.log.WithLevel(logger.Error).Err(err).Int64("user_id", int64(userID)).Msg("load presence settings failed")
		return
	}
	audience, err := h.svc.repo.User.PresenceAudienceIDs(ctx, userID, settings.PresenceVisibility)
	if err != nil {
		h.svc.log.WithLevel(logger.Error).Err(err).Int64("user_id", int64(userID)).Msg("load presence audience failed")
		return
	}

	h.svc.pub.PublishEvent(audience, h.svc.events.UserPresenceChanged(userID, status))
}

func (h internalUser) publishLastSeen(ctx context.Context, userID id.User, lastSeenAt timer.Millis) {
	settings, err := h.svc.repo.User.Settings.Get(ctx, userID)
	if err != nil {
		h.svc.log.WithLevel(logger.Error).Err(err).Int64("user_id", int64(userID)).Msg("load last seen settings failed")
		return
	}
	audience, err := h.svc.repo.User.PresenceAudienceIDs(ctx, userID, settings.LastSeenVisibility)
	if err != nil {
		h.svc.log.WithLevel(logger.Error).Err(err).Int64("user_id", int64(userID)).Msg("load last seen audience failed")
		return
	}
	h.svc.pub.PublishEvent(audience, h.svc.events.UserLastSeenUpdated(userID, lastSeenAt))
}

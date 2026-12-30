package service

import (
	"context"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
)

type sharedPresence struct{ svc *Service }

func (h sharedPresence) selfPresence(ctx context.Context, userID id.User) (string, *timer.Millis, error) {
	settings, err := h.svc.repo.User.Settings.Get(ctx, userID)
	if err != nil {
		return "", nil, err
	}
	presence, err := h.svc.repo.User.Presence.Get(ctx, userID)
	if err != nil {
		return "", nil, err
	}
	return string(h.effectiveStatus(userID, settings.PresenceMode)), presence.LastSeenAt, nil
}

func (h sharedPresence) effectiveStatus(userID id.User, chosen constant.PresenceMode) constant.PresenceMode {
	if !h.svc.sessions.IsOnline(userID) {
		return constant.PresenceModeOffline
	}
	return chosen
}

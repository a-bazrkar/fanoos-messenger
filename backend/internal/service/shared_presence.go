package service

import (
	"context"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
)

type sharedPresence struct{ svc *Service }

// ✅ CHECKED
// selfPresence returns the self presence status and last seen at.
func (h sharedPresence) selfPresence(ctx context.Context, userID id.User,
) (constant.PresenceMode, *timer.Millis, error) {

	// Get the user settings
	settings, err := h.svc.repo.User.Settings.Get(ctx, userID)
	if err != nil {
		return "", nil, err
	}

	// Get the user presence
	presence, err := h.svc.repo.User.Presence.Get(ctx, userID)
	if err != nil {
		return "", nil, err
	}

	status := h.effectiveStatus(userID, settings.PresenceMode)

	return status, presence.LastSeenAt, nil
}

// effectiveStatus returns the effective presence status based on the user settings and session status.
func (h sharedPresence) effectiveStatus(userID id.User, presenceMode constant.PresenceMode,
) constant.PresenceMode {

	if !h.svc.sessions.IsOnline(userID) {
		return constant.PresenceModeOffline
	}

	return presenceMode
}

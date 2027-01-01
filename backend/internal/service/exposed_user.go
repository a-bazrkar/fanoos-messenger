package service

import (
	"context"
	"errors"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/input"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/output"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/service/cache"
)

// IsDND reports whether settings suppress push notifications.
func IsDND(settings model.UserSettings) bool {
	return settings.PresenceMode == constant.PresenceModeDND
}

// ================================
// 			Account
// ================================

// ✅ CHECKED
// Account returns the authenticated user with own presence fields.
func (s *Service) Account(ctx context.Context, userID id.User) (output.Account, error) {

	// Check the caller account is active
	user, err := s.repo.User.GetByID(ctx, userID)
	if err != nil {
		return output.Account{}, err
	}

	// Get the self presence
	status, lastSeen, err := s.shared.presence.selfPresence(ctx, userID)
	if err != nil {
		return output.Account{}, err
	}
	return output.Account{
		User:       user,
		Status:     status,
		LastSeenAt: lastSeen,
	}, nil
}

// ================================
// 			GetSettings
// ================================

// ✅ CHECKED
// GetSettings returns the authenticated user's settings.
func (s *Service) GetSettings(ctx context.Context, userID id.User) (model.UserSettings, error) {

	// Check the caller account is active
	if _, err := s.repo.User.GetByID(ctx, userID); err != nil {
		return model.UserSettings{}, err
	}

	// Get the user settings
	return s.repo.User.Settings.Get(ctx, userID)
}

// ================================
// 		  UpdateSettings
// ================================

// UpdateSettings applies a partial settings patch and publishes the result.
func (s *Service) UpdateSettings(ctx context.Context, in input.UpdateSettings) (model.UserSettings, error) {

	// Check the caller account is active
	if _, err := s.repo.User.GetByID(ctx, in.UserID); err != nil {
		return model.UserSettings{}, err
	}

	// Load the current user settings
	current, err := s.repo.User.Settings.Get(ctx, in.UserID)
	if err != nil {
		return model.UserSettings{}, err
	}

	// Prepare the settings values
	values := s.internal.user.prepareSettingsValues(in)
	if len(values) == 0 {
		return current, nil
	}

	now := s.clock.Now()

	// Update the user settings
	updated, err := s.repo.User.Settings.Update(ctx, in.UserID, values, now)
	if err != nil {
		return model.UserSettings{}, err
	}

	// Publish the event
	s.pub.PublishEvent([]id.User{in.UserID}, s.events.UserSettingsUpdated(updated))

	if in.PresenceMode != nil && *in.PresenceMode != current.PresenceMode {

		// Get the effective presence status
		previousStatus := s.shared.presence.effectiveStatus(in.UserID, current.PresenceMode)
		nextStatus := s.shared.presence.effectiveStatus(in.UserID, updated.PresenceMode)

		// Publish the presence if the status has changed
		if previousStatus != nextStatus {
			s.internal.user.publishPresence(ctx, in.UserID, nextStatus)
		}
	}
	return updated, nil
}

// ================================
// 		  VisiblePresence
// ================================

// VisiblePresence returns status and last_seen_at as viewer may see them.
// Hidden fields are nil.
func (s *Service) VisiblePresence(ctx context.Context, viewer, target id.User) (*constant.PresenceMode, *timer.Millis, error) {
	blocked, err := s.shared.access.blockedEitherWay(ctx, viewer, target)
	if err != nil {
		return nil, nil, err
	}
	if blocked {
		return nil, nil, nil
	}

	settings, err := s.repo.User.Settings.Get(ctx, target)
	if err != nil {
		return nil, nil, err
	}
	presence, err := s.repo.User.Presence.Get(ctx, target)
	if err != nil {
		return nil, nil, err
	}

	var status *constant.PresenceMode
	seeStatus, err := s.canSee(ctx, viewer, target, settings.PresenceVisibility)
	if err != nil {
		return nil, nil, err
	}
	if seeStatus {
		value := s.shared.presence.effectiveStatus(target, settings.PresenceMode)
		status = &value
	}

	var lastSeen *timer.Millis
	seeLastSeen, err := s.canSee(ctx, viewer, target, settings.LastSeenVisibility)
	if err != nil {
		return nil, nil, err
	}
	if seeLastSeen {
		lastSeen = presence.LastSeenAt
	}
	return status, lastSeen, nil
}

// ================================
// 		  HandleConnect
// ================================

// HandleConnect publishes presence when the first socket for a user opens
// and the effective status actually changes.
func (s *Service) HandleConnect(ctx context.Context, userID id.User) error {
	if s.internal.user.connCount(userID) != 1 {
		return nil
	}
	settings, err := s.repo.User.Settings.Get(ctx, userID)
	if err != nil {
		return err
	}
	status := s.shared.presence.effectiveStatus(userID, settings.PresenceMode)
	if status == constant.PresenceModeOffline {
		return nil
	}
	s.internal.user.publishPresence(ctx, userID, status)
	return nil
}

// ================================
// 		 HandleDisconnect
// ================================

// HandleDisconnect cleans up the closing connection's presence subscriptions,
// and writes last_seen_at and publishes when the last socket closes.
func (s *Service) HandleDisconnect(ctx context.Context, userID id.User, connID string) error {
	if s.cache.Presence != nil && connID != "" {
		s.cache.Presence.UnsubscribeConn(connID)
	}
	if s.internal.user.connCount(userID) != 0 {
		return nil
	}
	settings, err := s.repo.User.Settings.Get(ctx, userID)
	if err != nil {
		return err
	}
	if settings.PresenceMode == constant.PresenceModeOnline || settings.PresenceMode == constant.PresenceModeDND {
		now := s.clock.Now()
		if _, err := s.repo.User.Presence.UpdateLastSeen(ctx, userID, now); err != nil {
			return err
		}
		s.internal.user.publishLastSeen(ctx, userID, now)
	}
	if settings.PresenceMode == constant.PresenceModeOffline {
		return nil
	}
	s.internal.user.publishPresence(ctx, userID, constant.PresenceModeOffline)
	return nil
}

// ================================
// 		 SubscribePresence
// ================================

// SubscribePresence adds target users to connID's live presence watch list.
// It returns the connection's current watched count.
func (s *Service) SubscribePresence(ctx context.Context, in input.PresenceSubscription) (int, error) {
	if in.UserID == 0 || in.ConnID == "" {
		return 0, errcore.New(ctx, errs.ValidationInvalidInputKey)
	}
	if s.cache.Presence == nil {
		return 0, nil
	}
	count, err := s.cache.Presence.Subscribe(in.ConnID, in.UserID, in.TargetIDs, func() bool {
		return s.sessions.HasConn(in.UserID, in.ConnID)
	})
	if err != nil {
		if errors.Is(err, cache.ErrPresenceSubLimit) {
			return 0, errcore.New(ctx, errs.ValidationInvalidInputKey)
		}
		return 0, err
	}
	return count, nil
}

// ================================
// 		UnsubscribePresence
// ================================

// UnsubscribePresence removes target users from connID's live presence watch list.
// It returns the connection's remaining watched count.
func (s *Service) UnsubscribePresence(ctx context.Context, in input.PresenceSubscription) (int, error) {
	if in.UserID == 0 || in.ConnID == "" {
		return 0, errcore.New(ctx, errs.ValidationInvalidInputKey)
	}
	if s.cache.Presence == nil {
		return 0, nil
	}
	count, err := s.cache.Presence.Unsubscribe(in.ConnID, in.TargetIDs)
	if err != nil {
		if errors.Is(err, cache.ErrPresenceSubLimit) {
			return 0, errcore.New(ctx, errs.ValidationInvalidInputKey)
		}
		return 0, err
	}
	return count, nil
}

// ================================
// 	CheckCanSendFriendRequest
// ================================

// CheckCanSendFriendRequest enforces blocks and who_can_send_friend_requests for a new request.
// Existing friends and already-pending requests are left to the caller.
func (s *Service) CheckCanSendFriendRequest(ctx context.Context, sender, target id.User) error {
	if err := s.shared.access.rejectWhenBlocked(ctx, sender, target); err != nil {
		return err
	}
	pair, err := s.repo.User.Friendship.GetPair(ctx, sender, target)
	if err == nil {
		if pair.Status == constant.FriendshipStatusAccepted || pair.Status == constant.FriendshipStatusPending {
			return nil
		}
	} else if !errcore.IsKey(err, errs.FriendNotFoundKey) {
		return err
	}
	settings, err := s.repo.User.Settings.Get(ctx, target)
	if err != nil {
		return err
	}
	if settings.WhoCanSendFriendRequests == constant.WhoCanSendFriendRequestsNobody {
		return errcore.New(ctx, errs.UserNotAcceptingFriendRequestsKey)
	}
	return nil
}

// ================================
// 		CheckCanCreateDirect
// ================================

// CheckCanCreateDirect enforces blocks and who_can_message when creating a direct chat.
func (s *Service) CheckCanCreateDirect(ctx context.Context, sender, target id.User) error {
	if err := s.shared.access.rejectWhenBlocked(ctx, sender, target); err != nil {
		return err
	}
	settings, err := s.repo.User.Settings.Get(ctx, target)
	if err != nil {
		return err
	}
	if settings.WhoCanMessage != constant.WhoCanMessageFriends {
		return nil
	}
	ok, err := s.acceptedFriends(ctx, sender, target)
	if err != nil {
		return err
	}
	if !ok {
		return errcore.New(ctx, errs.UserNotAcceptingMessagesKey)
	}
	return nil
}

// ================================
// 		CheckCanAddToGroup
// ================================

// CheckCanAddToGroup enforces blocks and who_can_add_to_groups for an admin add.
func (s *Service) CheckCanAddToGroup(ctx context.Context, actor, target id.User) error {
	if err := s.shared.access.rejectWhenBlocked(ctx, actor, target); err != nil {
		return err
	}
	settings, err := s.repo.User.Settings.Get(ctx, target)
	if err != nil {
		return err
	}
	switch settings.WhoCanAddToGroups {
	case constant.WhoCanAddToGroupsNobody:
		return errcore.New(ctx, errs.UserNotAcceptingGroupInvitesKey)
	case constant.WhoCanAddToGroupsFriends:
		ok, err := s.acceptedFriends(ctx, actor, target)
		if err != nil {
			return err
		}
		if !ok {
			return errcore.New(ctx, errs.UserNotAcceptingGroupInvitesKey)
		}
	}
	return nil
}

// ================================
// 		  Helper Functions
// ================================

func (s *Service) canSee(ctx context.Context, viewer, target id.User, visibility constant.Visibility) (bool, error) {
	if viewer == target {
		return true, nil
	}
	switch visibility {
	case constant.VisibilityEveryone:
		return true, nil
	case constant.VisibilityFriends:
		return s.acceptedFriends(ctx, viewer, target)
	default:
		return false, nil
	}
}

func (s *Service) acceptedFriends(ctx context.Context, userID, otherID id.User) (bool, error) {
	pair, err := s.repo.User.Friendship.GetPair(ctx, userID, otherID)
	if err != nil {
		if errcore.IsKey(err, errs.FriendNotFoundKey) {
			return false, nil
		}
		return false, err
	}
	return pair.Status == constant.FriendshipStatusAccepted, nil
}

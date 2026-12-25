package service

import (
	"context"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/input"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/output"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
)

// IsDND reports whether settings suppress push notifications.
func IsDND(settings model.UserSettings) bool {
	return settings.PresenceMode == constant.PresenceModeDND
}

// ================================
// 			Account
// ================================

// Account returns the authenticated user with own presence fields.
func (s *Service) Account(ctx context.Context, in input.Me) (output.Account, error) {

	// Check the caller is a live account
	user, err := s.Me(ctx, in)
	if err != nil {
		return output.Account{}, err
	}

	status, lastSeen, err := s.selfPresence(ctx, in.UserID)
	if err != nil {
		return output.Account{}, err
	}
	return output.Account{User: user, Status: status, LastSeenAt: lastSeen}, nil
}

// ================================
// 			GetSettings
// ================================

// GetSettings returns the authenticated user's settings.
func (s *Service) GetSettings(ctx context.Context, in input.GetSettings) (model.UserSettings, error) {

	// Check the caller is a live account
	if _, err := s.Me(ctx, input.Me{UserID: in.UserID}); err != nil {
		return model.UserSettings{}, err
	}

	return s.repo.User.Settings.Get(ctx, in.UserID)
}

// ================================
// 		  UpdateSettings
// ================================

// UpdateSettings applies a partial settings patch and publishes the result.
func (s *Service) UpdateSettings(ctx context.Context, in input.UpdateSettings) (model.UserSettings, error) {

	// Check the caller is a live account
	if _, err := s.Me(ctx, input.Me{UserID: in.UserID}); err != nil {
		return model.UserSettings{}, err
	}

	// Load the current settings
	current, err := s.repo.User.Settings.Get(ctx, in.UserID)
	if err != nil {
		return model.UserSettings{}, err
	}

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
	if in.WhoCanFriendRequest != nil {
		values["who_can_friend_request"] = *in.WhoCanFriendRequest
	}
	if in.WhoCanAddToGroups != nil {
		values["who_can_add_to_groups"] = *in.WhoCanAddToGroups
	}
	if len(values) == 0 {
		return current, nil
	}

	now := s.clock.Now()
	updated, err := s.repo.User.Settings.Update(ctx, in.UserID, values, now)
	if err != nil {
		return model.UserSettings{}, err
	}

	s.pub.PublishEvent([]id.User{in.UserID}, s.events.UserSettingsUpdated(updated))
	if in.PresenceMode != nil && *in.PresenceMode != current.PresenceMode {
		previous := s.effectiveStatus(in.UserID, current.PresenceMode)
		next := s.effectiveStatus(in.UserID, updated.PresenceMode)
		if previous != next {
			s.publishPresence(ctx, in.UserID, next)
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
	blocked, err := s.blockedEitherWay(ctx, viewer, target)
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
		value := s.effectiveStatus(target, settings.PresenceMode)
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
	if s.connCount(userID) != 1 {
		return nil
	}
	settings, err := s.repo.User.Settings.Get(ctx, userID)
	if err != nil {
		return err
	}
	status := s.effectiveStatus(userID, settings.PresenceMode)
	if status == constant.PresenceModeOffline {
		return nil
	}
	s.publishPresence(ctx, userID, status)
	return nil
}

// ================================
// 		 HandleDisconnect
// ================================

// HandleDisconnect writes last_seen_at and publishes when the last socket closes.
func (s *Service) HandleDisconnect(ctx context.Context, userID id.User) error {
	if s.connCount(userID) != 0 {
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
		s.publishLastSeen(ctx, userID, now)
	}
	if settings.PresenceMode == constant.PresenceModeOffline {
		return nil
	}
	s.publishPresence(ctx, userID, constant.PresenceModeOffline)
	return nil
}

// ================================
// 	CheckCanSendFriendRequest
// ================================

// CheckCanSendFriendRequest enforces blocks and who_can_friend_request for a new request.
// Existing friends and already-pending requests are left to the caller.
func (s *Service) CheckCanSendFriendRequest(ctx context.Context, sender, target id.User) error {
	if err := s.rejectWhenBlocked(ctx, sender, target); err != nil {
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
	if settings.WhoCanFriendRequest == constant.WhoCanFriendRequestNobody {
		return errcore.New(ctx, errs.UserNotAcceptingFriendRequestsKey)
	}
	return nil
}

// ================================
// 		CheckCanCreateDirect
// ================================

// CheckCanCreateDirect enforces blocks and who_can_message when creating a direct chat.
func (s *Service) CheckCanCreateDirect(ctx context.Context, sender, target id.User) error {
	if err := s.rejectWhenBlocked(ctx, sender, target); err != nil {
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
	if err := s.rejectWhenBlocked(ctx, actor, target); err != nil {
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

func (s *Service) selfPresence(ctx context.Context, userID id.User) (string, *timer.Millis, error) {
	settings, err := s.repo.User.Settings.Get(ctx, userID)
	if err != nil {
		return "", nil, err
	}
	presence, err := s.repo.User.Presence.Get(ctx, userID)
	if err != nil {
		return "", nil, err
	}
	return string(s.effectiveStatus(userID, settings.PresenceMode)), presence.LastSeenAt, nil
}

func (s *Service) effectiveStatus(userID id.User, chosen constant.PresenceMode) constant.PresenceMode {
	if !s.hubOnline(userID) {
		return constant.PresenceModeOffline
	}
	return chosen
}

func (s *Service) hubOnline(userID id.User) bool {
	return s.sessions.IsOnline(userID)
}

func (s *Service) connCount(userID id.User) int {
	return s.sessions.ConnCount(userID)
}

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

func (s *Service) blockedEitherWay(ctx context.Context, userID, otherID id.User) (bool, error) {
	if userID == otherID {
		return false, nil
	}
	rows, err := s.repo.User.Block.ListBetween(ctx, userID, otherID)
	if err != nil {
		return false, err
	}
	return len(rows) > 0, nil
}

func (s *Service) rejectWhenBlocked(ctx context.Context, userID, otherID id.User) error {
	blocked, err := s.blockedEitherWay(ctx, userID, otherID)
	if err != nil {
		return err
	}
	if blocked {
		return errcore.New(ctx, errs.BlockAccessDeniedKey)
	}
	return nil
}

func (s *Service) publishPresence(ctx context.Context, userID id.User, status constant.PresenceMode) {
	settings, err := s.repo.User.Settings.Get(ctx, userID)
	if err != nil {
		s.log.WithLevel(logger.Error).Err(err).Int64("user_id", int64(userID)).Msg("load presence settings failed")
		return
	}
	audience, err := s.repo.User.PresenceAudienceIDs(ctx, userID, settings.PresenceVisibility)
	if err != nil {
		s.log.WithLevel(logger.Error).Err(err).Int64("user_id", int64(userID)).Msg("load presence audience failed")
		return
	}

	s.pub.PublishEvent(audience, s.events.UserPresenceChanged(userID, status))
}

func (s *Service) publishLastSeen(ctx context.Context, userID id.User, lastSeenAt timer.Millis) {
	settings, err := s.repo.User.Settings.Get(ctx, userID)
	if err != nil {
		s.log.WithLevel(logger.Error).Err(err).Int64("user_id", int64(userID)).Msg("load last seen settings failed")
		return
	}
	audience, err := s.repo.User.PresenceAudienceIDs(ctx, userID, settings.LastSeenVisibility)
	if err != nil {
		s.log.WithLevel(logger.Error).Err(err).Int64("user_id", int64(userID)).Msg("load last seen audience failed")
		return
	}
	s.pub.PublishEvent(audience, s.events.UserLastSeenUpdated(userID, lastSeenAt))
}

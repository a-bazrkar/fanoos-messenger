package service

import (
	"context"
	"errors"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/input"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/output"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/subscription"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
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

	visChanged := (in.PresenceVisibility != nil && *in.PresenceVisibility != current.PresenceVisibility) ||
		(in.LastSeenVisibility != nil && *in.LastSeenVisibility != current.LastSeenVisibility)

	var nextStatus constant.PresenceMode
	modeChanged := false
	if in.PresenceMode != nil && *in.PresenceMode != current.PresenceMode {
		previousStatus := s.shared.presence.effectiveStatus(in.UserID, current.PresenceMode)
		nextStatus = s.shared.presence.effectiveStatus(in.UserID, updated.PresenceMode)
		modeChanged = previousStatus != nextStatus
	}

	if visChanged {
		s.shared.watch.syncSettings(ctx, in.UserID, updated, modeChanged)
	}
	if modeChanged {
		s.internal.user.publishPresence(in.UserID, nextStatus)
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
	s.internal.user.publishPresence(userID, status)
	return nil
}

// ================================
// 		 HandleDisconnect
// ================================

// HandleDisconnect cleans up the closing connection's user subscriptions,
// and writes last_seen_at and publishes when the last socket closes.
func (s *Service) HandleDisconnect(ctx context.Context, userID id.User, connID string) error {
	s.watchers.UnsubscribeConn(connID)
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
		s.internal.user.publishLastSeen(userID, now)
	}
	if settings.PresenceMode == constant.PresenceModeOffline {
		return nil
	}
	s.internal.user.publishPresence(userID, constant.PresenceModeOffline)
	return nil
}

// ================================
// 		  SetWatchedUsers
// ================================

const watchSubscribeMaxRetries = 4

// SetWatchedUsers replaces connID's watch list with the requested targets and returns
// snapshots for every accepted user in the resulting set. An empty target list clears
// the connection's watches without closing the socket.
func (s *Service) SetWatchedUsers(ctx context.Context, in input.UserSubscription) (output.WatchResult, error) {
	targets := normalizeWatchTargets(in.UserID, in.TargetIDs)
	limit := s.watchers.MaxPerConn()
	if len(targets) == 0 {
		return s.replaceWatchedUsers(ctx, in, nil, limit)
	}
	if len(targets) > limit {
		return output.WatchResult{}, errcore.New(ctx, errs.UserWatchLimitExceededKey)
	}
	return s.replaceWatchedUsers(ctx, in, targets, limit)
}

func (s *Service) replaceWatchedUsers(ctx context.Context, in input.UserSubscription, targets []id.User, limit int) (output.WatchResult, error) {
	alive := func() bool { return s.sessions.HasConn(in.UserID, in.ConnID) }
	if len(targets) == 0 {
		for range watchSubscribeMaxRetries {
			count, err := s.watchers.Replace(in.ConnID, in.UserID, nil, s.watchers.Version(), alive)
			if err != nil {
				if errors.Is(err, subscription.ErrStale) {
					continue
				}
				return output.WatchResult{}, err
			}
			return output.WatchResult{Count: count, Limit: limit, Items: []domain.WatchSnapshot{}}, nil
		}
		return output.WatchResult{}, errcore.New(ctx, errs.ExternalServiceUnavailableKey)
	}

	for range watchSubscribeMaxRetries {
		ver := s.watchers.Version()
		items, snapshots, err := s.resolveWatchTargets(ctx, in.UserID, targets)
		if err != nil {
			return output.WatchResult{}, err
		}
		count, err := s.watchers.Replace(in.ConnID, in.UserID, items, ver, alive)
		if err != nil {
			if errors.Is(err, subscription.ErrStale) {
				continue
			}
			if errors.Is(err, subscription.ErrLimit) {
				return output.WatchResult{}, errcore.New(ctx, errs.UserWatchLimitExceededKey)
			}
			return output.WatchResult{}, err
		}
		return output.WatchResult{Count: count, Limit: limit, Items: snapshots}, nil
	}
	return output.WatchResult{}, errcore.New(ctx, errs.ExternalServiceUnavailableKey)
}

// ================================
// 		  AddWatchedUsers
// ================================

// AddWatchedUsers adds targets that connID is not already watching and returns snapshots
// only for those newly added users. Already-watched IDs are left unchanged.
func (s *Service) AddWatchedUsers(ctx context.Context, in input.UserSubscription) (output.WatchResult, error) {
	targets := normalizeWatchTargets(in.UserID, in.TargetIDs)
	limit := s.watchers.MaxPerConn()
	watched := userIDSet(s.watchers.ListConn(in.ConnID))
	newcomers := make([]id.User, 0, len(targets))
	for _, target := range targets {
		if _, exists := watched[target]; exists {
			continue
		}
		newcomers = append(newcomers, target)
	}
	if len(newcomers) == 0 {
		return output.WatchResult{
			Count: len(s.watchers.ListConn(in.ConnID)),
			Limit: limit,
			Items: []domain.WatchSnapshot{},
		}, nil
	}

	alive := func() bool { return s.sessions.HasConn(in.UserID, in.ConnID) }
	for range watchSubscribeMaxRetries {
		ver := s.watchers.Version()
		items, snapshots, err := s.resolveWatchTargets(ctx, in.UserID, newcomers)
		if err != nil {
			return output.WatchResult{}, err
		}
		count, err := s.watchers.Subscribe(in.ConnID, in.UserID, items, ver, alive)
		if err != nil {
			if errors.Is(err, subscription.ErrStale) {
				continue
			}
			if errors.Is(err, subscription.ErrLimit) {
				return output.WatchResult{}, errcore.New(ctx, errs.UserWatchLimitExceededKey)
			}
			return output.WatchResult{}, err
		}
		return output.WatchResult{Count: count, Limit: limit, Items: snapshots}, nil
	}
	return output.WatchResult{}, errcore.New(ctx, errs.ExternalServiceUnavailableKey)
}

// ================================
// 		RemoveWatchedUsers
// ================================

// RemoveWatchedUsers removes target users from connID's live watch list.
func (s *Service) RemoveWatchedUsers(in input.UserSubscription) output.WatchCount {
	return output.WatchCount{
		Count: s.watchers.Unsubscribe(in.ConnID, in.TargetIDs),
		Limit: s.watchers.MaxPerConn(),
	}
}

// ================================
// 		  GetWatchedUsers
// ================================

// GetWatchedUsers returns every user id currently watched by connID.
func (s *Service) GetWatchedUsers(connID string) output.WatchList {
	ids := s.watchers.ListConn(connID)
	return output.WatchList{
		Count:   len(ids),
		Limit:   s.watchers.MaxPerConn(),
		UserIDs: ids,
	}
}

func normalizeWatchTargets(viewer id.User, targetIDs []id.User) []id.User {
	seen := make(map[id.User]struct{}, len(targetIDs))
	targets := make([]id.User, 0, len(targetIDs))
	for _, target := range targetIDs {
		if target == viewer {
			continue
		}
		if _, dup := seen[target]; dup {
			continue
		}
		seen[target] = struct{}{}
		targets = append(targets, target)
	}
	return targets
}

func (s *Service) resolveWatchTargets(ctx context.Context, viewer id.User, targets []id.User) ([]subscription.Item[id.User, domain.WatchAccess], []domain.WatchSnapshot, error) {
	settingsRows, err := s.repo.User.Settings.GetByUserIDs(ctx, targets)
	if err != nil {
		return nil, nil, err
	}
	presenceRows, err := s.repo.User.Presence.GetByUserIDs(ctx, targets)
	if err != nil {
		return nil, nil, err
	}
	friendIDs, err := s.repo.User.Friendship.ListAcceptedFriendIDs(ctx, viewer)
	if err != nil {
		return nil, nil, err
	}
	blockedIDs, err := s.repo.User.Block.ListBlockedUserIDs(ctx, viewer)
	if err != nil {
		return nil, nil, err
	}

	settingsByID := make(map[id.User]model.UserSettings, len(settingsRows))
	for _, row := range settingsRows {
		settingsByID[row.UserID] = row
	}
	presenceByID := make(map[id.User]model.UserPresence, len(presenceRows))
	for _, row := range presenceRows {
		presenceByID[row.UserID] = row
	}
	friends := userIDSet(friendIDs)
	blocks := userIDSet(blockedIDs)

	items := make([]subscription.Item[id.User, domain.WatchAccess], 0, len(settingsByID))
	snapshots := make([]domain.WatchSnapshot, 0, len(settingsByID))
	for _, target := range targets {
		settings, ok := settingsByID[target]
		if !ok {
			continue
		}
		_, isFriend := friends[target]
		_, isBlocked := blocks[target]
		access := resolveWatchAccess(settings, isFriend, isBlocked)
		items = append(items, subscription.Item[id.User, domain.WatchAccess]{
			Target: target,
			Meta:   access,
		})

		snap := domain.WatchSnapshot{UserID: target}
		if access.Presence {
			status := s.shared.presence.effectiveStatus(target, settings.PresenceMode)
			snap.Status = &status
		}
		if access.LastSeen {
			if p, ok := presenceByID[target]; ok {
				snap.LastSeenAt = p.LastSeenAt
			}
		}
		snapshots = append(snapshots, snap)
	}
	return items, snapshots, nil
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

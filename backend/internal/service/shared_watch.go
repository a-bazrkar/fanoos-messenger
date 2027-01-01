package service

import (
	"context"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/subscription"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
)

type sharedWatch struct{ svc *Service }

func resolveWatchAccess(settings model.UserSettings, isFriend, blocked bool) domain.WatchAccess {
	if blocked {
		return domain.WatchAccess{Blocked: true}
	}
	allowed := func(v constant.Visibility) bool {
		return v == constant.VisibilityEveryone || (v == constant.VisibilityFriends && isFriend)
	}
	return domain.WatchAccess{
		Presence: allowed(settings.PresenceVisibility),
		LastSeen: allowed(settings.LastSeenVisibility),
	}
}

// publishPresence broadcasts user.presence_changed to every watching connection with Presence access.
func (h sharedWatch) publishPresence(target id.User, status constant.PresenceMode) {
	conns := h.svc.watchers.MatchingConns(target, func(a domain.WatchAccess) bool { return a.Presence })
	if len(conns) == 0 {
		return
	}
	h.svc.pub.PublishEventToConns(conns, h.svc.events.UserPresenceChanged(target, &status))
}

// publishLastSeen broadcasts user.last_seen_updated to every watching connection with LastSeen access.
func (h sharedWatch) publishLastSeen(target id.User, lastSeenAt timer.Millis) {
	conns := h.svc.watchers.MatchingConns(target, func(a domain.WatchAccess) bool { return a.LastSeen })
	if len(conns) == 0 {
		return
	}
	h.svc.pub.PublishEventToConns(conns, h.svc.events.UserLastSeenUpdated(target, &lastSeenAt))
}

// profileConns returns every connection watching target that is not blocked in either direction.
func (h sharedWatch) profileConns(target id.User) []string {
	return h.svc.watchers.MatchingConns(target, func(a domain.WatchAccess) bool { return !a.Blocked })
}

// syncSettings re-resolves WatchAccess for every connection watching target after visibility settings change,
// and pushes immediate transition updates (null on downgrade, current value on upgrade).
// If modeChanged is true, upward presence transitions are skipped because the caller publishes the new mode immediately after.
func (h sharedWatch) syncSettings(ctx context.Context, target id.User, settings model.UserSettings, modeChanged bool) {
	viewers := h.svc.watchers.BumpAndTargetViewers(target)
	if len(viewers) == 0 {
		return
	}

	friendIDs, err := h.svc.repo.User.Friendship.ListAcceptedFriendIDs(ctx, target)
	if err != nil {
		h.svc.log.WithLevel(logger.Error).Err(err).Int64("user_id", int64(target)).Msg("watch sync settings: load friends failed")
		return
	}
	blockedIDs, err := h.svc.repo.User.Block.ListBlockedUserIDs(ctx, target)
	if err != nil {
		h.svc.log.WithLevel(logger.Error).Err(err).Int64("user_id", int64(target)).Msg("watch sync settings: load blocks failed")
		return
	}

	friends := userIDSet(friendIDs)
	blocks := userIDSet(blockedIDs)

	transitions := h.svc.watchers.UpdateTarget(target, func(viewer id.User, _ domain.WatchAccess) domain.WatchAccess {
		_, isBlocked := blocks[viewer]
		_, isFriend := friends[viewer]
		return resolveWatchAccess(settings, isFriend, isBlocked)
	})
	h.publishTransitions(ctx, target, &settings, transitions, modeChanged)
}

// syncBlock marks both watch directions between userA and userB as blocked and pushes hidden updates.
func (h sharedWatch) syncBlock(userA, userB id.User) {
	for _, dir := range [2][2]id.User{{userA, userB}, {userB, userA}} {
		target, viewer := dir[0], dir[1]
		transitions := h.svc.watchers.UpdatePair(target, viewer, func(domain.WatchAccess) domain.WatchAccess {
			return domain.WatchAccess{Blocked: true}
		})
		h.publishTransitions(context.Background(), target, nil, transitions, false)
	}
}

// syncPair re-resolves WatchAccess in both directions between userA and userB after an unblock
// or friendship change, and pushes immediate transition updates.
func (h sharedWatch) syncPair(ctx context.Context, userA, userB id.User) {
	watchA := h.svc.watchers.BumpAndHasPair(userA, userB)
	watchB := h.svc.watchers.BumpAndHasPair(userB, userA)
	if !watchA && !watchB {
		return
	}

	blocked, err := h.svc.shared.access.blockedEitherWay(ctx, userA, userB)
	if err != nil {
		h.svc.log.WithLevel(logger.Error).Err(err).Int64("user_a", int64(userA)).Int64("user_b", int64(userB)).Msg("watch sync pair: load blocks failed")
		return
	}
	isFriend := false
	if !blocked {
		isFriend, err = h.svc.acceptedFriends(ctx, userA, userB)
		if err != nil {
			h.svc.log.WithLevel(logger.Error).Err(err).Int64("user_a", int64(userA)).Int64("user_b", int64(userB)).Msg("watch sync pair: load friendship failed")
			return
		}
	}

	for _, pair := range []struct {
		watched bool
		target  id.User
		viewer  id.User
	}{
		{watchA, userA, userB},
		{watchB, userB, userA},
	} {
		if !pair.watched {
			continue
		}
		settings, err := h.svc.repo.User.Settings.Get(ctx, pair.target)
		if err != nil {
			h.svc.log.WithLevel(logger.Error).Err(err).Int64("user_id", int64(pair.target)).Msg("watch sync pair: load settings failed")
			continue
		}
		next := resolveWatchAccess(settings, isFriend, blocked)
		transitions := h.svc.watchers.UpdatePair(pair.target, pair.viewer, func(domain.WatchAccess) domain.WatchAccess {
			return next
		})
		h.publishTransitions(ctx, pair.target, &settings, transitions, false)
	}
}

func (h sharedWatch) publishTransitions(
	ctx context.Context,
	target id.User,
	settings *model.UserSettings,
	transitions []subscription.Transition[id.User, domain.WatchAccess],
	skipShowPresence bool,
) {
	if len(transitions) == 0 {
		return
	}
	var hidePresence, showPresence, hideLastSeen, showLastSeen []string
	for _, tr := range transitions {
		if tr.Old.Presence && !tr.New.Presence {
			hidePresence = append(hidePresence, tr.Conn)
		} else if !tr.Old.Presence && tr.New.Presence && !skipShowPresence {
			showPresence = append(showPresence, tr.Conn)
		}
		if tr.Old.LastSeen && !tr.New.LastSeen {
			hideLastSeen = append(hideLastSeen, tr.Conn)
		} else if !tr.Old.LastSeen && tr.New.LastSeen {
			showLastSeen = append(showLastSeen, tr.Conn)
		}
	}

	if len(hidePresence) > 0 {
		h.svc.pub.PublishEventToConns(hidePresence, h.svc.events.UserPresenceChanged(target, nil))
	}
	if len(showPresence) > 0 && settings != nil {
		status := h.svc.shared.presence.effectiveStatus(target, settings.PresenceMode)
		h.svc.pub.PublishEventToConns(showPresence, h.svc.events.UserPresenceChanged(target, &status))
	}
	if len(hideLastSeen) > 0 {
		h.svc.pub.PublishEventToConns(hideLastSeen, h.svc.events.UserLastSeenUpdated(target, nil))
	}
	if len(showLastSeen) > 0 {
		presence, err := h.svc.repo.User.Presence.Get(ctx, target)
		if err != nil {
			h.svc.log.WithLevel(logger.Error).Err(err).Int64("user_id", int64(target)).Msg("watch transition: load presence failed")
			return
		}
		if presence.LastSeenAt != nil {
			h.svc.pub.PublishEventToConns(showLastSeen, h.svc.events.UserLastSeenUpdated(target, presence.LastSeenAt))
		}
	}
}

func userIDSet(ids []id.User) map[id.User]struct{} {
	if len(ids) == 0 {
		return nil
	}
	set := make(map[id.User]struct{}, len(ids))
	for _, uid := range ids {
		set[uid] = struct{}{}
	}
	return set
}

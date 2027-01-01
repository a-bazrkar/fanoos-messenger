//nolint:all // test file
package service

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/input"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/event"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/subscription"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/repository"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/transport/response"
)

type publishedConnEvent struct {
	conns []string
	event event.Event
}

type recordingWatchPub struct {
	mu     sync.Mutex
	events []publishedConnEvent
}

func (p *recordingWatchPub) PublishEvent([]id.User, event.Event)                    {}
func (p *recordingWatchPub) PublishEventToSession(id.User, id.Session, event.Event) {}
func (p *recordingWatchPub) PublishEventToConns(conns []string, e event.Event) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.events = append(p.events, publishedConnEvent{conns: slices.Clone(conns), event: e})
}

func (p *recordingWatchPub) take() []publishedConnEvent {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := p.events
	p.events = nil
	return out
}

type liveSessions struct {
	mu    sync.RWMutex
	conns map[id.User]map[string]struct{}
}

func newLiveSessions() *liveSessions {
	return &liveSessions{conns: make(map[id.User]map[string]struct{})}
}

func (s *liveSessions) add(user id.User, connID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.conns[user] == nil {
		s.conns[user] = make(map[string]struct{})
	}
	s.conns[user][connID] = struct{}{}
}

func (s *liveSessions) remove(user id.User, connID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.conns[user], connID)
	if len(s.conns[user]) == 0 {
		delete(s.conns, user)
	}
}

func (s *liveSessions) Disconnect(id.User)                    {}
func (s *liveSessions) DisconnectSession(id.User, id.Session) {}
func (s *liveSessions) IsOnline(user id.User) bool            { return s.ConnCount(user) > 0 }
func (s *liveSessions) ConnCount(user id.User) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.conns[user])
}
func (s *liveSessions) HasConn(user id.User, connID string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.conns[user][connID]
	return ok
}
func (s *liveSessions) CheckOnlineStatus(users []id.User) map[id.User]bool {
	out := make(map[id.User]bool, len(users))
	for _, user := range users {
		out[user] = s.IsOnline(user)
	}
	return out
}

func openWatchEnv(t *testing.T, maxPerConn int) (authEnv, *recordingWatchPub, *liveSessions, *subscription.Registry[id.User, domain.WatchAccess]) {
	t.Helper()
	env := openUserEnv(t)
	pub := &recordingWatchPub{}
	sessions := newLiveSessions()
	watchers := subscription.New[id.User, domain.WatchAccess](maxPerConn)
	env.svc.pub = pub
	env.svc.sessions = sessions
	env.svc.watchers = watchers
	return env, pub, sessions, watchers
}

func TestUserWatchPerConnectionDeliveryAndSnapshot(t *testing.T) {
	ctx := context.Background()
	env, pub, sessions, _ := openWatchEnv(t, 10)

	target := registerUser(t, env, "ali", "ali@example.com")
	viewer := registerUser(t, env, "sam", "sam@example.com")

	now := timer.Millis(1_700_000_000_000)
	if _, err := repository.NewUserPresence(env.db).UpdateLastSeen(ctx, target.ID, now); err != nil {
		t.Fatal(err)
	}

	// Viewer has two tabs; only tab-a watches target.
	sessions.add(viewer.ID, "tab-a")
	sessions.add(viewer.ID, "tab-b")
	sessions.add(target.ID, "target-1")

	res, err := env.svc.AddWatchedUsers(ctx, input.UserSubscription{
		UserID: viewer.ID, ConnID: "tab-a", TargetIDs: []id.User{target.ID},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Count != 1 || res.Limit != 10 || len(res.Items) != 1 {
		t.Fatalf("watch result = %+v", res)
	}
	if res.Items[0].UserID != target.ID || res.Items[0].Status == nil || *res.Items[0].Status != constant.PresenceModeOnline ||
		res.Items[0].LastSeenAt == nil || *res.Items[0].LastSeenAt != now {
		t.Fatalf("snapshot = %+v", res.Items[0])
	}

	// Status change goes ONLY to tab-a, NOT tab-b.
	dnd := constant.PresenceModeDND
	if _, err := env.svc.UpdateSettings(ctx, input.UpdateSettings{UserID: target.ID, PresenceMode: &dnd}); err != nil {
		t.Fatal(err)
	}
	events := pub.take()
	assertConnEvent(t, events, constant.EventUserPresenceChanged, "tab-a")
	assertNoConnEvent(t, events, constant.EventUserPresenceChanged, "tab-b")

	// Empty set on tab-a -> list is empty and future disconnect goes to nobody.
	cleared, err := env.svc.SetWatchedUsers(ctx, input.UserSubscription{UserID: viewer.ID, ConnID: "tab-a"})
	if err != nil {
		t.Fatal(err)
	}
	if cleared.Count != 0 || cleared.Limit != 10 || len(cleared.Items) != 0 {
		t.Fatalf("cleared = %+v", cleared)
	}
	if list := env.svc.GetWatchedUsers("tab-a"); list.Count != 0 || len(list.UserIDs) != 0 {
		t.Fatalf("list after clear = %+v", list)
	}

	sessions.remove(target.ID, "target-1")
	if err := env.svc.HandleDisconnect(ctx, target.ID, "target-1"); err != nil {
		t.Fatal(err)
	}
	if events := pub.take(); len(events) != 0 {
		t.Fatalf("unexpected events after clear: %+v", events)
	}
}

func TestUserWatchLiveVisibilityTransitions(t *testing.T) {
	ctx := context.Background()
	env, pub, sessions, watchers := openWatchEnv(t, 10)

	target := registerUser(t, env, "ali", "ali@example.com")
	friend := registerUser(t, env, "sam", "sam@example.com")
	stranger := registerUser(t, env, "pat", "pat@example.com")

	now := timer.Millis(1_700_000_000_000)
	if _, err := repository.NewUserPresence(env.db).UpdateLastSeen(ctx, target.ID, now); err != nil {
		t.Fatal(err)
	}
	// Make friend an accepted friend of target.
	if _, err := env.svc.SendFriendRequest(ctx, input.SendFriendRequest{UserID: target.ID, OtherID: friend.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := env.svc.AcceptFriendRequest(ctx, input.AcceptFriendRequest{UserID: friend.ID, OtherID: target.ID}); err != nil {
		t.Fatal(err)
	}

	sessions.add(target.ID, "t-1")
	sessions.add(friend.ID, "f-1")
	sessions.add(stranger.ID, "s-1")

	if _, err := env.svc.AddWatchedUsers(ctx, input.UserSubscription{UserID: friend.ID, ConnID: "f-1", TargetIDs: []id.User{target.ID}}); err != nil {
		t.Fatal(err)
	}
	if _, err := env.svc.AddWatchedUsers(ctx, input.UserSubscription{UserID: stranger.ID, ConnID: "s-1", TargetIDs: []id.User{target.ID}}); err != nil {
		t.Fatal(err)
	}
	pub.take()

	// Target switches visibility to friends -> stranger receives hidden (nil) presence & last_seen,
	// friend receives nothing (still allowed), and stranger stays in the watch list.
	friendsVis := constant.VisibilityFriends
	if _, err := env.svc.UpdateSettings(ctx, input.UpdateSettings{
		UserID: target.ID, PresenceVisibility: &friendsVis, LastSeenVisibility: &friendsVis,
	}); err != nil {
		t.Fatal(err)
	}
	events := pub.take()
	assertPresencePayload(t, events, "s-1", nil)
	assertLastSeenPayload(t, events, "s-1", nil)
	assertNoConnEvent(t, events, constant.EventUserPresenceChanged, "f-1")
	if got := watchers.MatchingConns(target.ID, nil); len(got) != 2 {
		t.Fatalf("stranger should remain in watch list, got %v", got)
	}

	// Target switches back to everyone -> stranger immediately receives current online status & last_seen.
	everyone := constant.VisibilityEveryone
	if _, err := env.svc.UpdateSettings(ctx, input.UpdateSettings{
		UserID: target.ID, PresenceVisibility: &everyone, LastSeenVisibility: &everyone,
	}); err != nil {
		t.Fatal(err)
	}
	events = pub.take()
	online := string(constant.PresenceModeOnline)
	assertPresencePayload(t, events, "s-1", &online)
	assertLastSeenPayload(t, events, "s-1", &now)
	assertNoConnEvent(t, events, constant.EventUserPresenceChanged, "f-1")

	// Simultaneous mode change (online -> dnd) AND visibility downgrade (everyone -> nobody):
	// both watchers receive nil (hidden), NOT dnd.
	dnd := constant.PresenceModeDND
	nobody := constant.VisibilityNobody
	if _, err := env.svc.UpdateSettings(ctx, input.UpdateSettings{
		UserID: target.ID, PresenceMode: &dnd, PresenceVisibility: &nobody,
	}); err != nil {
		t.Fatal(err)
	}
	events = pub.take()
	assertPresencePayload(t, events, "f-1", nil)
	assertPresencePayload(t, events, "s-1", nil)
	if len(events) != 1 {
		t.Fatalf("expected exactly 1 hidden presence broadcast, got %+v", events)
	}
}

func TestUserWatchBlockUnblockAndFriendshipTransitions(t *testing.T) {
	ctx := context.Background()
	env, pub, sessions, watchers := openWatchEnv(t, 10)

	ali := registerUser(t, env, "ali", "ali@example.com")
	sam := registerUser(t, env, "sam", "sam@example.com")

	now := timer.Millis(1_700_000_000_000)
	if _, err := repository.NewUserPresence(env.db).UpdateLastSeen(ctx, ali.ID, now); err != nil {
		t.Fatal(err)
	}
	friendsVis := constant.VisibilityFriends
	if _, err := env.svc.UpdateSettings(ctx, input.UpdateSettings{
		UserID: ali.ID, PresenceVisibility: &friendsVis, LastSeenVisibility: &friendsVis,
	}); err != nil {
		t.Fatal(err)
	}

	sessions.add(ali.ID, "ali-1")
	sessions.add(sam.ID, "sam-1")

	// Sam (not a friend) watches Ali (friends-only): snapshot has nil fields, but Sam is in watch list.
	res, err := env.svc.AddWatchedUsers(ctx, input.UserSubscription{UserID: sam.ID, ConnID: "sam-1", TargetIDs: []id.User{ali.ID}})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Items) != 1 || res.Items[0].Status != nil || res.Items[0].LastSeenAt != nil {
		t.Fatalf("non-friend snapshot = %+v", res.Items)
	}
	pub.take()

	// Accept friendship -> Sam immediately receives Ali's online status and last_seen.
	if _, err := env.svc.SendFriendRequest(ctx, input.SendFriendRequest{UserID: ali.ID, OtherID: sam.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := env.svc.AcceptFriendRequest(ctx, input.AcceptFriendRequest{UserID: sam.ID, OtherID: ali.ID}); err != nil {
		t.Fatal(err)
	}
	events := pub.take()
	online := string(constant.PresenceModeOnline)
	assertPresencePayload(t, events, "sam-1", &online)
	assertLastSeenPayload(t, events, "sam-1", &now)

	// Unfriend -> Sam immediately receives nil presence and nil last_seen.
	if err := env.svc.RemoveFriendship(ctx, input.RemoveFriendship{UserID: ali.ID, OtherID: sam.ID}); err != nil {
		t.Fatal(err)
	}
	events = pub.take()
	assertPresencePayload(t, events, "sam-1", nil)
	assertLastSeenPayload(t, events, "sam-1", nil)

	// Switch Ali to everyone, then block Sam -> Sam receives nil, stays in watch list (Blocked=true),
	// and profileConns excludes Sam.
	everyone := constant.VisibilityEveryone
	if _, err := env.svc.UpdateSettings(ctx, input.UpdateSettings{
		UserID: ali.ID, PresenceVisibility: &everyone, LastSeenVisibility: &everyone,
	}); err != nil {
		t.Fatal(err)
	}
	pub.take()

	if _, err := env.svc.BlockUser(ctx, input.BlockUser{UserID: ali.ID, OtherID: sam.ID}); err != nil {
		t.Fatal(err)
	}
	events = pub.take()
	assertPresencePayload(t, events, "sam-1", nil)
	assertLastSeenPayload(t, events, "sam-1", nil)
	if got := env.svc.shared.watch.profileConns(ali.ID); len(got) != 0 {
		t.Fatalf("blocked watcher in profileConns: %v", got)
	}
	if got := watchers.MatchingConns(ali.ID, nil); !slices.Equal(got, []string{"sam-1"}) {
		t.Fatalf("blocked watcher removed from watch list: %v", got)
	}

	// Unblock Sam -> Sam immediately receives current online status and last_seen again.
	if err := env.svc.UnblockUser(ctx, input.UnblockUser{UserID: ali.ID, OtherID: sam.ID}); err != nil {
		t.Fatal(err)
	}
	events = pub.take()
	assertPresencePayload(t, events, "sam-1", &online)
	assertLastSeenPayload(t, events, "sam-1", &now)
}

func TestUserWatchLimitReturnsDedicatedErrorKey(t *testing.T) {
	ctx := context.Background()
	env, _, sessions, _ := openWatchEnv(t, 1)

	viewer := registerUser(t, env, "sam", "sam@example.com")
	u1 := registerUser(t, env, "u1", "u1@example.com")
	u2 := registerUser(t, env, "u2", "u2@example.com")
	sessions.add(viewer.ID, "c-1")

	_, err := env.svc.AddWatchedUsers(ctx, input.UserSubscription{
		UserID: viewer.ID, ConnID: "c-1", TargetIDs: []id.User{u1.ID, u2.ID},
	})
	if !errors.Is(err, errcore.New(ctx, errs.UserWatchLimitExceededKey)) {
		t.Fatalf("err = %v, want user.watch_limit_exceeded", err)
	}
}

func TestUserWatchSetReplaceAndAddNewcomersOnly(t *testing.T) {
	ctx := context.Background()
	env, _, sessions, _ := openWatchEnv(t, 2)

	viewer := registerUser(t, env, "sam", "sam@example.com")
	u1 := registerUser(t, env, "u1", "u1@example.com")
	u2 := registerUser(t, env, "u2", "u2@example.com")
	u3 := registerUser(t, env, "u3", "u3@example.com")
	sessions.add(viewer.ID, "c-1")

	set, err := env.svc.SetWatchedUsers(ctx, input.UserSubscription{
		UserID: viewer.ID, ConnID: "c-1", TargetIDs: []id.User{u1.ID, u1.ID, u2.ID},
	})
	if err != nil {
		t.Fatal(err)
	}
	if set.Count != 2 || len(set.Items) != 2 {
		t.Fatalf("set result = %+v", set)
	}

	added, err := env.svc.AddWatchedUsers(ctx, input.UserSubscription{
		UserID: viewer.ID, ConnID: "c-1", TargetIDs: []id.User{u1.ID},
	})
	if err != nil {
		t.Fatal(err)
	}
	if added.Count != 2 || len(added.Items) != 0 {
		t.Fatalf("re-add already watched = %+v", added)
	}

	replaced, err := env.svc.SetWatchedUsers(ctx, input.UserSubscription{
		UserID: viewer.ID, ConnID: "c-1", TargetIDs: []id.User{u2.ID, u3.ID},
	})
	if err != nil {
		t.Fatal(err)
	}
	if replaced.Count != 2 || len(replaced.Items) != 2 {
		t.Fatalf("replace at cap = %+v", replaced)
	}
	got := env.svc.GetWatchedUsers("c-1")
	if got.Count != 2 {
		t.Fatalf("get after replace = %+v", got)
	}
	ids := map[id.User]struct{}{}
	for _, uid := range got.UserIDs {
		ids[uid] = struct{}{}
	}
	if _, ok := ids[u1.ID]; ok {
		t.Fatalf("u1 should have been dropped: %+v", got.UserIDs)
	}
	if _, ok := ids[u2.ID]; !ok {
		t.Fatalf("u2 should remain: %+v", got.UserIDs)
	}
	if _, ok := ids[u3.ID]; !ok {
		t.Fatalf("u3 should be added: %+v", got.UserIDs)
	}

	removed := env.svc.RemoveWatchedUsers(input.UserSubscription{
		UserID: viewer.ID, ConnID: "c-1", TargetIDs: []id.User{u2.ID},
	})
	if removed.Count != 1 {
		t.Fatalf("remove = %+v", removed)
	}
}

func assertConnEvent(t *testing.T, events []publishedConnEvent, name constant.EventName, connID string) {
	t.Helper()
	for _, ev := range events {
		if ev.event.Name == name && slices.Contains(ev.conns, connID) {
			return
		}
	}
	t.Fatalf("missing event %s for conn %s in %+v", name, connID, events)
}

func assertNoConnEvent(t *testing.T, events []publishedConnEvent, name constant.EventName, connID string) {
	t.Helper()
	for _, ev := range events {
		if ev.event.Name == name && slices.Contains(ev.conns, connID) {
			t.Fatalf("unexpected event %s for conn %s in %+v", name, connID, events)
		}
	}
}

func assertPresencePayload(t *testing.T, events []publishedConnEvent, connID string, want *string) {
	t.Helper()
	for _, ev := range events {
		if ev.event.Name != constant.EventUserPresenceChanged || !slices.Contains(ev.conns, connID) {
			continue
		}
		data, ok := ev.event.Data.(response.UserPresence)
		if !ok {
			t.Fatalf("unexpected payload type %T", ev.event.Data)
		}
		if (want == nil) != (data.Status == nil) || (want != nil && *want != *data.Status) {
			t.Fatalf("conn %s presence status = %v, want %v", connID, data.Status, want)
		}
		return
	}
	t.Fatalf("missing presence event for conn %s in %+v", connID, events)
}

func assertLastSeenPayload(t *testing.T, events []publishedConnEvent, connID string, want *timer.Millis) {
	t.Helper()
	for _, ev := range events {
		if ev.event.Name != constant.EventUserLastSeenUpdated || !slices.Contains(ev.conns, connID) {
			continue
		}
		data, ok := ev.event.Data.(response.UserLastSeen)
		if !ok {
			t.Fatalf("unexpected payload type %T", ev.event.Data)
		}
		if (want == nil) != (data.LastSeenAt == nil) || (want != nil && *want != *data.LastSeenAt) {
			t.Fatalf("conn %s last_seen = %v, want %v", connID, data.LastSeenAt, want)
		}
		return
	}
	t.Fatalf("missing last_seen event for conn %s in %+v", connID, events)
}

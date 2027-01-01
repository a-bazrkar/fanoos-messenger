//nolint:all // test file
package service

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/input"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/event"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/repository"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/service/cache"
)

type publishedEvent struct {
	to    []id.User
	event event.Event
}

type recordingPresencePub struct {
	mu     sync.Mutex
	events []publishedEvent
}

func (p *recordingPresencePub) PublishEvent(to []id.User, e event.Event) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.events = append(p.events, publishedEvent{to: slices.Clone(to), event: e})
}

func (p *recordingPresencePub) PublishEventToSession(id.User, id.Session, event.Event) {}

func (p *recordingPresencePub) take() []publishedEvent {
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

func openPresenceSubEnv(t *testing.T, maxPerConn int) (authEnv, *recordingPresencePub, *liveSessions, *cache.Presence) {
	t.Helper()
	env := openUserEnv(t)
	pub := &recordingPresencePub{}
	sessions := newLiveSessions()
	presence := cache.NewPresence(maxPerConn)
	env.svc.pub = pub
	env.svc.sessions = sessions
	env.svc.cache.Presence = presence
	return env, pub, sessions, presence
}

func TestPresenceSubscriptionDeliversPresenceAndLastSeen(t *testing.T) {
	ctx := context.Background()
	env, pub, sessions, presence := openPresenceSubEnv(t, 10)

	target := registerUser(t, env, "ali", "ali@example.com")
	viewer := registerUser(t, env, "sam", "sam@example.com")

	sessions.add(viewer.ID, "viewer-1")
	count, err := env.svc.SubscribePresence(ctx, input.PresenceSubscription{
		UserID: viewer.ID, ConnID: "viewer-1", TargetIDs: []id.User{target.ID},
	})
	if err != nil || count != 1 {
		t.Fatalf("subscribe count=%d err=%v", count, err)
	}

	// Target connects -> viewer receives user.presence_changed (online).
	sessions.add(target.ID, "target-1")
	if err := env.svc.HandleConnect(ctx, target.ID); err != nil {
		t.Fatal(err)
	}
	events := pub.take()
	assertEventRecipient(t, events, constant.EventUserPresenceChanged, viewer.ID)

	// Target changes mode to DND -> viewer receives user.presence_changed.
	dnd := constant.PresenceModeDND
	if _, err := env.svc.UpdateSettings(ctx, input.UpdateSettings{UserID: target.ID, PresenceMode: &dnd}); err != nil {
		t.Fatal(err)
	}
	events = pub.take()
	assertEventRecipient(t, events, constant.EventUserPresenceChanged, viewer.ID)

	// Target disconnects -> viewer receives both last_seen_updated and presence_changed.
	sessions.remove(target.ID, "target-1")
	if err := env.svc.HandleDisconnect(ctx, target.ID, "target-1"); err != nil {
		t.Fatal(err)
	}
	events = pub.take()
	assertEventRecipient(t, events, constant.EventUserLastSeenUpdated, viewer.ID)
	assertEventRecipient(t, events, constant.EventUserPresenceChanged, viewer.ID)

	// Viewer unsubscribes -> no longer receives updates.
	remaining, err := env.svc.UnsubscribePresence(ctx, input.PresenceSubscription{
		UserID: viewer.ID, ConnID: "viewer-1", TargetIDs: []id.User{target.ID},
	})
	if err != nil || remaining != 0 {
		t.Fatalf("unsubscribe remaining=%d err=%v", remaining, err)
	}
	sessions.add(target.ID, "target-2")
	if err := env.svc.HandleConnect(ctx, target.ID); err != nil {
		t.Fatal(err)
	}
	if events := pub.take(); len(events) != 0 {
		t.Fatalf("received events after unsubscribe: %+v", events)
	}
	if presence.ConnCount() != 0 || presence.TargetCount() != 0 {
		t.Fatalf("leaked entries conns=%d targets=%d", presence.ConnCount(), presence.TargetCount())
	}
}

func TestPresenceSubscriptionRespectsVisibility(t *testing.T) {
	ctx := context.Background()
	env, pub, sessions, _ := openPresenceSubEnv(t, 10)

	target := registerUser(t, env, "ali", "ali@example.com")
	friend := registerUser(t, env, "sam", "sam@example.com")
	stranger := registerUser(t, env, "pat", "pat@example.com")

	now := timer.Millis(1_700_000_000_000)
	if _, err := repository.NewUserFriendship(env.db).Create(ctx, &model.UserFriendship{
		RequesterID: target.ID, AddresseeID: friend.ID,
		Status: constant.FriendshipStatusAccepted, CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}

	sessions.add(stranger.ID, "stranger-1")
	if _, err := env.svc.SubscribePresence(ctx, input.PresenceSubscription{
		UserID: stranger.ID, ConnID: "stranger-1", TargetIDs: []id.User{target.ID},
	}); err != nil {
		t.Fatal(err)
	}

	// visibility=friends: friend gets updates, subscribed non-friend does not.
	friends := constant.VisibilityFriends
	if _, err := env.svc.UpdateSettings(ctx, input.UpdateSettings{
		UserID: target.ID, PresenceVisibility: &friends, LastSeenVisibility: &friends,
	}); err != nil {
		t.Fatal(err)
	}
	pub.take()

	sessions.add(target.ID, "target-1")
	if err := env.svc.HandleConnect(ctx, target.ID); err != nil {
		t.Fatal(err)
	}
	events := pub.take()
	assertEventRecipient(t, events, constant.EventUserPresenceChanged, friend.ID)
	assertNoEventRecipient(t, events, constant.EventUserPresenceChanged, stranger.ID)

	// visibility=nobody: neither friend nor subscriber receives anything.
	nobody := constant.VisibilityNobody
	if _, err := env.svc.UpdateSettings(ctx, input.UpdateSettings{
		UserID: target.ID, PresenceVisibility: &nobody, LastSeenVisibility: &nobody,
	}); err != nil {
		t.Fatal(err)
	}
	pub.take()

	sessions.remove(target.ID, "target-1")
	if err := env.svc.HandleDisconnect(ctx, target.ID, "target-1"); err != nil {
		t.Fatal(err)
	}
	if events := pub.take(); len(events) != 0 {
		t.Fatalf("nobody visibility published events: %+v", events)
	}
}

func TestPresenceSubscriptionRespectsBlocksBothDirections(t *testing.T) {
	ctx := context.Background()
	env, pub, sessions, _ := openPresenceSubEnv(t, 10)

	target := registerUser(t, env, "ali", "ali@example.com")
	blockedByTarget := registerUser(t, env, "sam", "sam@example.com")
	blockingTarget := registerUser(t, env, "pat", "pat@example.com")
	allowed := registerUser(t, env, "bob", "bob@example.com")

	for _, pair := range []struct {
		u id.User
		c string
	}{
		{blockedByTarget.ID, "c-1"},
		{blockingTarget.ID, "c-2"},
		{allowed.ID, "c-3"},
	} {
		sessions.add(pair.u, pair.c)
		if _, err := env.svc.SubscribePresence(ctx, input.PresenceSubscription{
			UserID: pair.u, ConnID: pair.c, TargetIDs: []id.User{target.ID},
		}); err != nil {
			t.Fatal(err)
		}
	}

	// Blocks created AFTER subscribing must stop live presence delivery immediately.
	if _, err := env.svc.BlockUser(ctx, input.BlockUser{UserID: target.ID, OtherID: blockedByTarget.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := env.svc.BlockUser(ctx, input.BlockUser{UserID: blockingTarget.ID, OtherID: target.ID}); err != nil {
		t.Fatal(err)
	}
	pub.take()

	sessions.add(target.ID, "t-1")
	if err := env.svc.HandleConnect(ctx, target.ID); err != nil {
		t.Fatal(err)
	}
	events := pub.take()
	assertEventRecipient(t, events, constant.EventUserPresenceChanged, allowed.ID)
	assertNoEventRecipient(t, events, constant.EventUserPresenceChanged, blockedByTarget.ID)
	assertNoEventRecipient(t, events, constant.EventUserPresenceChanged, blockingTarget.ID)

	// Unblocking resumes delivery to the still-subscribed viewer.
	if err := env.svc.UnblockUser(ctx, input.UnblockUser{UserID: target.ID, OtherID: blockedByTarget.ID}); err != nil {
		t.Fatal(err)
	}
	pub.take()

	sessions.remove(target.ID, "t-1")
	if err := env.svc.HandleDisconnect(ctx, target.ID, "t-1"); err != nil {
		t.Fatal(err)
	}
	events = pub.take()
	assertEventRecipient(t, events, constant.EventUserPresenceChanged, blockedByTarget.ID)
	assertEventRecipient(t, events, constant.EventUserLastSeenUpdated, blockedByTarget.ID)
	assertNoEventRecipient(t, events, constant.EventUserPresenceChanged, blockingTarget.ID)
}

func TestPresenceSubscriptionDeduplicatesWithFriends(t *testing.T) {
	ctx := context.Background()
	env, pub, sessions, _ := openPresenceSubEnv(t, 10)

	target := registerUser(t, env, "ali", "ali@example.com")
	friend := registerUser(t, env, "sam", "sam@example.com")

	now := timer.Millis(1_700_000_000_000)
	if _, err := repository.NewUserFriendship(env.db).Create(ctx, &model.UserFriendship{
		RequesterID: target.ID, AddresseeID: friend.ID,
		Status: constant.FriendshipStatusAccepted, CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}

	sessions.add(friend.ID, "friend-1")
	if _, err := env.svc.SubscribePresence(ctx, input.PresenceSubscription{
		UserID: friend.ID, ConnID: "friend-1", TargetIDs: []id.User{target.ID},
	}); err != nil {
		t.Fatal(err)
	}

	sessions.add(target.ID, "target-1")
	if err := env.svc.HandleConnect(ctx, target.ID); err != nil {
		t.Fatal(err)
	}
	events := pub.take()
	if len(events) != 1 || events[0].event.Name != constant.EventUserPresenceChanged {
		t.Fatalf("events = %+v", events)
	}
	if !slices.Equal(events[0].to, []id.User{friend.ID}) {
		t.Fatalf("audience had duplicates = %v, want [%d]", events[0].to, friend.ID)
	}
}

func TestPresenceSubscriptionCleanupOnPartialDisconnect(t *testing.T) {
	ctx := context.Background()
	env, pub, sessions, presence := openPresenceSubEnv(t, 10)

	targetA := registerUser(t, env, "ali", "ali@example.com")
	targetB := registerUser(t, env, "bob", "bob@example.com")
	viewer := registerUser(t, env, "sam", "sam@example.com")

	sessions.add(viewer.ID, "tab-a")
	sessions.add(viewer.ID, "tab-b")
	if _, err := env.svc.SubscribePresence(ctx, input.PresenceSubscription{
		UserID: viewer.ID, ConnID: "tab-a", TargetIDs: []id.User{targetA.ID},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := env.svc.SubscribePresence(ctx, input.PresenceSubscription{
		UserID: viewer.ID, ConnID: "tab-b", TargetIDs: []id.User{targetB.ID},
	}); err != nil {
		t.Fatal(err)
	}

	// Closing tab-a (while tab-b stays connected) must clean up tab-a's watch on targetA,
	// while keeping tab-b's watch on targetB.
	sessions.remove(viewer.ID, "tab-a")
	if err := env.svc.HandleDisconnect(ctx, viewer.ID, "tab-a"); err != nil {
		t.Fatal(err)
	}

	sessions.add(targetA.ID, "ta-1")
	if err := env.svc.HandleConnect(ctx, targetA.ID); err != nil {
		t.Fatal(err)
	}
	if events := pub.take(); len(events) != 0 {
		t.Fatalf("targetA still delivered after tab-a closed: %+v", events)
	}

	sessions.add(targetB.ID, "tb-1")
	if err := env.svc.HandleConnect(ctx, targetB.ID); err != nil {
		t.Fatal(err)
	}
	assertEventRecipient(t, pub.take(), constant.EventUserPresenceChanged, viewer.ID)

	sessions.remove(viewer.ID, "tab-b")
	if err := env.svc.HandleDisconnect(ctx, viewer.ID, "tab-b"); err != nil {
		t.Fatal(err)
	}
	if presence.ConnCount() != 0 || presence.TargetCount() != 0 {
		t.Fatalf("leaked entries conns=%d targets=%d", presence.ConnCount(), presence.TargetCount())
	}
}

func TestPresenceSubscriptionCapReturnsInvalidInput(t *testing.T) {
	ctx := context.Background()
	env, _, sessions, _ := openPresenceSubEnv(t, 2)

	viewer := registerUser(t, env, "sam", "sam@example.com")
	sessions.add(viewer.ID, "c-1")

	_, err := env.svc.SubscribePresence(ctx, input.PresenceSubscription{
		UserID: viewer.ID, ConnID: "c-1", TargetIDs: []id.User{100, 101, 102},
	})
	if !errors.Is(err, errcore.New(ctx, errs.ValidationInvalidInputKey)) {
		t.Fatalf("err = %v, want validation.invalid_input", err)
	}
}

func assertEventRecipient(t *testing.T, events []publishedEvent, name constant.EventName, recipient id.User) {
	t.Helper()
	for _, ev := range events {
		if ev.event.Name == name && slices.Contains(ev.to, recipient) {
			return
		}
	}
	t.Fatalf("missing event %s for recipient %d in %+v", name, recipient, events)
}

func assertNoEventRecipient(t *testing.T, events []publishedEvent, name constant.EventName, recipient id.User) {
	t.Helper()
	for _, ev := range events {
		if ev.event.Name == name && slices.Contains(ev.to, recipient) {
			t.Fatalf("unexpected event %s for recipient %d in %+v", name, recipient, events)
		}
	}
}

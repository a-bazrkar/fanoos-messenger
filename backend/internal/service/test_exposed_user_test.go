//nolint:all // test file
package service

import (
	"context"
	"errors"
	"testing"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/input"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/repository"
)

type stubSessions struct {
	counts map[id.User]int
	conns  map[id.User]map[string]struct{}
}

func (s stubSessions) Disconnect(id.User)                    {}
func (s stubSessions) DisconnectSession(id.User, id.Session) {}
func (s stubSessions) IsOnline(user id.User) bool            { return s.counts[user] > 0 }
func (s stubSessions) ConnCount(user id.User) int            { return s.counts[user] }
func (s stubSessions) HasConn(user id.User, connID string) bool {
	if s.conns == nil {
		return s.counts[user] > 0
	}
	_, ok := s.conns[user][connID]
	return ok
}
func (s stubSessions) CheckOnlineStatus(users []id.User) map[id.User]bool {
	out := make(map[id.User]bool, len(users))
	for _, user := range users {
		out[user] = s.IsOnline(user)
	}
	return out
}

func TestRegisterInsertsDefaultSettingsAndPresence(t *testing.T) {
	ctx := context.Background()
	env := openUserEnv(t)

	registered, err := env.svc.Register(ctx, input.Register{
		Username: "ali", Email: "ali@example.com", Password: "password1",
		DisplayName: "Ali", SessionKey: "phone-1",
	})
	if err != nil {
		t.Fatal(err)
	}

	settings, err := repository.NewUserSettings(env.db).Get(ctx, registered.User.ID)
	if err != nil {
		t.Fatal(err)
	}
	if settings.PresenceMode != constant.PresenceModeOnline ||
		settings.PresenceVisibility != constant.VisibilityEveryone ||
		settings.LastSeenVisibility != constant.VisibilityEveryone ||
		settings.WhoCanMessage != constant.WhoCanMessageEveryone ||
		settings.WhoCanSendFriendRequests != constant.WhoCanSendFriendRequestsEveryone ||
		settings.WhoCanAddToGroups != constant.WhoCanAddToGroupsEveryone {
		t.Fatalf("settings = %+v", settings)
	}

	presence, err := repository.NewUserPresence(env.db).Get(ctx, registered.User.ID)
	if err != nil {
		t.Fatal(err)
	}
	if presence.LastSeenAt != nil {
		t.Fatalf("last_seen_at = %v", presence.LastSeenAt)
	}
}

func TestLastDisconnectWritesLastSeenWhenOnline(t *testing.T) {
	ctx := context.Background()
	env := openUserEnv(t)
	user := registerUser(t, env, "ali", "ali@example.com")

	sessions := stubSessions{counts: map[id.User]int{user.ID: 0}}
	env.svc.sessions = sessions
	if err := env.svc.HandleDisconnect(ctx, user.ID, "conn-1"); err != nil {
		t.Fatal(err)
	}
	presence, err := repository.NewUserPresence(env.db).Get(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if presence.LastSeenAt == nil {
		t.Fatal("expected last_seen_at after last disconnect")
	}
}

func TestLastDisconnectWritesLastSeenWhenDND(t *testing.T) {
	ctx := context.Background()
	env := openUserEnv(t)
	user := registerUser(t, env, "ali", "ali@example.com")

	status := constant.PresenceModeDND
	if _, err := env.svc.UpdateSettings(ctx, input.UpdateSettings{UserID: user.ID, PresenceMode: &status}); err != nil {
		t.Fatal(err)
	}
	env.svc.sessions = stubSessions{counts: map[id.User]int{user.ID: 0}}
	if err := env.svc.HandleDisconnect(ctx, user.ID, "conn-1"); err != nil {
		t.Fatal(err)
	}
	presence, err := repository.NewUserPresence(env.db).Get(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if presence.LastSeenAt == nil {
		t.Fatal("expected last_seen_at after last disconnect in dnd")
	}
}

func TestLastDisconnectSkipsLastSeenWhenOfflineStatus(t *testing.T) {
	ctx := context.Background()
	env := openUserEnv(t)
	user := registerUser(t, env, "ali", "ali@example.com")

	status := constant.PresenceModeOffline
	if _, err := env.svc.UpdateSettings(ctx, input.UpdateSettings{UserID: user.ID, PresenceMode: &status}); err != nil {
		t.Fatal(err)
	}
	env.svc.sessions = stubSessions{counts: map[id.User]int{user.ID: 0}}
	if err := env.svc.HandleDisconnect(ctx, user.ID, "conn-1"); err != nil {
		t.Fatal(err)
	}
	presence, err := repository.NewUserPresence(env.db).Get(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if presence.LastSeenAt != nil {
		t.Fatalf("last_seen_at = %v", presence.LastSeenAt)
	}
}

func TestVisiblePresenceHidesByVisibilityAndBlocks(t *testing.T) {
	ctx := context.Background()
	env := openUserEnv(t)
	target := registerUser(t, env, "ali", "ali@example.com")
	friend := registerUser(t, env, "sam", "sam@example.com")
	peer := registerUser(t, env, "pat", "pat@example.com")
	blocked := registerUser(t, env, "bob", "bob@example.com")

	now := timer.Millis(1_700_000_000_000)
	if _, err := repository.NewUserFriendship(env.db).Create(ctx, &model.UserFriendship{
		RequesterID: target.ID, AddresseeID: friend.ID,
		Status: constant.FriendshipStatusAccepted, CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := repository.NewUserBlock(env.db).Create(ctx, &model.UserBlock{
		BlockerID: blocked.ID, BlockedID: target.ID, BlockedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := repository.NewUserPresence(env.db).UpdateLastSeen(ctx, target.ID, now); err != nil {
		t.Fatal(err)
	}
	env.svc.sessions = stubSessions{counts: map[id.User]int{target.ID: 1}}

	status, lastSeen, err := env.svc.VisiblePresence(ctx, peer.ID, target.ID)
	if err != nil {
		t.Fatal(err)
	}
	if status == nil || *status != constant.PresenceModeOnline || lastSeen == nil || *lastSeen != now {
		t.Fatalf("everyone visibility status=%v lastSeen=%v", status, lastSeen)
	}

	friends := constant.VisibilityFriends
	if _, err := env.svc.UpdateSettings(ctx, input.UpdateSettings{
		UserID: target.ID, PresenceVisibility: &friends, LastSeenVisibility: &friends,
	}); err != nil {
		t.Fatal(err)
	}
	status, lastSeen, err = env.svc.VisiblePresence(ctx, peer.ID, target.ID)
	if err != nil {
		t.Fatal(err)
	}
	if status != nil || lastSeen != nil {
		t.Fatalf("non-friend peer saw presence status=%v lastSeen=%v", status, lastSeen)
	}
	status, lastSeen, err = env.svc.VisiblePresence(ctx, friend.ID, target.ID)
	if err != nil {
		t.Fatal(err)
	}
	if status == nil || *status != constant.PresenceModeOnline || lastSeen == nil {
		t.Fatalf("friend visibility status=%v lastSeen=%v", status, lastSeen)
	}

	nobody := constant.VisibilityNobody
	if _, err := env.svc.UpdateSettings(ctx, input.UpdateSettings{
		UserID: target.ID, PresenceVisibility: &nobody, LastSeenVisibility: &nobody,
	}); err != nil {
		t.Fatal(err)
	}
	status, lastSeen, err = env.svc.VisiblePresence(ctx, friend.ID, target.ID)
	if err != nil {
		t.Fatal(err)
	}
	if status != nil || lastSeen != nil {
		t.Fatalf("nobody visibility status=%v lastSeen=%v", status, lastSeen)
	}

	status, lastSeen, err = env.svc.VisiblePresence(ctx, blocked.ID, target.ID)
	if err != nil {
		t.Fatal(err)
	}
	if status != nil || lastSeen != nil {
		t.Fatalf("blocked viewer saw presence status=%v lastSeen=%v", status, lastSeen)
	}

	offline := constant.PresenceModeOffline
	everyone := constant.VisibilityEveryone
	if _, err := env.svc.UpdateSettings(ctx, input.UpdateSettings{
		UserID: target.ID, PresenceMode: &offline, PresenceVisibility: &everyone, LastSeenVisibility: &everyone,
	}); err != nil {
		t.Fatal(err)
	}
	status, _, err = env.svc.VisiblePresence(ctx, peer.ID, target.ID)
	if err != nil {
		t.Fatal(err)
	}
	if status == nil || *status != constant.PresenceModeOffline {
		t.Fatalf("offline status=%v", status)
	}
}

func TestVisiblePresenceReturnsFriendshipLookupError(t *testing.T) {
	ctx := context.Background()
	env := openUserEnv(t)
	target := registerUser(t, env, "ali", "ali@example.com")
	viewer := registerUser(t, env, "sam", "sam@example.com")

	friends := constant.VisibilityFriends
	if _, err := env.svc.UpdateSettings(ctx, input.UpdateSettings{
		UserID: target.ID, PresenceVisibility: &friends, LastSeenVisibility: &friends,
	}); err != nil {
		t.Fatal(err)
	}
	if err := env.db.GORM(ctx).Exec("DROP TABLE user_friendships").Error; err != nil {
		t.Fatal(err)
	}

	if _, _, err := env.svc.VisiblePresence(ctx, viewer.ID, target.ID); err == nil {
		t.Fatal("expected friendship lookup error")
	}
}

func TestEffectiveStatus(t *testing.T) {
	ctx := context.Background()
	env := openUserEnv(t)
	target := registerUser(t, env, "ali", "ali@example.com")
	viewer := registerUser(t, env, "sam", "sam@example.com")

	cases := []struct {
		name      string
		connected bool
		chosen    constant.PresenceMode
		want      constant.PresenceMode
	}{
		{name: "not connected", connected: false, chosen: constant.PresenceModeOnline, want: constant.PresenceModeOffline},
		{name: "connected offline", connected: true, chosen: constant.PresenceModeOffline, want: constant.PresenceModeOffline},
		{name: "connected online", connected: true, chosen: constant.PresenceModeOnline, want: constant.PresenceModeOnline},
		{name: "connected dnd", connected: true, chosen: constant.PresenceModeDND, want: constant.PresenceModeDND},
	}
	for _, tc := range cases {
		if _, err := env.svc.UpdateSettings(ctx, input.UpdateSettings{UserID: target.ID, PresenceMode: &tc.chosen}); err != nil {
			t.Fatalf("%s update: %v", tc.name, err)
		}
		count := 0
		if tc.connected {
			count = 1
		}
		env.svc.sessions = stubSessions{counts: map[id.User]int{target.ID: count}}
		got, _, err := env.svc.VisiblePresence(ctx, viewer.ID, target.ID)
		if err != nil {
			t.Fatalf("%s presence: %v", tc.name, err)
		}
		if got == nil || *got != tc.want {
			t.Fatalf("%s status=%v want %s", tc.name, got, tc.want)
		}
	}
}

func TestIsDND(t *testing.T) {
	if !IsDND(model.UserSettings{PresenceMode: constant.PresenceModeDND}) {
		t.Fatal("expected dnd")
	}
	if IsDND(model.UserSettings{PresenceMode: constant.PresenceModeOnline}) {
		t.Fatal("online is not dnd")
	}
}

func TestContactRules(t *testing.T) {
	ctx := context.Background()
	env := openUserEnv(t)
	target := registerUser(t, env, "ali", "ali@example.com")
	sender := registerUser(t, env, "sam", "sam@example.com")
	friend := registerUser(t, env, "pat", "pat@example.com")
	now := timer.Millis(1_700_000_000_000)

	if _, err := repository.NewUserFriendship(env.db).Create(ctx, &model.UserFriendship{
		RequesterID: target.ID, AddresseeID: friend.ID,
		Status: constant.FriendshipStatusAccepted, CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}

	nobodyReq := constant.WhoCanSendFriendRequestsNobody
	friendsMsg := constant.WhoCanMessageFriends
	nobodyGroup := constant.WhoCanAddToGroupsNobody
	if _, err := env.svc.UpdateSettings(ctx, input.UpdateSettings{
		UserID:                   target.ID,
		WhoCanSendFriendRequests: &nobodyReq,
		WhoCanMessage:            &friendsMsg,
		WhoCanAddToGroups:        &nobodyGroup,
	}); err != nil {
		t.Fatal(err)
	}

	if err := env.svc.CheckCanSendFriendRequest(ctx, sender.ID, target.ID); !errors.Is(err, errcore.New(ctx, errs.UserNotAcceptingFriendRequestsKey)) {
		t.Fatalf("friend request = %v", err)
	}
	if err := env.svc.CheckCanSendFriendRequest(ctx, friend.ID, target.ID); err != nil {
		t.Fatalf("existing friend request check = %v", err)
	}
	if err := env.svc.CheckCanCreateDirect(ctx, sender.ID, target.ID); !errors.Is(err, errcore.New(ctx, errs.UserNotAcceptingMessagesKey)) {
		t.Fatalf("direct create = %v", err)
	}
	if err := env.svc.CheckCanCreateDirect(ctx, friend.ID, target.ID); err != nil {
		t.Fatalf("friend direct create = %v", err)
	}
	if err := env.svc.CheckCanAddToGroup(ctx, sender.ID, target.ID); !errors.Is(err, errcore.New(ctx, errs.UserNotAcceptingGroupInvitesKey)) {
		t.Fatalf("group add = %v", err)
	}

	if _, err := repository.NewUserBlock(env.db).Create(ctx, &model.UserBlock{
		BlockerID: sender.ID, BlockedID: target.ID, BlockedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	if err := env.svc.CheckCanSendFriendRequest(ctx, sender.ID, target.ID); !errors.Is(err, errcore.New(ctx, errs.BlockAccessDeniedKey)) {
		t.Fatalf("blocked friend request = %v", err)
	}
}

func openUserEnv(t *testing.T) authEnv {
	t.Helper()
	env := openAuthEnv(t)
	env.svc.repo.User.Friendship = repository.NewUserFriendship(env.db)
	env.svc.repo.User.Block = repository.NewUserBlock(env.db)
	return env
}

func registerUser(t *testing.T, env authEnv, username, email string) model.User {
	t.Helper()
	registered, err := env.svc.Register(context.Background(), input.Register{
		Username: username, Email: email, Password: "password1",
		DisplayName: username, SessionKey: username + "-phone",
	})
	if err != nil {
		t.Fatal(err)
	}
	return registered.User
}

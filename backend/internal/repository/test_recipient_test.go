//nolint:all // test file
package repository

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
)

func TestActiveAdminUserIDs(t *testing.T) {
	ctx := context.Background()
	db := openRecipientDB(t)
	now := timer.Millis(1_700_000_000_000)
	owner := createRecipientUser(t, ctx, db, "owner", "owner@example.com", now)
	admin := createRecipientUser(t, ctx, db, "admin", "admin@example.com", now)
	member := createRecipientUser(t, ctx, db, "member", "member@example.com", now)
	left := createRecipientUser(t, ctx, db, "left", "left@example.com", now)

	conv, err := NewConversation(db).Create(ctx, &model.Conversation{
		Type: constant.ConversationTypeGroup, CreatedBy: owner.ID, CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewConversationGroup(db).Create(ctx, &model.ConversationGroup{ConversationID: conv.ID, Name: "room"}); err != nil {
		t.Fatal(err)
	}

	members := NewMember(db)
	groups := NewMemberGroup(db)
	add := func(user id.User, role constant.MemberRole, leftAt *timer.Millis) {
		t.Helper()
		row, err := members.Create(ctx, &model.Member{ConversationID: conv.ID, UserID: user, LastReadAt: now, UpdatedAt: now})
		if err != nil {
			t.Fatal(err)
		}
		group := &model.MemberGroup{
			MemberID: row.ID, Role: role, NotificationLevel: constant.NotificationLevelAll, JoinedAt: now,
		}
		if _, err := groups.Create(ctx, group); err != nil {
			t.Fatal(err)
		}
		if leftAt != nil {
			reason := constant.LeftReasonLeft
			if err := groups.MarkLeft(ctx, row.ID, *leftAt, reason); err != nil {
				t.Fatal(err)
			}
		}
	}
	add(owner.ID, constant.MemberRoleOwner, nil)
	add(admin.ID, constant.MemberRoleAdmin, nil)
	add(member.ID, constant.MemberRoleMember, nil)
	add(left.ID, constant.MemberRoleAdmin, &now)

	got, err := groups.ActiveAdminUserIDs(ctx, conv.ID)
	if err != nil {
		t.Fatal(err)
	}
	assertUserIDs(t, got, owner.ID, admin.ID)
}

func TestPresenceAudienceIDs(t *testing.T) {
	ctx := context.Background()
	db := openRecipientDB(t)
	now := timer.Millis(1_700_000_000_000)
	ali := createRecipientUser(t, ctx, db, "ali", "ali@example.com", now)
	friend := createRecipientUser(t, ctx, db, "friend", "friend@example.com", now)
	pending := createRecipientUser(t, ctx, db, "pending", "pending@example.com", now)
	peer := createRecipientUser(t, ctx, db, "peer", "peer@example.com", now)
	blocked := createRecipientUser(t, ctx, db, "blocked", "blocked@example.com", now)
	blocker := createRecipientUser(t, ctx, db, "blocker", "blocker@example.com", now)
	stranger := createRecipientUser(t, ctx, db, "stranger", "stranger@example.com", now)

	friendships := NewUserFriendship(db)
	if _, err := friendships.Create(ctx, &model.UserFriendship{
		RequesterID: ali.ID, AddresseeID: friend.ID,
		Status: constant.FriendshipStatusAccepted, CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := friendships.Create(ctx, &model.UserFriendship{
		RequesterID: ali.ID, AddresseeID: pending.ID,
		Status: constant.FriendshipStatusPending, CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := friendships.Create(ctx, &model.UserFriendship{
		RequesterID: blocked.ID, AddresseeID: ali.ID,
		Status: constant.FriendshipStatusAccepted, CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := friendships.Create(ctx, &model.UserFriendship{
		RequesterID: ali.ID, AddresseeID: blocker.ID,
		Status: constant.FriendshipStatusAccepted, CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}

	direct, err := NewConversation(db).Create(ctx, &model.Conversation{
		Type: constant.ConversationTypeDirect, CreatedBy: ali.ID, CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	a, b := ali.ID, peer.ID
	if a > b {
		a, b = b, a
	}
	if _, err := NewConversationDirect(db).Create(ctx, &model.ConversationDirect{
		ConversationID: direct.ID, UserAID: a, UserBID: b,
	}); err != nil {
		t.Fatal(err)
	}

	blocks := NewUserBlock(db)
	if _, err := blocks.Create(ctx, &model.UserBlock{BlockerID: ali.ID, BlockedID: blocked.ID, BlockedAt: now}); err != nil {
		t.Fatal(err)
	}
	if _, err := blocks.Create(ctx, &model.UserBlock{BlockerID: blocker.ID, BlockedID: ali.ID, BlockedAt: now}); err != nil {
		t.Fatal(err)
	}

	got, err := NewUser(db).PresenceAudienceIDs(ctx, ali.ID, constant.VisibilityEveryone)
	if err != nil {
		t.Fatal(err)
	}
	assertUserIDs(t, got, friend.ID, peer.ID)

	friendsOnly, err := NewUser(db).PresenceAudienceIDs(ctx, ali.ID, constant.VisibilityFriends)
	if err != nil {
		t.Fatal(err)
	}
	assertUserIDs(t, friendsOnly, friend.ID)

	nobody, err := NewUser(db).PresenceAudienceIDs(ctx, ali.ID, constant.VisibilityNobody)
	if err != nil {
		t.Fatal(err)
	}
	if len(nobody) != 0 {
		t.Fatalf("nobody audience = %v", nobody)
	}
	for _, userID := range got {
		if userID == pending.ID || userID == blocked.ID || userID == blocker.ID || userID == stranger.ID || userID == ali.ID {
			t.Fatalf("unexpected audience id %d in %v", userID, got)
		}
	}

	blockedIDs, err := blocks.ListBlockedUserIDs(ctx, ali.ID)
	if err != nil {
		t.Fatal(err)
	}
	assertUserIDs(t, blockedIDs, blocked.ID, blocker.ID)
}

func openRecipientDB(t *testing.T) *database.DB {
	t.Helper()
	ctx := context.Background()
	db, _, err := database.New(ctx, database.Config{
		Path:          ":memory:",
		MaxOpenConns:  1,
		MaxIdleConns:  1,
		BusyTimeout:   time.Second,
		SlowThreshold: 200 * time.Millisecond,
		LogLevel:      database.LogWarn,
	}, logger.Nop())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	mig, err := database.NewMigrator(db, filepath.Join("..", "..", "migration"))
	if err != nil {
		t.Fatal(err)
	}
	if err := mig.Up(ctx, 0); err != nil {
		t.Fatal(err)
	}
	return db
}

func createRecipientUser(t *testing.T, ctx context.Context, db *database.DB, username, email string, now timer.Millis) model.User {
	t.Helper()
	user, err := NewUser(db).Create(ctx, &model.User{
		Username: username, Email: email, PasswordHash: "hash", DisplayName: username,
		CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	return user
}

func assertUserIDs(t *testing.T, got []id.User, want ...id.User) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("ids = %v want %v", got, want)
	}
	for i, id := range want {
		if got[i] != id {
			t.Fatalf("ids = %v want %v", got, want)
		}
	}
}

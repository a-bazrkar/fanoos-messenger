//nolint:all // test file
package repository

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/ids"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
)

func TestSchemaRoundTrip(t *testing.T) {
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

	now := timer.Millis(1_700_000_000_000)
	users := NewUser(db)
	user := &model.User{
		Username:     "ali",
		Email:        "ali@example.com",
		PasswordHash: "hash",
		DisplayName:  "Ali",
		Status:       string(constant.UserStatusOnline),
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	createdUser, err := users.Create(ctx, user)
	if err != nil {
		t.Fatal(err)
	}
	if createdUser.ID == 0 {
		t.Fatal("created user id was not returned")
	}
	user = &createdUser
	if _, err := users.UpdateLastSeen(ctx, user.ID, now); err != nil {
		t.Fatal(err)
	}
	seen, err := users.GetByID(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if seen.LastSeenAt == nil || *seen.LastSeenAt != now {
		t.Fatalf("last_seen_at = %v", seen.LastSeenAt)
	}
	if _, err := users.GetByID(ctx, 0); !errors.Is(err, errcore.New(ctx, errs.UserNotFoundKey)) {
		t.Fatalf("missing user = %v", err)
	}
	if _, err := NewUserFriendship(db).Create(ctx, &model.UserFriendship{
		RequesterID: 0, AddresseeID: user.ID,
		Status: string(constant.FriendStatusPending), CreatedAt: now, UpdatedAt: now,
	}); !errors.Is(err, errcore.New(ctx, errs.DatabaseQueryFailedKey)) {
		t.Fatalf("foreign key = %v", err)
	}
	if _, err := users.Create(ctx, &model.User{
		Username: "ali", Email: "other@example.com", PasswordHash: "hash",
		DisplayName: "Ali 2", Status: string(constant.UserStatusOnline),
		CreatedAt: now, UpdatedAt: now,
	}); !errors.Is(err, errcore.New(ctx, errs.DatabaseConflictKey)) {
		t.Fatalf("duplicate username = %v", err)
	}
	other := &model.User{
		Username: "sam", Email: "sam@example.com", PasswordHash: "hash",
		DisplayName: "Sam", Status: string(constant.UserStatusOnline),
		CreatedAt: now, UpdatedAt: now,
	}
	createdOther, err := users.Create(ctx, other)
	if err != nil {
		t.Fatal(err)
	}
	other = &createdOther
	pat := &model.User{
		Username: "pat", Email: "pat@example.com", PasswordHash: "hash",
		DisplayName: "Pat", Status: string(constant.UserStatusOnline),
		CreatedAt: now, UpdatedAt: now,
	}
	createdPat, err := users.Create(ctx, pat)
	if err != nil {
		t.Fatal(err)
	}
	pat = &createdPat

	user_friendships := NewUserFriendship(db)
	if _, err := user_friendships.Create(ctx, &model.UserFriendship{
		RequesterID: user.ID, AddresseeID: other.ID,
		Status: string(constant.FriendStatusPending), CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := user_friendships.GetPair(ctx, other.ID, user.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := user_friendships.Create(ctx, &model.UserFriendship{
		RequesterID: user.ID, AddresseeID: pat.ID,
		Status: string(constant.FriendStatusAccepted), CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := user_friendships.Create(ctx, &model.UserFriendship{
		RequesterID: other.ID, AddresseeID: pat.ID,
		Status: string(constant.FriendStatusAccepted), CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	mutual, err := user_friendships.ListMutualFriendIDs(ctx, user.ID, other.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(mutual) != 1 || mutual[0] != pat.ID {
		t.Fatalf("mutual friends = %v", mutual)
	}

	blocks := NewUserBlock(db)
	if _, err := blocks.Create(ctx, &model.UserBlock{BlockerID: user.ID, BlockedID: other.ID, BlockedAt: now}); err != nil {
		t.Fatal(err)
	}
	if err := blocks.DeleteAllByUser(ctx, user.ID); err != nil {
		t.Fatal(err)
	}
	if rows, err := blocks.ListByBlocker(ctx, user.ID); err != nil || len(rows) != 0 {
		t.Fatalf("blocks after cleanup = %v, %v", rows, err)
	}

	files := NewFile(db)
	file := &model.File{
		UploaderID: user.ID, StorageKey: "k", FileName: "a.png", MimeType: "image/png",
		SizeBytes: 4, SHA256: make([]byte, 32), Status: string(constant.FileStatusPending),
		CreatedAt: now, UpdatedAt: now,
	}
	createdFile, err := files.Create(ctx, file)
	if err != nil {
		t.Fatal(err)
	}
	file = &createdFile
	byHash, err := files.ListBySHA256(ctx, file.SHA256)
	if err != nil || len(byHash) != 1 || byHash[0].ID != file.ID {
		t.Fatalf("files by sha256 = %+v, %v", byHash, err)
	}

	convos := NewConversation(db)
	directConvos := NewConversationDirect(db)
	groupConvos := NewConversationGroup(db)
	self := &model.Conversation{Type: string(constant.ConversationTypeSelf), CreatedBy: user.ID, CreatedAt: now, UpdatedAt: now}
	if _, err := convos.Create(ctx, self); err != nil {
		t.Fatal(err)
	}
	if _, err := convos.GetSelf(ctx, user.ID); err != nil {
		t.Fatal(err)
	}

	direct := &model.Conversation{Type: string(constant.ConversationTypeDirect), CreatedBy: user.ID, CreatedAt: now, UpdatedAt: now}
	if _, err := convos.Create(ctx, direct); err != nil {
		t.Fatal(err)
	}
	a, b := user.ID, other.ID
	if a > b {
		a, b = b, a
	}
	if _, err := directConvos.Create(ctx, &model.ConversationDirect{ConversationID: direct.ID, UserAID: a, UserBID: b}); err != nil {
		t.Fatal(err)
	}
	if _, err := directConvos.GetByUsers(ctx, other.ID, user.ID); err != nil {
		t.Fatal(err)
	}

	groupKey := "conv-idem-1"
	group := &model.Conversation{
		Type: string(constant.ConversationTypeGroup), CreatedBy: user.ID, IdempotencyKey: &groupKey,
		CreatedAt: now, UpdatedAt: now,
	}
	if _, err := convos.Create(ctx, group); err != nil {
		t.Fatal(err)
	}
	if _, err := convos.GetByIdempotencyKey(ctx, user.ID, groupKey); err != nil {
		t.Fatal(err)
	}
	name := "room"
	if _, err := groupConvos.Create(ctx, &model.ConversationGroup{ConversationID: group.ID, Name: name}); err != nil {
		t.Fatal(err)
	}
	desc := "hello"
	if _, err := groupConvos.UpdateName(ctx, group.ID, name); err != nil {
		t.Fatal(err)
	}
	if _, err := groupConvos.UpdateDescription(ctx, group.ID, &desc); err != nil {
		t.Fatal(err)
	}
	foundGroups, err := groupConvos.SearchByName(ctx, "ro", 10)
	if err != nil || len(foundGroups) != 1 || foundGroups[0].ConversationID != group.ID {
		t.Fatalf("groups by name = %+v, %v", foundGroups, err)
	}

	members := NewMember(db)
	directMembers := NewMemberDirect(db)
	groupMembers := NewMemberGroup(db)
	member := &model.Member{ConversationID: direct.ID, UserID: user.ID, LastReadAt: now, UpdatedAt: now}
	if _, err := members.Create(ctx, member); err != nil {
		t.Fatal(err)
	}
	if _, err := directMembers.Create(ctx, &model.MemberDirect{MemberID: member.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := directMembers.SetClosed(ctx, member.ID, true); err != nil {
		t.Fatal(err)
	}
	gotDirect, err := directMembers.Get(ctx, member.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !gotDirect.IsClosed {
		t.Fatal("is_closed was not stored")
	}

	groupMember := &model.Member{ConversationID: group.ID, UserID: user.ID, LastReadAt: now, UpdatedAt: now}
	if _, err := members.Create(ctx, groupMember); err != nil {
		t.Fatal(err)
	}
	if _, err := groupMembers.Create(ctx, &model.MemberGroup{
		MemberID: groupMember.ID, Role: string(constant.MemberRoleOwner),
		NotificationLevel: string(constant.NotificationLevelAll), JoinedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	rows, err := members.ListByUser(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("members = %d", len(rows))
	}
	leftAt := now
	reason := string(constant.LeftReasonLeft)
	if _, err := groupMembers.SetLeft(ctx, groupMember.ID, &leftAt, &reason); err != nil {
		t.Fatal(err)
	}
	left, err := groupMembers.Get(ctx, groupMember.ID)
	if err != nil {
		t.Fatal(err)
	}
	if left.LeftAt == nil || left.LeftReason == nil || *left.LeftReason != reason {
		t.Fatalf("left = %+v", left)
	}

	messages := NewMessage(db)
	textMessages := NewMessageText(db)
	systemMessages := NewMessageSystem(db)
	key := "idem-1"
	msg := &model.Message{
		ConversationID: direct.ID, SenderID: user.ID, IdempotencyKey: &key,
		Kind: string(constant.MessageKindText), CreatedAt: now, UpdatedAt: now,
	}
	if _, err := messages.Create(ctx, msg); err != nil {
		t.Fatal(err)
	}
	sent, err := messages.ListBySender(ctx, user.ID, 10)
	if err != nil || len(sent) != 1 || sent[0].ID != msg.ID {
		t.Fatalf("messages by sender = %+v, %v", sent, err)
	}
	content := "hi"
	if _, err := textMessages.Create(ctx, &model.MessageText{MessageID: msg.ID, Content: &content}); err != nil {
		t.Fatal(err)
	}
	if _, err := messages.GetByIdempotencyKey(ctx, user.ID, key); err != nil {
		t.Fatal(err)
	}
	edited := "hi!"
	if _, err := textMessages.Update(ctx, msg.ID, &edited, now+1); err != nil {
		t.Fatal(err)
	}
	text, err := textMessages.Get(ctx, msg.ID)
	if err != nil {
		t.Fatal(err)
	}
	if text.Content == nil || *text.Content != edited {
		t.Fatalf("content = %v", text.Content)
	}

	sys := &model.Message{
		ConversationID: group.ID, SenderID: user.ID,
		Kind: string(constant.MessageKindSystem), CreatedAt: now, UpdatedAt: now,
	}
	if _, err := messages.Create(ctx, sys); err != nil {
		t.Fatal(err)
	}
	if _, err := systemMessages.Create(ctx, &model.MessageSystem{MessageID: sys.ID, Event: "member.joined"}); err != nil {
		t.Fatal(err)
	}
	if _, err := systemMessages.Get(ctx, sys.ID); err != nil {
		t.Fatal(err)
	}

	if _, err := NewMessageTextAttachment(db).Create(ctx, &model.MessageTextAttachment{MessageTextID: msg.ID, FileID: file.ID, Position: 0}); err != nil {
		t.Fatal(err)
	}
	if _, err := NewMessageReaction(db).Create(ctx, &model.MessageReaction{MessageID: msg.ID, UserID: user.ID, Emoji: "👍", CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if _, err := NewConversationGroupInvite(db).Create(ctx, &model.ConversationGroupInvite{
		Code: "abc", ConversationGroupID: group.ID, CreatedBy: user.ID, UseCount: 0, CreatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}

	mentions, err := NewMessageTextMention(db).CreateMany(ctx, []model.MessageTextMention{{MessageTextID: msg.ID, UserID: other.ID}})
	if err != nil || len(mentions) != 1 {
		t.Fatalf("mentions = %+v, %v", mentions, err)
	}
	pin, err := NewMessageTextPin(db).Create(ctx, &model.MessageTextPin{
		ConversationID: direct.ID, MessageTextID: msg.ID, PinnedBy: user.ID, PinnedAt: now,
	})
	if err != nil || pin.MessageTextID != msg.ID {
		t.Fatalf("pin = %+v, %v", pin, err)
	}

	memberDeletes := NewMessageTextMemberDelete(db)
	memberDelete, err := memberDeletes.Create(ctx, &model.MessageTextMemberDelete{
		MessageTextID: msg.ID, MemberID: member.ID, DeletedAt: now,
	})
	if err != nil || memberDelete.MessageTextID != msg.ID || memberDelete.MemberID != member.ID {
		t.Fatalf("member delete = %+v, %v", memberDelete, err)
	}
	gotDelete, err := memberDeletes.Get(ctx, msg.ID, member.ID)
	if err != nil || gotDelete.DeletedAt != now {
		t.Fatalf("get member delete = %+v, %v", gotDelete, err)
	}
	listedDeletes, err := memberDeletes.ListByMember(ctx, member.ID)
	if err != nil || len(listedDeletes) != 1 || listedDeletes[0].MessageTextID != msg.ID {
		t.Fatalf("list member deletes = %+v, %v", listedDeletes, err)
	}
	batchedDeletes, err := memberDeletes.ListByMemberAndMessageTextIDs(ctx, member.ID, []ids.Message{msg.ID})
	if err != nil || len(batchedDeletes) != 1 {
		t.Fatalf("batch member deletes = %+v, %v", batchedDeletes, err)
	}
	if err := memberDeletes.Delete(ctx, msg.ID, member.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := memberDeletes.Get(ctx, msg.ID, member.ID); err == nil {
		t.Fatal("expected member delete to be gone")
	}

	membershipRequests := NewConversationGroupMembershipRequest(db)
	request, err := membershipRequests.Create(ctx, &model.ConversationGroupMembershipRequest{
		ConversationGroupID: group.ID, UserID: pat.ID,
		Status:    string(constant.ConversationGroupMembershipRequestStatusPending),
		CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := membershipRequests.UpdateStatus(ctx, request.ID, string(constant.ConversationGroupMembershipRequestStatusApproved), now+1); err != nil {
		t.Fatal(err)
	}
	approved, err := membershipRequests.GetByID(ctx, request.ID)
	if err != nil || approved.Status != string(constant.ConversationGroupMembershipRequestStatusApproved) {
		t.Fatalf("membership request = %+v, %v", approved, err)
	}

	shared := &model.Conversation{Type: string(constant.ConversationTypeGroup), CreatedBy: user.ID, CreatedAt: now, UpdatedAt: now}
	if _, err := convos.Create(ctx, shared); err != nil {
		t.Fatal(err)
	}
	if _, err := groupConvos.Create(ctx, &model.ConversationGroup{ConversationID: shared.ID, Name: "shared"}); err != nil {
		t.Fatal(err)
	}
	sharedUser, err := members.Create(ctx, &model.Member{ConversationID: shared.ID, UserID: user.ID, LastReadAt: now, UpdatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	sharedOther, err := members.Create(ctx, &model.Member{ConversationID: shared.ID, UserID: other.ID, LastReadAt: now, UpdatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := groupMembers.CreateMany(ctx, []model.MemberGroup{
		{MemberID: sharedUser.ID, Role: string(constant.MemberRoleOwner), NotificationLevel: string(constant.NotificationLevelAll), JoinedAt: now},
		{MemberID: sharedOther.ID, Role: string(constant.MemberRoleMember), NotificationLevel: string(constant.NotificationLevelAll), JoinedAt: now},
	}); err != nil {
		t.Fatal(err)
	}
	sharedIDs, err := members.ListMutualGroupIDs(ctx, user.ID, other.ID)
	if err != nil || len(sharedIDs) != 1 || sharedIDs[0] != shared.ID {
		t.Fatalf("mutual groups = %v, %v", sharedIDs, err)
	}

	active, err := NewUserRefreshToken(db).ListActive(ctx, now, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(active) != 0 {
		t.Fatalf("active tokens = %d", len(active))
	}
	if _, err := NewUserRefreshToken(db).Create(ctx, &model.UserRefreshToken{
		UserID: user.ID, TokenHash: "hash", CreatedAt: now, ExpiresAt: now + 1,
	}); err != nil {
		t.Fatal(err)
	}
	active, err = NewUserRefreshToken(db).ListActive(ctx, now, 10)
	if err != nil || len(active) != 1 {
		t.Fatalf("active tokens = %+v, %v", active, err)
	}
}

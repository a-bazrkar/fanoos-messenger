package repository

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/a-bazrkar/love-backend-go/internal/constant"
	"github.com/a-bazrkar/love-backend-go/internal/model"
	"github.com/a-bazrkar/love-backend-go/internal/packages/database"
)

func TestSchemaRoundTrip(t *testing.T) {
	ctx := context.Background()
	db, _, err := database.New(ctx, database.Config{
		Path:         ":memory:",
		MaxOpenConns: 1,
		MaxIdleConns: 1,
		BusyTimeout:  time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	mig := database.NewMigrator(db, filepath.Join("..", "..", "migration"))
	if err := mig.Up(ctx, 0); err != nil {
		t.Fatal(err)
	}

	now := int64(1_700_000_000)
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
	if err := users.Create(ctx, user); err != nil {
		t.Fatal(err)
	}
	other := &model.User{
		Username: "sam", Email: "sam@example.com", PasswordHash: "hash",
		DisplayName: "Sam", Status: string(constant.UserStatusOnline),
		CreatedAt: now, UpdatedAt: now,
	}
	if err := users.Create(ctx, other); err != nil {
		t.Fatal(err)
	}

	friendships := NewFriendship(db)
	if err := friendships.Create(ctx, &model.Friendship{
		RequesterID: user.ID, AddresseeID: other.ID,
		Status: string(constant.FriendStatusPending), CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := friendships.GetPair(ctx, other.ID, user.ID); err != nil {
		t.Fatal(err)
	}

	if err := NewBlock(db).Create(ctx, &model.Block{BlockerID: user.ID, BlockedID: other.ID, BlockedAt: now}); err != nil {
		t.Fatal(err)
	}

	files := NewFile(db)
	file := &model.File{
		UploaderID: user.ID, StorageKey: "k", FileName: "a.png", MimeType: "image/png",
		SizeBytes: 4, SHA256: make([]byte, 32), Status: string(constant.FileStatusPending),
		CreatedAt: now, UpdatedAt: now,
	}
	if err := files.Create(ctx, file); err != nil {
		t.Fatal(err)
	}

	convos := NewConversation(db)
	directConvos := NewConversationDirect(db)
	groupConvos := NewConversationGroup(db)
	self := &model.Conversation{Type: string(constant.ConversationTypeSelf), CreatedBy: user.ID, CreatedAt: now, UpdatedAt: now}
	if err := convos.Create(ctx, self); err != nil {
		t.Fatal(err)
	}
	if _, err := convos.GetSelf(ctx, user.ID); err != nil {
		t.Fatal(err)
	}

	direct := &model.Conversation{Type: string(constant.ConversationTypeDirect), CreatedBy: user.ID, CreatedAt: now, UpdatedAt: now}
	if err := convos.Create(ctx, direct); err != nil {
		t.Fatal(err)
	}
	a, b := user.ID, other.ID
	if a > b {
		a, b = b, a
	}
	if err := directConvos.Create(ctx, &model.DirectConversation{ConversationID: direct.ID, UserAID: a, UserBID: b}); err != nil {
		t.Fatal(err)
	}
	if _, err := directConvos.GetByUsers(ctx, other.ID, user.ID); err != nil {
		t.Fatal(err)
	}

	group := &model.Conversation{Type: string(constant.ConversationTypeGroup), CreatedBy: user.ID, CreatedAt: now, UpdatedAt: now}
	if err := convos.Create(ctx, group); err != nil {
		t.Fatal(err)
	}
	name := "room"
	if err := groupConvos.Create(ctx, &model.GroupConversation{ConversationID: group.ID, Name: name}); err != nil {
		t.Fatal(err)
	}
	desc := "hello"
	if err := groupConvos.Update(ctx, group.ID, name, &desc, &file.ID, false); err != nil {
		t.Fatal(err)
	}

	members := NewMember(db)
	directMembers := NewMemberDirect(db)
	groupMembers := NewMemberGroup(db)
	member := &model.Member{ConversationID: direct.ID, UserID: user.ID, LastReadAt: now, UpdatedAt: now}
	if err := members.Create(ctx, member); err != nil {
		t.Fatal(err)
	}
	if err := directMembers.Create(ctx, &model.DirectMember{MemberID: member.ID}); err != nil {
		t.Fatal(err)
	}
	if err := directMembers.SetClosed(ctx, member.ID, true); err != nil {
		t.Fatal(err)
	}
	gotDirect, err := directMembers.Get(ctx, member.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !gotDirect.HasClosed {
		t.Fatal("has_closed was not stored")
	}

	groupMember := &model.Member{ConversationID: group.ID, UserID: user.ID, LastReadAt: now, UpdatedAt: now}
	if err := members.Create(ctx, groupMember); err != nil {
		t.Fatal(err)
	}
	if err := groupMembers.Create(ctx, &model.GroupMember{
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
	if err := groupMembers.SetLeft(ctx, groupMember.ID, &leftAt, &reason); err != nil {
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
	if err := messages.Create(ctx, msg); err != nil {
		t.Fatal(err)
	}
	content := "hi"
	if err := textMessages.Create(ctx, &model.TextMessage{MessageID: msg.ID, Content: &content}); err != nil {
		t.Fatal(err)
	}
	if _, err := messages.GetByIdempotencyKey(ctx, user.ID, key); err != nil {
		t.Fatal(err)
	}
	edited := "hi!"
	if err := textMessages.Update(ctx, msg.ID, &edited, now+1); err != nil {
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
	if err := messages.Create(ctx, sys); err != nil {
		t.Fatal(err)
	}
	if err := systemMessages.Create(ctx, &model.SystemMessage{MessageID: sys.ID, Event: "member.joined"}); err != nil {
		t.Fatal(err)
	}
	if _, err := systemMessages.Get(ctx, sys.ID); err != nil {
		t.Fatal(err)
	}

	if err := NewAttachment(db).Create(ctx, &model.Attachment{TextMessageID: msg.ID, FileID: file.ID, Position: 0}); err != nil {
		t.Fatal(err)
	}
	if err := NewReaction(db).Create(ctx, &model.Reaction{MessageID: msg.ID, UserID: user.ID, Emoji: "👍", CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if err := NewInvite(db).Create(ctx, &model.Invite{
		Code: "abc", GroupConversationID: group.ID, CreatedBy: user.ID, UseCount: 0, CreatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
}

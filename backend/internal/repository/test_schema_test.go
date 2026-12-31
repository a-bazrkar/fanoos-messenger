//nolint:all // test file
package repository

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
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
	settingsRepo := NewUserSettings(db)
	if _, err := settingsRepo.Create(ctx, &model.UserSettings{
		UserID: user.ID, PresenceMode: constant.PresenceModeOnline,
		PresenceVisibility: constant.VisibilityEveryone, LastSeenVisibility: constant.VisibilityEveryone,
		WhoCanMessage: constant.WhoCanMessageEveryone, WhoCanSendFriendRequests: constant.WhoCanSendFriendRequestsEveryone,
		WhoCanAddToGroups: constant.WhoCanAddToGroupsEveryone, UpdatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	presenceRepo := NewUserPresence(db)
	if _, err := presenceRepo.Create(ctx, &model.UserPresence{UserID: user.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := presenceRepo.UpdateLastSeen(ctx, user.ID, now); err != nil {
		t.Fatal(err)
	}
	seen, err := presenceRepo.Get(ctx, user.ID)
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
		Status: constant.FriendshipStatusPending, CreatedAt: now, UpdatedAt: now,
	}); !errors.Is(err, errcore.New(ctx, errs.DatabaseQueryFailedKey)) {
		t.Fatalf("foreign key = %v", err)
	}
	if _, err := users.Create(ctx, &model.User{
		Username: "ali", Email: "other@example.com", PasswordHash: "hash",
		DisplayName: "Ali 2",
		CreatedAt:   now, UpdatedAt: now,
	}); !errors.Is(err, errcore.New(ctx, errs.DatabaseConflictKey)) {
		t.Fatalf("duplicate username = %v", err)
	}
	other := &model.User{
		Username: "sam", Email: "sam@example.com", PasswordHash: "hash",
		DisplayName: "Sam",
		CreatedAt:   now, UpdatedAt: now,
	}
	createdOther, err := users.Create(ctx, other)
	if err != nil {
		t.Fatal(err)
	}
	other = &createdOther
	pat := &model.User{
		Username: "pat", Email: "pat@example.com", PasswordHash: "hash",
		DisplayName: "Pat",
		CreatedAt:   now, UpdatedAt: now,
	}
	createdPat, err := users.Create(ctx, pat)
	if err != nil {
		t.Fatal(err)
	}
	pat = &createdPat

	user_friendships := NewUserFriendship(db)
	if _, err := user_friendships.Create(ctx, &model.UserFriendship{
		RequesterID: user.ID, AddresseeID: other.ID,
		Status: constant.FriendshipStatusPending, CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := user_friendships.GetPair(ctx, other.ID, user.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := user_friendships.Create(ctx, &model.UserFriendship{
		RequesterID: user.ID, AddresseeID: pat.ID,
		Status: constant.FriendshipStatusAccepted, CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := user_friendships.Create(ctx, &model.UserFriendship{
		RequesterID: other.ID, AddresseeID: pat.ID,
		Status: constant.FriendshipStatusAccepted, CreatedAt: now, UpdatedAt: now,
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
		SizeBytes: 4, SHA256: make([]byte, 32), Status: constant.FileStatusPending,
		CreatedAt: now, UpdatedAt: now,
	}
	createdFile, err := files.Create(ctx, file)
	if err != nil {
		t.Fatal(err)
	}
	file = &createdFile
	byHash, err := files.ListBySHA256WithPending(ctx, file.SHA256)
	if err != nil || len(byHash) != 1 || byHash[0].ID != file.ID {
		t.Fatalf("files by sha256 = %+v, %v", byHash, err)
	}

	convos := NewConversation(db)
	directConvos := NewConversationDirect(db)
	groupConvos := NewConversationGroup(db)
	self := &model.Conversation{Type: constant.ConversationTypeSelf, CreatedBy: user.ID, CreatedAt: now, UpdatedAt: now}
	if _, err := convos.Create(ctx, self); err != nil {
		t.Fatal(err)
	}
	if _, err := convos.GetSelf(ctx, user.ID); err != nil {
		t.Fatal(err)
	}

	direct := &model.Conversation{Type: constant.ConversationTypeDirect, CreatedBy: user.ID, CreatedAt: now, UpdatedAt: now}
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
		Type: constant.ConversationTypeGroup, CreatedBy: user.ID, IdempotencyKey: &groupKey,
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
	renamed := "room-2"
	updatedGroup, err := groupConvos.UpdateName(ctx, group.ID, renamed)
	if err != nil || updatedGroup.Name != renamed {
		t.Fatalf("update name = %+v, %v", updatedGroup, err)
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
	if err := directMembers.SetClosed(ctx, member.ID, true); err != nil {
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
		MemberID: groupMember.ID, Role: constant.MemberRoleOwner,
		NotificationLevel: constant.NotificationLevelAll, JoinedAt: now,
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
	reason := constant.LeftReasonLeft
	if err := groupMembers.MarkLeft(ctx, groupMember.ID, leftAt, reason); err != nil {
		t.Fatal(err)
	}
	left, err := groupMembers.GetWithLeft(ctx, groupMember.ID)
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
		Kind: constant.MessageKindText, CreatedAt: now, UpdatedAt: now,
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
		Kind: constant.MessageKindSystem, CreatedAt: now, UpdatedAt: now,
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
	replyMsg := &model.Message{
		ConversationID: group.ID, SenderID: user.ID,
		Kind: constant.MessageKindText, CreatedAt: now, UpdatedAt: now,
	}
	if _, err := messages.Create(ctx, replyMsg); err != nil {
		t.Fatal(err)
	}
	replyContent := "re"
	if _, err := textMessages.Create(ctx, &model.MessageText{
		MessageID: replyMsg.ID, Content: &replyContent, ReplyToMessageID: &sys.ID,
	}); err != nil {
		t.Fatal(err)
	}
	gotReply, err := textMessages.Get(ctx, replyMsg.ID)
	if err != nil || gotReply.ReplyToMessageID == nil || *gotReply.ReplyToMessageID != sys.ID {
		t.Fatalf("reply to system = %+v, %v", gotReply, err)
	}

	attachments := NewMessageAttachment(db)
	if _, err := attachments.Create(ctx, &model.MessageAttachment{MessageID: msg.ID, FileID: file.ID, Position: 0}); err != nil {
		t.Fatal(err)
	}
	if _, err := attachments.Create(ctx, &model.MessageAttachment{MessageID: sys.ID, FileID: file.ID, Position: 0}); err != nil {
		t.Fatal(err)
	}
	textAttachments, err := attachments.ListByMessage(ctx, msg.ID)
	if err != nil || len(textAttachments) != 1 || textAttachments[0].FileID != file.ID {
		t.Fatalf("text attachments = %+v, %v", textAttachments, err)
	}
	systemAttachments, err := attachments.ListByMessage(ctx, sys.ID)
	if err != nil || len(systemAttachments) != 1 || systemAttachments[0].FileID != file.ID {
		t.Fatalf("system attachments = %+v, %v", systemAttachments, err)
	}
	reactions := NewMessageReaction(db)
	reaction := &model.MessageReaction{MessageID: msg.ID, UserID: user.ID, Emoji: "👍", CreatedAt: now}
	if err := reactions.Upsert(ctx, reaction); err != nil || reaction.ID == 0 {
		t.Fatalf("reaction = %+v, %v", reaction, err)
	}
	firstID := reaction.ID
	if err := reactions.Upsert(ctx, &model.MessageReaction{MessageID: msg.ID, UserID: user.ID, Emoji: "❤️", CreatedAt: now + 1}); err != nil {
		t.Fatalf("upsert emoji = %v", err)
	}
	gotReaction, err := reactions.Get(ctx, msg.ID, user.ID)
	if err != nil || gotReaction.ID != firstID || gotReaction.Emoji != "❤️" || gotReaction.CreatedAt != now+1 {
		t.Fatalf("get reaction = %+v, %v", gotReaction, err)
	}
	reaction = &gotReaction
	if err := reactions.Upsert(ctx, reaction); err != nil || reaction.ID != firstID {
		t.Fatalf("upsert same pair = %+v, %v", reaction, err)
	}
	reaction = &gotReaction
	if _, err := NewConversationGroupInvite(db).Create(ctx, &model.ConversationGroupInvite{
		Code: "abc", ConversationGroupID: group.ID, CreatedBy: user.ID, UseCount: 0, CreatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}

	unreadMentions := NewMemberUnreadMention(db)
	unreadMentionRows, err := unreadMentions.CreateMany(ctx, []model.MemberUnreadMention{
		{MemberID: member.ID, MessageID: msg.ID},
		{MemberID: groupMember.ID, MessageID: sys.ID},
	})
	if err != nil || len(unreadMentionRows) != 2 {
		t.Fatalf("unread mentions = %+v, %v", unreadMentionRows, err)
	}
	gotUnreadMention, err := unreadMentions.Get(ctx, member.ID, msg.ID)
	if err != nil || gotUnreadMention.MessageID != msg.ID {
		t.Fatalf("get unread mention = %+v, %v", gotUnreadMention, err)
	}
	listedUnreadMentions, err := unreadMentions.ListByMember(ctx, member.ID)
	if err != nil || len(listedUnreadMentions) != 1 || listedUnreadMentions[0].MessageID != msg.ID {
		t.Fatalf("list unread mentions = %+v, %v", listedUnreadMentions, err)
	}
	batchedUnreadMentions, err := unreadMentions.ListByMemberAndMessageIDs(ctx, groupMember.ID, []id.Message{sys.ID})
	if err != nil || len(batchedUnreadMentions) != 1 {
		t.Fatalf("batch unread mentions = %+v, %v", batchedUnreadMentions, err)
	}
	if err := unreadMentions.Delete(ctx, member.ID, msg.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := unreadMentions.Get(ctx, member.ID, msg.ID); err == nil {
		t.Fatal("expected unread mention to be gone")
	}

	unreadReactions := NewMemberUnreadReaction(db)
	unreadReaction, err := unreadReactions.Create(ctx, &model.MemberUnreadReaction{
		ReactionID: reaction.ID, MemberID: member.ID, MessageID: msg.ID,
	})
	if err != nil || unreadReaction.ReactionID != reaction.ID {
		t.Fatalf("unread reaction = %+v, %v", unreadReaction, err)
	}
	gotUnreadReaction, err := unreadReactions.Get(ctx, reaction.ID)
	if err != nil || gotUnreadReaction.MemberID != member.ID || gotUnreadReaction.MessageID != msg.ID {
		t.Fatalf("get unread reaction = %+v, %v", gotUnreadReaction, err)
	}
	listedUnreadReactions, err := unreadReactions.ListByMember(ctx, member.ID)
	if err != nil || len(listedUnreadReactions) != 1 || listedUnreadReactions[0].ReactionID != reaction.ID {
		t.Fatalf("list unread reactions = %+v, %v", listedUnreadReactions, err)
	}
	if err := unreadReactions.CreateWhenMissing(ctx, &model.MemberUnreadReaction{
		ReactionID: reaction.ID, MemberID: member.ID, MessageID: msg.ID,
	}); err != nil {
		t.Fatalf("create missing unread reaction = %v", err)
	}
	if err := unreadReactions.CreateWhenMissing(ctx, &model.MemberUnreadReaction{
		ReactionID: reaction.ID, MemberID: member.ID, MessageID: msg.ID,
	}); err != nil {
		t.Fatalf("duplicate unread reaction = %v", err)
	}
	if err := unreadReactions.Delete(ctx, reaction.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := unreadReactions.Get(ctx, reaction.ID); err == nil {
		t.Fatal("expected unread reaction to be gone")
	}
	pin, err := NewMessageTextPin(db).Create(ctx, &model.MessageTextPin{
		ConversationID: direct.ID, MessageTextID: msg.ID, PinnedBy: user.ID, PinnedAt: now,
	})
	if err != nil || pin.MessageTextID != msg.ID {
		t.Fatalf("pin = %+v, %v", pin, err)
	}

	memberPins := NewMemberMessageTextPin(db)
	memberPin, err := memberPins.Create(ctx, &model.MemberMessageTextPin{
		MessageTextID: msg.ID, MemberID: member.ID, PinnedAt: now,
	})
	if err != nil || memberPin.MessageTextID != msg.ID || memberPin.MemberID != member.ID {
		t.Fatalf("member pin = %+v, %v", memberPin, err)
	}
	gotPin, err := memberPins.Get(ctx, msg.ID, member.ID)
	if err != nil || gotPin.PinnedAt != now {
		t.Fatalf("get member pin = %+v, %v", gotPin, err)
	}
	listedPins, err := memberPins.ListByMember(ctx, member.ID)
	if err != nil || len(listedPins) != 1 || listedPins[0].MessageTextID != msg.ID {
		t.Fatalf("list member pins = %+v, %v", listedPins, err)
	}
	if err := memberPins.Delete(ctx, msg.ID, member.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := memberPins.Get(ctx, msg.ID, member.ID); err == nil {
		t.Fatal("expected member pin to be gone")
	}

	memberDeletes := NewMemberMessageDelete(db)
	memberDelete, err := memberDeletes.Create(ctx, &model.MemberMessageDelete{
		MessageID: msg.ID, MemberID: member.ID, DeletedAt: now,
	})
	if err != nil || memberDelete.MessageID != msg.ID || memberDelete.MemberID != member.ID {
		t.Fatalf("member delete = %+v, %v", memberDelete, err)
	}
	gotDelete, err := memberDeletes.Get(ctx, msg.ID, member.ID)
	if err != nil || gotDelete.DeletedAt != now {
		t.Fatalf("get member delete = %+v, %v", gotDelete, err)
	}
	listedDeletes, err := memberDeletes.ListByMember(ctx, member.ID)
	if err != nil || len(listedDeletes) != 1 || listedDeletes[0].MessageID != msg.ID {
		t.Fatalf("list member deletes = %+v, %v", listedDeletes, err)
	}
	batchedDeletes, err := memberDeletes.ListByMemberAndMessageIDs(ctx, member.ID, []id.Message{msg.ID})
	if err != nil || len(batchedDeletes) != 1 {
		t.Fatalf("batch member deletes = %+v, %v", batchedDeletes, err)
	}
	if _, err := memberDeletes.Create(ctx, &model.MemberMessageDelete{
		MessageID: sys.ID, MemberID: groupMember.ID, DeletedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	if err := memberDeletes.Delete(ctx, msg.ID, member.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := memberDeletes.Get(ctx, msg.ID, member.ID); err == nil {
		t.Fatal("expected member delete to be gone")
	}

	joinRequests := NewConversationGroupJoinRequest(db)
	request, err := joinRequests.Create(ctx, &model.ConversationGroupJoinRequest{
		ConversationGroupID: group.ID, UserID: pat.ID,
		Status:    constant.JoinRequestStatusPending,
		CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := joinRequests.Approve(ctx, request.ID, now+1); err != nil {
		t.Fatal(err)
	}
	approved, err := joinRequests.GetByIDWithResolved(ctx, request.ID)
	if err != nil || approved.Status != constant.JoinRequestStatusApproved {
		t.Fatalf("join request = %+v, %v", approved, err)
	}

	shared := &model.Conversation{Type: constant.ConversationTypeGroup, CreatedBy: user.ID, CreatedAt: now, UpdatedAt: now}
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
		{MemberID: sharedUser.ID, Role: constant.MemberRoleOwner, NotificationLevel: constant.NotificationLevelAll, JoinedAt: now},
		{MemberID: sharedOther.ID, Role: constant.MemberRoleMember, NotificationLevel: constant.NotificationLevelAll, JoinedAt: now},
	}); err != nil {
		t.Fatal(err)
	}
	sharedIDs, err := members.ListMutualGroupIDs(ctx, user.ID, other.ID)
	if err != nil || len(sharedIDs) != 1 || sharedIDs[0] != shared.ID {
		t.Fatalf("mutual groups = %v, %v", sharedIDs, err)
	}

	session, err := NewUserSession(db).Create(ctx, &model.UserSession{
		UserID: user.ID, SessionKey: "phone-1",
		CreatedAt: now, LastSeenAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	if session.ID == 0 {
		t.Fatal("created session id was not returned")
	}
	if _, err := NewUserSessionToken(db).Create(ctx, &model.UserSessionToken{
		SessionID: session.ID, RefreshTokenHash: "hash", CreatedAt: now, ExpiresAt: now + 10,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := NewUserSession(db).GetActiveBySessionKey(ctx, user.ID, "phone-1", now); err != nil {
		t.Fatal(err)
	}

	logs := NewUserSessionLog(db)
	hashA := "hash"
	if _, err := logs.Create(ctx, &model.UserSessionLog{
		SessionID: session.ID, UserID: user.ID, Event: constant.SessionLogEventLogin, TokenHash: &hashA, CreatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := logs.Create(ctx, &model.UserSessionLog{
		SessionID: session.ID, UserID: user.ID, Event: constant.SessionLogEventRotate, TokenHash: &hashA, CreatedAt: now + 1,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := logs.Create(ctx, &model.UserSessionLog{
		SessionID: session.ID, UserID: user.ID, Event: constant.SessionLogEventRotate, TokenHash: &hashA, CreatedAt: now + 2,
	}); err == nil {
		t.Fatal("duplicate rotate token hash was accepted")
	}
	rotate, err := logs.GetRotateByHash(ctx, hashA)
	if err != nil || rotate.Event != constant.SessionLogEventRotate || rotate.TokenHash == nil || *rotate.TokenHash != hashA {
		t.Fatalf("rotate by hash = %+v, %v", rotate, err)
	}
}

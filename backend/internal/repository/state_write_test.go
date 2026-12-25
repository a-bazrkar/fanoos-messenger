//nolint:all // test file
package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
	"gorm.io/gorm"
)

func countSQL(t *testing.T, db *database.DB, fn func()) (updates, queries int) {
	t.Helper()
	g := db.GORM(context.Background())
	const updateName = "thin_write_count_update"
	const queryName = "thin_write_count_query"
	if err := g.Callback().Update().Before("gorm:update").Register(updateName, func(*gorm.DB) { updates++ }); err != nil {
		t.Fatal(err)
	}
	if err := g.Callback().Query().Before("gorm:query").Register(queryName, func(*gorm.DB) { queries++ }); err != nil {
		t.Fatal(err)
	}
	fn()
	_ = g.Callback().Update().Remove(updateName)
	_ = g.Callback().Query().Remove(queryName)
	return updates, queries
}

func TestSoftDeleteAndLeaveWrites(t *testing.T) {
	ctx := context.Background()
	db := openScopeDB(t)
	now := timer.Millis(1_700_000_000_000)

	users := NewUser(db)
	user := createScopeUser(t, ctx, db, "ali", "ali@example.com", now)
	if err := users.SoftDelete(ctx, user.ID, now+1); err != nil {
		t.Fatal(err)
	}
	deletedUser, err := users.GetByIDWithDeleted(ctx, user.ID)
	if err != nil || deletedUser.DeletedAt == nil || *deletedUser.DeletedAt != now+1 {
		t.Fatalf("soft delete user = %+v, %v", deletedUser, err)
	}
	if err := users.SoftDelete(ctx, user.ID, now+2); !errors.Is(err, errcore.New(ctx, errs.UserNotFoundKey)) {
		t.Fatalf("second user delete = %v", err)
	}
	stillUser, err := users.GetByIDWithDeleted(ctx, user.ID)
	if err != nil || stillUser.DeletedAt == nil || *stillUser.DeletedAt != now+1 {
		t.Fatalf("user delete overwritten = %+v, %v", stillUser, err)
	}

	groups := NewMemberGroup(db)
	members := NewMember(db)
	sam := createScopeUser(t, ctx, db, "sam", "sam@example.com", now)
	conv, err := NewConversation(db).Create(ctx, &model.Conversation{
		Type: constant.ConversationTypeGroup, CreatedBy: user.ID, CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	member := createScopeMember(t, ctx, db, conv.ID, sam.ID, now)
	if _, err := groups.Create(ctx, &model.MemberGroup{
		MemberID: member.ID, Role: constant.MemberRoleMember,
		NotificationLevel: constant.NotificationLevelAll, JoinedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	if err := groups.MarkLeft(ctx, member.ID, now+1, constant.LeftReasonKicked); err != nil {
		t.Fatal(err)
	}
	left, err := groups.GetWithLeft(ctx, member.ID)
	if err != nil || left.LeftAt == nil || *left.LeftAt != now+1 || left.LeftReason == nil || *left.LeftReason != constant.LeftReasonKicked {
		t.Fatalf("left = %+v, %v", left, err)
	}
	if err := groups.MarkLeft(ctx, member.ID, now+2, constant.LeftReasonLeft); !errors.Is(err, errcore.New(ctx, errs.MemberNotFoundKey)) {
		t.Fatalf("second leave = %v", err)
	}
	still, err := groups.GetWithLeft(ctx, member.ID)
	if err != nil || still.LeftAt == nil || *still.LeftAt != now+1 || still.LeftReason == nil || *still.LeftReason != constant.LeftReasonKicked {
		t.Fatalf("leave overwritten = %+v, %v", still, err)
	}
	if err := groups.MarkLeft(ctx, 0, now+3, constant.LeftReasonLeft); !errors.Is(err, errcore.New(ctx, errs.MemberNotFoundKey)) {
		t.Fatalf("missing leave = %v", err)
	}
	if err := groups.MarkRejoined(ctx, member.ID); err != nil {
		t.Fatal(err)
	}
	rejoined, err := groups.Get(ctx, member.ID)
	if err != nil || rejoined.LeftAt != nil || rejoined.LeftReason != nil || rejoined.JoinedAt != now {
		t.Fatalf("rejoin = %+v, %v", rejoined, err)
	}
	if err := groups.MarkRejoined(ctx, member.ID); !errors.Is(err, errcore.New(ctx, errs.MemberNotFoundKey)) {
		t.Fatalf("second rejoin = %v", err)
	}

	messages := NewMessage(db)
	first := createScopeMessage(t, ctx, messages, conv.ID, sam.ID, now)
	second := createScopeMessage(t, ctx, messages, conv.ID, sam.ID, now+1)
	var moved bool
	var writeErr error
	updates, queries := countSQL(t, db, func() {
		moved, writeErr = members.SetLastRead(ctx, member.ID, now+4, second.ID, now+4)
	})
	if writeErr != nil || !moved {
		t.Fatalf("last read moved = %v, %v", moved, writeErr)
	}
	if updates != 1 || queries != 0 {
		t.Fatalf("last read queries = update %d select %d", updates, queries)
	}
	moved, err = members.SetLastRead(ctx, member.ID, now+5, first.ID, now+5)
	if err != nil || moved {
		t.Fatalf("stale last read bool = %v, %v", moved, err)
	}
	moved, err = members.SetLastRead(ctx, member.ID, now+6, second.ID, now+6)
	if err != nil || moved {
		t.Fatalf("equal last read bool = %v, %v", moved, err)
	}
	read, err := members.GetByID(ctx, member.ID)
	if err != nil || read.LastReadMessageID == nil || *read.LastReadMessageID != second.ID || read.LastReadAt != now+4 {
		t.Fatalf("stale last read = %+v, %v", read, err)
	}
	moved, err = members.SetClearedBefore(ctx, member.ID, second.ID, now+7)
	if err != nil || !moved {
		t.Fatalf("cleared before moved = %v, %v", moved, err)
	}
	moved, err = members.SetClearedBefore(ctx, member.ID, first.ID, now+8)
	if err != nil || moved {
		t.Fatalf("stale cleared before bool = %v, %v", moved, err)
	}
	moved, err = members.SetClearedBefore(ctx, member.ID, second.ID, now+9)
	if err != nil || moved {
		t.Fatalf("equal cleared before bool = %v, %v", moved, err)
	}
	cleared, err := members.GetByID(ctx, member.ID)
	if err != nil || cleared.ClearedBeforeMessageID == nil || *cleared.ClearedBeforeMessageID != second.ID {
		t.Fatalf("stale cleared before = %+v, %v", cleared, err)
	}
	moved, err = members.SetLastRead(ctx, 0, now+10, second.ID, now+10)
	if err != nil || moved {
		t.Fatalf("missing last read = %v, %v", moved, err)
	}
	moved, err = members.SetClearedBefore(ctx, 0, second.ID, now+11)
	if err != nil || moved {
		t.Fatalf("missing cleared before = %v, %v", moved, err)
	}
}

func TestDirectCloseMuteAndSilenceWrites(t *testing.T) {
	ctx := context.Background()
	db := openScopeDB(t)
	now := timer.Millis(1_700_000_000_000)
	directs := NewMemberDirect(db)
	groups := NewMemberGroup(db)

	ali := createScopeUser(t, ctx, db, "ali", "ali@example.com", now)
	direct := createScopeConversation(t, ctx, db, ali.ID, now)
	directMember := createScopeMember(t, ctx, db, direct.ID, ali.ID, now)
	if _, err := directs.Create(ctx, &model.MemberDirect{MemberID: directMember.ID}); err != nil {
		t.Fatal(err)
	}
	if err := directs.SetClosed(ctx, directMember.ID, true); err != nil {
		t.Fatal(err)
	}
	closed, err := directs.Get(ctx, directMember.ID)
	if err != nil || !closed.IsClosed {
		t.Fatalf("closed = %+v, %v", closed, err)
	}
	if err := directs.SetClosed(ctx, directMember.ID, true); err != nil {
		t.Fatalf("second close = %v", err)
	}
	if err := directs.SetClosed(ctx, directMember.ID, false); err != nil {
		t.Fatal(err)
	}
	if err := directs.SetMuted(ctx, directMember.ID, true); err != nil {
		t.Fatal(err)
	}
	if err := directs.SetMuted(ctx, directMember.ID, true); err != nil {
		t.Fatalf("second mute = %v", err)
	}
	if err := directs.SetMuted(ctx, directMember.ID, false); err != nil {
		t.Fatal(err)
	}
	if err := directs.SetClosed(ctx, 0, true); err != nil {
		t.Fatalf("missing close = %v", err)
	}
	if err := directs.SetMuted(ctx, 0, true); err != nil {
		t.Fatalf("missing mute = %v", err)
	}

	groupConv, err := NewConversation(db).Create(ctx, &model.Conversation{
		Type: constant.ConversationTypeGroup, CreatedBy: ali.ID, CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	groupMember := createScopeMember(t, ctx, db, groupConv.ID, ali.ID, now)
	if _, err := groups.Create(ctx, &model.MemberGroup{
		MemberID: groupMember.ID, Role: constant.MemberRoleMember,
		NotificationLevel: constant.NotificationLevelAll, JoinedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	expired := now - 1
	if err := groups.MarkSilenced(ctx, groupMember.ID, &expired); err != nil {
		t.Fatal(err)
	}
	silenced, err := groups.Get(ctx, groupMember.ID)
	if err != nil || !silenced.IsSilenced || silenced.SilencedUntil == nil || *silenced.SilencedUntil != expired {
		t.Fatalf("expired silence write = %+v, %v", silenced, err)
	}
	if silenced.Silenced(now) {
		t.Fatal("expired silence still active")
	}
	until := now + 10
	if err := groups.MarkSilenced(ctx, groupMember.ID, &until); err != nil {
		t.Fatal(err)
	}
	replaced, err := groups.Get(ctx, groupMember.ID)
	if err != nil || !replaced.IsSilenced || replaced.SilencedUntil == nil || *replaced.SilencedUntil != until {
		t.Fatalf("replace silence = %+v, %v", replaced, err)
	}
	if err := groups.MarkUnsilenced(ctx, groupMember.ID); err != nil {
		t.Fatal(err)
	}
	if err := groups.MarkUnsilenced(ctx, groupMember.ID); err != nil {
		t.Fatalf("second unsilence = %v", err)
	}
	unsilenced, err := groups.Get(ctx, groupMember.ID)
	if err != nil || unsilenced.IsSilenced || unsilenced.SilencedUntil != nil {
		t.Fatalf("unsilenced = %+v, %v", unsilenced, err)
	}
	if err := groups.MarkLeft(ctx, groupMember.ID, now+1, constant.LeftReasonLeft); err != nil {
		t.Fatal(err)
	}
	if err := groups.MarkSilenced(ctx, groupMember.ID, nil); !errors.Is(err, errcore.New(ctx, errs.MemberNotFoundKey)) {
		t.Fatalf("silence left member = %v", err)
	}
	if err := groups.SetRole(ctx, groupMember.ID, constant.MemberRoleAdmin); !errors.Is(err, errcore.New(ctx, errs.MemberNotFoundKey)) {
		t.Fatalf("role after leave = %v", err)
	}
	if err := groups.SetNotification(ctx, groupMember.ID, constant.NotificationLevelNone); !errors.Is(err, errcore.New(ctx, errs.MemberNotFoundKey)) {
		t.Fatalf("notification after leave = %v", err)
	}
	if err := groups.SetNotificationsMutedUntil(ctx, groupMember.ID, nil); !errors.Is(err, errcore.New(ctx, errs.MemberNotFoundKey)) {
		t.Fatalf("mute until after leave = %v", err)
	}
	if err := groups.MarkUnsilenced(ctx, groupMember.ID); !errors.Is(err, errcore.New(ctx, errs.MemberNotFoundKey)) {
		t.Fatalf("unsilence after leave = %v", err)
	}
	if err := groups.MarkSilenced(ctx, 0, nil); !errors.Is(err, errcore.New(ctx, errs.MemberNotFoundKey)) {
		t.Fatalf("missing silence = %v", err)
	}
	if err := groups.MarkUnsilenced(ctx, 0); !errors.Is(err, errcore.New(ctx, errs.MemberNotFoundKey)) {
		t.Fatalf("missing unsilence = %v", err)
	}
	if err := groups.SetRole(ctx, 0, constant.MemberRoleAdmin); !errors.Is(err, errcore.New(ctx, errs.MemberNotFoundKey)) {
		t.Fatalf("missing role = %v", err)
	}
	if err := groups.SetNotification(ctx, 0, constant.NotificationLevelNone); !errors.Is(err, errcore.New(ctx, errs.MemberNotFoundKey)) {
		t.Fatalf("missing notification = %v", err)
	}
	if err := groups.SetNotificationsMutedUntil(ctx, 0, nil); !errors.Is(err, errcore.New(ctx, errs.MemberNotFoundKey)) {
		t.Fatalf("missing mute until = %v", err)
	}
}

func TestRevokeResolveVerifyAcceptAndEditWrites(t *testing.T) {
	ctx := context.Background()
	db := openScopeDB(t)
	now := timer.Millis(1_700_000_000_000)

	user := createScopeUser(t, ctx, db, "ali", "ali@example.com", now)
	other := createScopeUser(t, ctx, db, "sam", "sam@example.com", now)
	device, err := NewUserDevice(db).Create(ctx, &model.UserDevice{
		UserID: user.ID, DeviceKey: "phone-1", CreatedAt: now, LastSeenAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	tokens := NewUserRefreshToken(db)
	token, err := tokens.Create(ctx, &model.UserRefreshToken{
		UserID: user.ID, DeviceID: device.ID, TokenHash: "hash", CreatedAt: now, ExpiresAt: now + 10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := tokens.Revoke(ctx, token.ID, now+1); err != nil {
		t.Fatal(err)
	}
	if _, err := tokens.UpdateExpiresAt(ctx, token.ID, now+20); !errors.Is(err, errcore.New(ctx, errs.RefreshTokenNotFoundKey)) {
		t.Fatalf("expires on revoked token = %v", err)
	}
	revoked, err := tokens.GetByIDWithRevoked(ctx, token.ID)
	if err != nil || revoked.RevokedAt == nil || *revoked.RevokedAt != now+1 {
		t.Fatalf("revoked = %+v, %v", revoked, err)
	}
	if err := tokens.Revoke(ctx, token.ID, now+2); !errors.Is(err, errcore.New(ctx, errs.RefreshTokenNotFoundKey)) {
		t.Fatalf("second revoke = %v", err)
	}
	still, err := tokens.GetByIDWithRevoked(ctx, token.ID)
	if err != nil || still.RevokedAt == nil || *still.RevokedAt != now+1 {
		t.Fatalf("revoke overwritten = %+v, %v", still, err)
	}
	if err := tokens.Revoke(ctx, 0, now+3); !errors.Is(err, errcore.New(ctx, errs.RefreshTokenNotFoundKey)) {
		t.Fatalf("missing revoke = %v", err)
	}

	group, err := NewConversation(db).Create(ctx, &model.Conversation{
		Type: constant.ConversationTypeGroup, CreatedBy: user.ID, CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewConversationGroup(db).Create(ctx, &model.ConversationGroup{ConversationID: group.ID, Name: "room"}); err != nil {
		t.Fatal(err)
	}
	invites := NewConversationGroupInvite(db)
	if _, err := invites.Create(ctx, &model.ConversationGroupInvite{
		Code: "abc", ConversationGroupID: group.ID, CreatedBy: user.ID, CreatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	if err := invites.IncrementUse(ctx, "abc", now); err != nil {
		t.Fatal(err)
	}
	if err := invites.Revoke(ctx, "abc", now+1); err != nil {
		t.Fatal(err)
	}
	if err := invites.Revoke(ctx, "abc", now+2); !errors.Is(err, errcore.New(ctx, errs.InviteNotFoundKey)) {
		t.Fatalf("second invite revoke = %v", err)
	}
	expiresAt := now + 30
	if _, err := invites.UpdateExpiresAt(ctx, "abc", &expiresAt); !errors.Is(err, errcore.New(ctx, errs.InviteNotFoundKey)) {
		t.Fatalf("expires on revoked invite = %v", err)
	}
	below := int64(0)
	if _, err := invites.UpdateMaxUses(ctx, "abc", &below); !errors.Is(err, errcore.New(ctx, errs.InviteNotFoundKey)) {
		t.Fatalf("max uses on revoked invite = %v", err)
	}
	invite, err := invites.GetByCodeWithRevoked(ctx, "abc")
	if err != nil || invite.RevokedAt == nil || *invite.RevokedAt != now+1 {
		t.Fatalf("invite revoke overwritten = %+v, %v", invite, err)
	}

	if _, err := invites.Create(ctx, &model.ConversationGroupInvite{
		Code: "revoked", ConversationGroupID: group.ID, CreatedBy: user.ID, CreatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	if err := invites.Revoke(ctx, "revoked", now+1); err != nil {
		t.Fatal(err)
	}
	if err := invites.IncrementUse(ctx, "revoked", now); !errors.Is(err, errcore.New(ctx, errs.InviteNotFoundKey)) {
		t.Fatalf("increment revoked = %v", err)
	}
	expires := now
	if _, err := invites.Create(ctx, &model.ConversationGroupInvite{
		Code: "expired", ConversationGroupID: group.ID, CreatedBy: user.ID, ExpiresAt: &expires, CreatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	if err := invites.IncrementUse(ctx, "expired", now); !errors.Is(err, errcore.New(ctx, errs.InviteNotFoundKey)) {
		t.Fatalf("increment expired = %v", err)
	}
	maxUses := int64(1)
	if _, err := invites.Create(ctx, &model.ConversationGroupInvite{
		Code: "once", ConversationGroupID: group.ID, CreatedBy: user.ID, MaxUses: &maxUses, CreatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	if err := invites.IncrementUse(ctx, "once", now); err != nil {
		t.Fatal(err)
	}
	if err := invites.IncrementUse(ctx, "once", now); !errors.Is(err, errcore.New(ctx, errs.InviteNotFoundKey)) {
		t.Fatalf("second increment = %v", err)
	}
	once, err := invites.GetByCodeWithRevoked(ctx, "once")
	if err != nil || once.UseCount != 1 {
		t.Fatalf("once use_count = %+v, %v", once, err)
	}
	tooSmall := int64(0)
	if _, err := invites.UpdateMaxUses(ctx, "once", &tooSmall); !errors.Is(err, errcore.New(ctx, errs.InviteNotFoundKey)) {
		t.Fatalf("max uses below use_count = %v", err)
	}
	if _, err := invites.Create(ctx, &model.ConversationGroupInvite{
		Code: "used", ConversationGroupID: group.ID, CreatedBy: user.ID, MaxUses: &maxUses, UseCount: 1, CreatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	if err := invites.IncrementUse(ctx, "used", now); !errors.Is(err, errcore.New(ctx, errs.InviteNotFoundKey)) {
		t.Fatalf("increment used-up = %v", err)
	}

	requests := NewConversationGroupMembershipRequest(db)
	request, err := requests.Create(ctx, &model.ConversationGroupMembershipRequest{
		ConversationGroupID: group.ID, UserID: other.ID,
		Status: constant.ConversationGroupMembershipRequestStatusPending, CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := requests.Approve(ctx, request.ID, now+1); err != nil {
		t.Fatal(err)
	}
	if err := requests.Reject(ctx, request.ID, now+2); !errors.Is(err, errcore.New(ctx, errs.JoinRequestNotFoundKey)) {
		t.Fatalf("second resolve = %v", err)
	}
	if err := requests.Approve(ctx, request.ID, now+3); !errors.Is(err, errcore.New(ctx, errs.JoinRequestNotFoundKey)) {
		t.Fatalf("second approve = %v", err)
	}
	resolved, err := requests.GetByIDWithResolved(ctx, request.ID)
	if err != nil || resolved.Status != constant.ConversationGroupMembershipRequestStatusApproved || resolved.UpdatedAt != now+1 {
		t.Fatalf("resolve overwritten = %+v, %v", resolved, err)
	}

	files := NewFile(db)
	file, err := files.Create(ctx, &model.File{
		UploaderID: user.ID, StorageKey: "k", FileName: "a.png", MimeType: "image/png",
		SizeBytes: 4, SHA256: make([]byte, 32), Status: constant.FileStatusPending,
		CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	width, height, duration := int64(640), int64(480), int64(12)
	if err := files.Verify(ctx, file.ID, &width, &height, &duration, now+1); err != nil {
		t.Fatal(err)
	}
	verified, err := files.GetByID(ctx, file.ID)
	if err != nil || verified.Status != constant.FileStatusVerified || verified.UpdatedAt != now+1 {
		t.Fatalf("verify = %+v, %v", verified, err)
	}
	if verified.Width == nil || *verified.Width != width || verified.Height == nil || *verified.Height != height || verified.DurationMs == nil || *verified.DurationMs != duration {
		t.Fatalf("verify media = %+v", verified)
	}
	if err := files.Verify(ctx, file.ID, &width, &height, &duration, now+2); !errors.Is(err, errcore.New(ctx, errs.FileNotFoundKey)) {
		t.Fatalf("second verify = %v", err)
	}

	friendships := NewUserFriendship(db)
	if _, err := friendships.Create(ctx, &model.UserFriendship{
		RequesterID: user.ID, AddresseeID: other.ID,
		Status: constant.FriendshipStatusPending, CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	if err := friendships.Accept(ctx, user.ID, other.ID, now+1); err != nil {
		t.Fatal(err)
	}
	pair, err := friendships.GetPair(ctx, user.ID, other.ID)
	if err != nil || pair.Status != constant.FriendshipStatusAccepted || pair.UpdatedAt != now+1 {
		t.Fatalf("accept = %+v, %v", pair, err)
	}
	if err := friendships.Accept(ctx, user.ID, other.ID, now+2); !errors.Is(err, errcore.New(ctx, errs.FriendNotFoundKey)) {
		t.Fatalf("second accept = %v", err)
	}
	stillPair, err := friendships.GetPair(ctx, user.ID, other.ID)
	if err != nil || stillPair.UpdatedAt != now+1 {
		t.Fatalf("accept overwritten = %+v, %v", stillPair, err)
	}

	conv := createScopeConversation(t, ctx, db, user.ID, now)
	msg := createScopeMessage(t, ctx, NewMessage(db), conv.ID, user.ID, now)
	texts := NewMessageText(db)
	content := "hi"
	if _, err := texts.Create(ctx, &model.MessageText{MessageID: msg.ID, Content: &content}); err != nil {
		t.Fatal(err)
	}
	edited := "hi!"
	if err := texts.Update(ctx, msg.ID, &edited, now+1); err != nil {
		t.Fatal(err)
	}
	text, err := texts.Get(ctx, msg.ID)
	if err != nil || text.Content == nil || *text.Content != edited || text.EditedAt == nil || *text.EditedAt != now+1 {
		t.Fatalf("edit = %+v, %v", text, err)
	}
	if err := texts.Update(ctx, 0, &edited, now+2); !errors.Is(err, errcore.New(ctx, errs.MessageNotFoundKey)) {
		t.Fatalf("missing edit = %v", err)
	}

	convos := NewConversation(db)
	if err := convos.SoftDelete(ctx, conv.ID, now+1); err != nil {
		t.Fatal(err)
	}
	deletedConv, err := convos.GetByIDWithDeleted(ctx, conv.ID)
	if err != nil || deletedConv.DeletedAt == nil || *deletedConv.DeletedAt != now+1 {
		t.Fatalf("soft delete conversation = %+v, %v", deletedConv, err)
	}
	if err := convos.SoftDelete(ctx, conv.ID, now+2); !errors.Is(err, errcore.New(ctx, errs.ConversationNotFoundKey)) {
		t.Fatalf("second conversation delete = %v", err)
	}
	stillConv, err := convos.GetByIDWithDeleted(ctx, conv.ID)
	if err != nil || stillConv.DeletedAt == nil || *stillConv.DeletedAt != now+1 {
		t.Fatalf("conversation delete overwritten = %+v, %v", stillConv, err)
	}
	if err := NewMessage(db).SoftDelete(ctx, msg.ID, now+1); err != nil {
		t.Fatal(err)
	}
	deletedMsg, err := NewMessage(db).GetByIDWithDeleted(ctx, msg.ID)
	if err != nil || deletedMsg.DeletedAt == nil || *deletedMsg.DeletedAt != now+1 {
		t.Fatalf("soft delete message = %+v, %v", deletedMsg, err)
	}
	if err := NewMessage(db).SoftDelete(ctx, msg.ID, now+2); !errors.Is(err, errcore.New(ctx, errs.MessageNotFoundKey)) {
		t.Fatalf("second message delete = %v", err)
	}
	stillMsg, err := NewMessage(db).GetByIDWithDeleted(ctx, msg.ID)
	if err != nil || stillMsg.DeletedAt == nil || *stillMsg.DeletedAt != now+1 {
		t.Fatalf("message delete overwritten = %+v, %v", stillMsg, err)
	}
}

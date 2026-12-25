//nolint:all // test file
package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
)

func TestMemberGroupHidesLeftMembers(t *testing.T) {
	ctx := context.Background()
	db := openScopeDB(t)
	now := timer.Millis(1_700_000_000_000)
	groups := NewMemberGroup(db)
	members := NewMember(db)

	ali := createScopeUser(t, ctx, db, "ali", "ali@example.com", now)
	sam := createScopeUser(t, ctx, db, "sam", "sam@example.com", now)
	conv, err := NewConversation(db).Create(ctx, &model.Conversation{
		Type: constant.ConversationTypeGroup, CreatedBy: ali.ID, CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	aliMember := createScopeMember(t, ctx, db, conv.ID, ali.ID, now)
	samMember := createScopeMember(t, ctx, db, conv.ID, sam.ID, now)
	if _, err := groups.Create(ctx, &model.MemberGroup{
		MemberID: aliMember.ID, Role: constant.MemberRoleOwner,
		NotificationLevel: constant.NotificationLevelAll, JoinedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := groups.Create(ctx, &model.MemberGroup{
		MemberID: samMember.ID, Role: constant.MemberRoleMember,
		NotificationLevel: constant.NotificationLevelAll, JoinedAt: now,
	}); err != nil {
		t.Fatal(err)
	}

	leftAt := now + 1
	reason := constant.LeftReasonLeft
	if err := groups.MarkLeft(ctx, samMember.ID, leftAt, reason); err != nil {
		t.Fatalf("mark left = %v", err)
	}
	left, err := groups.GetWithLeft(ctx, samMember.ID)
	if err != nil || left.LeftAt == nil {
		t.Fatalf("get left = %+v, %v", left, err)
	}
	if _, err := groups.Get(ctx, samMember.ID); !errors.Is(err, errcore.New(ctx, errs.MemberNotFoundKey)) {
		t.Fatalf("get left = %v", err)
	}
	got, err := groups.GetWithLeft(ctx, samMember.ID)
	if err != nil || got.LeftAt == nil {
		t.Fatalf("get with left = %+v, %v", got, err)
	}
	active, err := groups.Get(ctx, aliMember.ID)
	if err != nil || active.MemberID != aliMember.ID {
		t.Fatalf("get active = %+v, %v", active, err)
	}
	withLeft, err := groups.GetWithLeft(ctx, aliMember.ID)
	if err != nil || withLeft.MemberID != aliMember.ID {
		t.Fatalf("get active with left = %+v, %v", withLeft, err)
	}

	listed, err := groups.ListByMemberIDs(ctx, []id.Member{aliMember.ID, samMember.ID})
	if err != nil || len(listed) != 1 || listed[0].MemberID != aliMember.ID {
		t.Fatalf("list = %+v, %v", listed, err)
	}
	byConv, err := members.ListByConversation(ctx, conv.ID)
	if err != nil || len(byConv) != 1 || byConv[0].ID != aliMember.ID {
		t.Fatalf("list by conversation = %+v, %v", byConv, err)
	}
	byUser, err := members.ListByUser(ctx, sam.ID)
	if err != nil || len(byUser) != 0 {
		t.Fatalf("list by user = %+v, %v", byUser, err)
	}
	ids, err := members.ListUserIDs(ctx, conv.ID)
	if err != nil || len(ids) != 1 || ids[0] != ali.ID {
		t.Fatalf("list user ids = %v, %v", ids, err)
	}
	count, err := members.CountByConversation(ctx, conv.ID)
	if err != nil || count != 1 {
		t.Fatalf("count = %d, %v", count, err)
	}
	still, err := members.Get(ctx, conv.ID, sam.ID)
	if err != nil || still.ID != samMember.ID {
		t.Fatalf("members get after leave = %+v, %v", still, err)
	}
}

func TestRefreshTokenHidesRotatedAndExpired(t *testing.T) {
	ctx := context.Background()
	db := openScopeDB(t)
	now := timer.Millis(1_700_000_000_000)
	tokens := NewUserRefreshToken(db)
	user := createScopeUser(t, ctx, db, "ali", "ali@example.com", now)
	session, err := NewUserSession(db).Create(ctx, &model.UserSession{
		UserID: user.ID, InstallationKey: "phone-1", CreatedAt: now, LastSeenAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}

	live, err := tokens.Create(ctx, &model.UserRefreshToken{
		UserID: user.ID, SessionID: session.ID, TokenHash: "live", CreatedAt: now, ExpiresAt: now + 10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := tokens.Rotate(ctx, live.ID, "live", now+1); err != nil {
		t.Fatal(err)
	}
	next, err := tokens.Create(ctx, &model.UserRefreshToken{
		UserID: user.ID, SessionID: session.ID, TokenHash: "next", CreatedAt: now, ExpiresAt: now + 10,
	})
	if err != nil {
		t.Fatal(err)
	}
	expiredSession, err := NewUserSession(db).Create(ctx, &model.UserSession{
		UserID: user.ID, InstallationKey: "phone-2", CreatedAt: now, LastSeenAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	expired, err := tokens.Create(ctx, &model.UserRefreshToken{
		UserID: user.ID, SessionID: expiredSession.ID, TokenHash: "expired", CreatedAt: now, ExpiresAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := tokens.GetByHash(ctx, "next", now); err != nil {
		t.Fatalf("get live hash = %v", err)
	}
	if _, err := tokens.GetByHashWithRotate(ctx, "next"); err != nil {
		t.Fatalf("get live hash with rotate = %v", err)
	}
	if _, err := tokens.GetByHash(ctx, "live", now); !errors.Is(err, errcore.New(ctx, errs.RefreshTokenNotFoundKey)) {
		t.Fatalf("get rotated hash = %v", err)
	}
	gotRotated, err := tokens.GetByHashWithRotate(ctx, "live")
	if err != nil || gotRotated.RotatedAt == nil {
		t.Fatalf("get rotated with rotate = %+v, %v", gotRotated, err)
	}
	if _, err := tokens.GetByID(ctx, expired.ID, now); !errors.Is(err, errcore.New(ctx, errs.RefreshTokenNotFoundKey)) {
		t.Fatalf("get expired = %v", err)
	}
	gotExpired, err := tokens.GetByIDWithRotate(ctx, expired.ID)
	if err != nil || gotExpired.ID != expired.ID {
		t.Fatalf("get expired with rotate = %+v, %v", gotExpired, err)
	}
	listed, err := tokens.ListByUser(ctx, user.ID, now)
	if err != nil || len(listed) != 1 || listed[0].ID != next.ID {
		t.Fatalf("list = %+v, %v", listed, err)
	}
}

func TestInviteHidesUnusableRows(t *testing.T) {
	ctx := context.Background()
	db := openScopeDB(t)
	now := timer.Millis(1_700_000_000_000)
	invites := NewConversationGroupInvite(db)
	user := createScopeUser(t, ctx, db, "ali", "ali@example.com", now)
	conv, err := NewConversation(db).Create(ctx, &model.Conversation{
		Type: constant.ConversationTypeGroup, CreatedBy: user.ID, CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewConversationGroup(db).Create(ctx, &model.ConversationGroup{ConversationID: conv.ID, Name: "room"}); err != nil {
		t.Fatal(err)
	}

	if _, err := invites.Create(ctx, &model.ConversationGroupInvite{
		Code: "live", ConversationGroupID: conv.ID, CreatedBy: user.ID, CreatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := invites.Create(ctx, &model.ConversationGroupInvite{
		Code: "revoked", ConversationGroupID: conv.ID, CreatedBy: user.ID, CreatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	if err := invites.Revoke(ctx, "revoked", now+1); err != nil {
		t.Fatal(err)
	}
	expires := now
	if _, err := invites.Create(ctx, &model.ConversationGroupInvite{
		Code: "expired", ConversationGroupID: conv.ID, CreatedBy: user.ID, ExpiresAt: &expires, CreatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	maxUses := int64(1)
	if _, err := invites.Create(ctx, &model.ConversationGroupInvite{
		Code: "used", ConversationGroupID: conv.ID, CreatedBy: user.ID, MaxUses: &maxUses, UseCount: 1, CreatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}

	if _, err := invites.GetByCode(ctx, "live", now); err != nil {
		t.Fatalf("get live = %v", err)
	}
	if _, err := invites.GetByCodeWithRevoked(ctx, "live"); err != nil {
		t.Fatalf("get live with revoked = %v", err)
	}
	for _, code := range []string{"revoked", "expired", "used"} {
		if _, err := invites.GetByCode(ctx, code, now); !errors.Is(err, errcore.New(ctx, errs.InviteNotFoundKey)) {
			t.Fatalf("get %s = %v", code, err)
		}
		if _, err := invites.GetByCodeWithRevoked(ctx, code); err != nil {
			t.Fatalf("get %s with revoked = %v", code, err)
		}
	}
	listed, err := invites.ListByGroup(ctx, conv.ID, now)
	if err != nil || len(listed) != 1 || listed[0].Code != "live" {
		t.Fatalf("list = %+v, %v", listed, err)
	}
}

func TestJoinRequestHidesResolved(t *testing.T) {
	ctx := context.Background()
	db := openScopeDB(t)
	now := timer.Millis(1_700_000_000_000)
	requests := NewConversationGroupJoinRequest(db)
	owner := createScopeUser(t, ctx, db, "ali", "ali@example.com", now)
	pat := createScopeUser(t, ctx, db, "pat", "pat@example.com", now)
	conv, err := NewConversation(db).Create(ctx, &model.Conversation{
		Type: constant.ConversationTypeGroup, CreatedBy: owner.ID, CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewConversationGroup(db).Create(ctx, &model.ConversationGroup{ConversationID: conv.ID, Name: "room"}); err != nil {
		t.Fatal(err)
	}

	pending, err := requests.Create(ctx, &model.ConversationGroupJoinRequest{
		ConversationGroupID: conv.ID, UserID: pat.ID,
		Status: constant.JoinRequestStatusPending, CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := requests.GetByID(ctx, pending.ID); err != nil {
		t.Fatalf("get pending = %v", err)
	}
	if _, err := requests.GetByIDWithResolved(ctx, pending.ID); err != nil {
		t.Fatalf("get pending with resolved = %v", err)
	}

	if err := requests.Approve(ctx, pending.ID, now+1); err != nil {
		t.Fatalf("approve = %v", err)
	}
	approved, err := requests.GetByIDWithResolved(ctx, pending.ID)
	if err != nil || approved.Status != constant.JoinRequestStatusApproved {
		t.Fatalf("approve reload = %+v, %v", approved, err)
	}
	if _, err := requests.GetByID(ctx, pending.ID); !errors.Is(err, errcore.New(ctx, errs.JoinRequestNotFoundKey)) {
		t.Fatalf("get approved = %v", err)
	}
	got, err := requests.GetByIDWithResolved(ctx, pending.ID)
	if err != nil || got.Status != constant.JoinRequestStatusApproved {
		t.Fatalf("get approved with resolved = %+v, %v", got, err)
	}
	listed, err := requests.ListByUser(ctx, pat.ID)
	if err != nil || len(listed) != 0 {
		t.Fatalf("list = %+v, %v", listed, err)
	}
	withResolved, err := requests.ListByUserWithResolved(ctx, pat.ID)
	if err != nil || len(withResolved) != 1 || withResolved[0].ID != pending.ID {
		t.Fatalf("list with resolved = %+v, %v", withResolved, err)
	}
}

func TestFileHidesPending(t *testing.T) {
	ctx := context.Background()
	db := openScopeDB(t)
	now := timer.Millis(1_700_000_000_000)
	files := NewFile(db)
	user := createScopeUser(t, ctx, db, "ali", "ali@example.com", now)

	pending, err := files.Create(ctx, &model.File{
		UploaderID: user.ID, StorageKey: "pending", FileName: "a.png", MimeType: "image/png",
		SizeBytes: 4, SHA256: make([]byte, 32), Status: constant.FileStatusPending,
		CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	verified, err := files.Create(ctx, &model.File{
		UploaderID: user.ID, StorageKey: "verified", FileName: "b.png", MimeType: "image/png",
		SizeBytes: 4, SHA256: append([]byte{1}, make([]byte, 31)...), Status: constant.FileStatusVerified,
		CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := files.GetByID(ctx, pending.ID); !errors.Is(err, errcore.New(ctx, errs.FileNotFoundKey)) {
		t.Fatalf("get pending = %v", err)
	}
	gotPending, err := files.GetByIDWithPending(ctx, pending.ID)
	if err != nil || gotPending.ID != pending.ID {
		t.Fatalf("get pending with pending = %+v, %v", gotPending, err)
	}
	if _, err := files.GetByID(ctx, verified.ID); err != nil {
		t.Fatalf("get verified = %v", err)
	}
	if _, err := files.GetByIDWithPending(ctx, verified.ID); err != nil {
		t.Fatalf("get verified with pending = %v", err)
	}
	if _, err := files.GetByStorageKey(ctx, "pending"); !errors.Is(err, errcore.New(ctx, errs.FileNotFoundKey)) {
		t.Fatalf("get pending key = %v", err)
	}
	if _, err := files.GetByStorageKeyWithPending(ctx, "pending"); err != nil {
		t.Fatalf("get pending key with pending = %v", err)
	}

	byIDs, err := files.GetByIDs(ctx, []id.File{pending.ID, verified.ID})
	if err != nil || len(byIDs) != 1 || byIDs[0].ID != verified.ID {
		t.Fatalf("get by ids = %+v, %v", byIDs, err)
	}
	byIDsPending, err := files.GetByIDsWithPending(ctx, []id.File{pending.ID, verified.ID})
	if err != nil || len(byIDsPending) != 2 {
		t.Fatalf("get by ids with pending = %+v, %v", byIDsPending, err)
	}
	listed, err := files.ListByUploader(ctx, user.ID, 10)
	if err != nil || len(listed) != 1 || listed[0].ID != verified.ID {
		t.Fatalf("list by uploader = %+v, %v", listed, err)
	}
	listedPending, err := files.ListByUploaderWithPending(ctx, user.ID, 10)
	if err != nil || len(listedPending) != 2 {
		t.Fatalf("list by uploader with pending = %+v, %v", listedPending, err)
	}
	byHash, err := files.ListBySHA256(ctx, pending.SHA256)
	if err != nil || len(byHash) != 0 {
		t.Fatalf("list by sha256 = %+v, %v", byHash, err)
	}
	byHashPending, err := files.ListBySHA256WithPending(ctx, pending.SHA256)
	if err != nil || len(byHashPending) != 1 {
		t.Fatalf("list by sha256 with pending = %+v, %v", byHashPending, err)
	}
}

//nolint:all // test file
package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
)

func TestUserSoftDeleteHidesDefaultReads(t *testing.T) {
	ctx := context.Background()
	db := openScopeDB(t)
	now := timer.Millis(1_700_000_000_000)
	users := NewUser(db)

	live := createScopeUser(t, ctx, db, "ali", "ali@example.com", now)
	gone := createScopeUser(t, ctx, db, "sam", "sam@example.com", now)

	if err := users.SoftDelete(ctx, gone.ID, now+1); err != nil {
		t.Fatal(err)
	}
	deleted, err := users.GetByIDWithDeleted(ctx, gone.ID)
	if err != nil {
		t.Fatal(err)
	}
	if deleted.DeletedAt == nil || *deleted.DeletedAt != now+1 || deleted.UpdatedAt != now+1 {
		t.Fatalf("soft delete reload = %+v", deleted)
	}

	if _, err := users.GetByID(ctx, gone.ID); !errors.Is(err, errcore.New(ctx, errs.UserNotFoundKey)) {
		t.Fatalf("get deleted = %v", err)
	}
	got, err := users.GetByIDWithDeleted(ctx, gone.ID)
	if err != nil || got.ID != gone.ID || got.DeletedAt == nil {
		t.Fatalf("get with deleted = %+v, %v", got, err)
	}

	listed, err := users.GetByIDs(ctx, []id.User{live.ID, gone.ID})
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 || listed[0].ID != live.ID {
		t.Fatalf("list = %+v", listed)
	}
	withDeleted, err := users.GetByIDsWithDeleted(ctx, []id.User{live.ID, gone.ID})
	if err != nil {
		t.Fatal(err)
	}
	if len(withDeleted) != 2 {
		t.Fatalf("list with deleted = %+v", withDeleted)
	}
}

func TestConversationSoftDeleteHidesDefaultReads(t *testing.T) {
	ctx := context.Background()
	db := openScopeDB(t)
	now := timer.Millis(1_700_000_000_000)
	convos := NewConversation(db)

	owner := createScopeUser(t, ctx, db, "ali", "ali@example.com", now)
	live := createScopeConversation(t, ctx, db, owner.ID, now)
	gone := createScopeConversation(t, ctx, db, owner.ID, now)

	if err := convos.SoftDelete(ctx, gone.ID, now+1); err != nil {
		t.Fatal(err)
	}
	deleted, err := convos.GetByIDWithDeleted(ctx, gone.ID)
	if err != nil {
		t.Fatal(err)
	}
	if deleted.DeletedAt == nil || *deleted.DeletedAt != now+1 || deleted.UpdatedAt != now+1 {
		t.Fatalf("soft delete reload = %+v", deleted)
	}

	if _, err := convos.GetByID(ctx, gone.ID); !errors.Is(err, errcore.New(ctx, errs.ConversationNotFoundKey)) {
		t.Fatalf("get deleted = %v", err)
	}
	got, err := convos.GetByIDWithDeleted(ctx, gone.ID)
	if err != nil || got.ID != gone.ID || got.DeletedAt == nil {
		t.Fatalf("get with deleted = %+v, %v", got, err)
	}

	listed, err := convos.GetByIDs(ctx, []id.Conversation{live.ID, gone.ID})
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 || listed[0].ID != live.ID {
		t.Fatalf("list = %+v", listed)
	}
	withDeleted, err := convos.GetByIDsWithDeleted(ctx, []id.Conversation{live.ID, gone.ID})
	if err != nil {
		t.Fatal(err)
	}
	if len(withDeleted) != 2 {
		t.Fatalf("list with deleted = %+v", withDeleted)
	}
}

func TestMessageSoftDeleteHidesDefaultReads(t *testing.T) {
	ctx := context.Background()
	db := openScopeDB(t)
	now := timer.Millis(1_700_000_000_000)
	messages := NewMessage(db)

	ali := createScopeUser(t, ctx, db, "ali", "ali@example.com", now)
	conv := createScopeConversation(t, ctx, db, ali.ID, now)
	member := createScopeMember(t, ctx, db, conv.ID, ali.ID, now)
	live := createScopeMessage(t, ctx, messages, conv.ID, ali.ID, now)
	gone := createScopeMessage(t, ctx, messages, conv.ID, ali.ID, now+1)

	if err := messages.SoftDelete(ctx, gone.ID, now+2); err != nil {
		t.Fatal(err)
	}
	deleted, err := messages.GetByIDWithDeleted(ctx, gone.ID)
	if err != nil {
		t.Fatal(err)
	}
	if deleted.DeletedAt == nil || *deleted.DeletedAt != now+2 || deleted.UpdatedAt != now+2 {
		t.Fatalf("soft delete reload = %+v", deleted)
	}

	if _, err := messages.GetByID(ctx, gone.ID); !errors.Is(err, errcore.New(ctx, errs.MessageNotFoundKey)) {
		t.Fatalf("get deleted = %v", err)
	}
	got, err := messages.GetByIDWithDeleted(ctx, gone.ID)
	if err != nil || got.ID != gone.ID || got.DeletedAt == nil {
		t.Fatalf("get with deleted = %+v, %v", got, err)
	}

	listed, err := messages.GetByIDs(ctx, []id.Message{live.ID, gone.ID})
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 || listed[0].ID != live.ID {
		t.Fatalf("get by ids = %+v", listed)
	}
	withDeleted, err := messages.GetByIDsWithDeleted(ctx, []id.Message{live.ID, gone.ID})
	if err != nil {
		t.Fatal(err)
	}
	if len(withDeleted) != 2 {
		t.Fatalf("get by ids with deleted = %+v", withDeleted)
	}

	newest, err := messages.ListNewest(ctx, conv.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	assertMessageIDs(t, newest, live.ID)
	newestDeleted, err := messages.ListNewestWithDeleted(ctx, conv.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	assertMessageIDs(t, newestDeleted, gone.ID, live.ID)

	if _, err := messages.Get(ctx, conv.ID, member.ID, nil, gone.ID); !errors.Is(err, errcore.New(ctx, errs.MessageNotFoundKey)) {
		t.Fatalf("scoped get deleted = %v", err)
	}
	scoped, err := messages.GetWithDeleted(ctx, conv.ID, member.ID, nil, gone.ID)
	if err != nil || scoped.ID != gone.ID || scoped.DeletedAt == nil {
		t.Fatalf("scoped get with deleted = %+v, %v", scoped, err)
	}

	page, err := messages.List(ctx, conv.ID, member.ID, nil, 10, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertMessageIDs(t, page.Items, live.ID)
	pageDeleted, err := messages.ListWithDeleted(ctx, conv.ID, member.ID, nil, 10, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertMessageIDs(t, pageDeleted.Items, gone.ID, live.ID)
}

func TestUserSoftDeleteRejectsSecondDeleteAndMissing(t *testing.T) {
	ctx := context.Background()
	db := openScopeDB(t)
	now := timer.Millis(1_700_000_000_000)
	users := NewUser(db)
	gone := createScopeUser(t, ctx, db, "sam", "sam@example.com", now)

	if err := users.SoftDelete(ctx, gone.ID, now+1); err != nil {
		t.Fatal(err)
	}
	if err := users.SoftDelete(ctx, gone.ID, now+2); !errors.Is(err, errcore.New(ctx, errs.UserNotFoundKey)) {
		t.Fatalf("second delete = %v", err)
	}
	got, err := users.GetByIDWithDeleted(ctx, gone.ID)
	if err != nil || got.DeletedAt == nil || *got.DeletedAt != now+1 {
		t.Fatalf("original deleted_at = %+v, %v", got, err)
	}
	if err := users.SoftDelete(ctx, 0, now+3); !errors.Is(err, errcore.New(ctx, errs.UserNotFoundKey)) {
		t.Fatalf("missing delete = %v", err)
	}
}

func TestConversationSoftDeleteRejectsSecondDeleteAndMissing(t *testing.T) {
	ctx := context.Background()
	db := openScopeDB(t)
	now := timer.Millis(1_700_000_000_000)
	convos := NewConversation(db)
	owner := createScopeUser(t, ctx, db, "ali", "ali@example.com", now)
	gone := createScopeConversation(t, ctx, db, owner.ID, now)

	if err := convos.SoftDelete(ctx, gone.ID, now+1); err != nil {
		t.Fatal(err)
	}
	if err := convos.SoftDelete(ctx, gone.ID, now+2); !errors.Is(err, errcore.New(ctx, errs.ConversationNotFoundKey)) {
		t.Fatalf("second delete = %v", err)
	}
	got, err := convos.GetByIDWithDeleted(ctx, gone.ID)
	if err != nil || got.DeletedAt == nil || *got.DeletedAt != now+1 {
		t.Fatalf("original deleted_at = %+v, %v", got, err)
	}
	if err := convos.SoftDelete(ctx, 0, now+3); !errors.Is(err, errcore.New(ctx, errs.ConversationNotFoundKey)) {
		t.Fatalf("missing delete = %v", err)
	}
}

func TestMessageSoftDeleteRejectsSecondDeleteAndMissing(t *testing.T) {
	ctx := context.Background()
	db := openScopeDB(t)
	now := timer.Millis(1_700_000_000_000)
	messages := NewMessage(db)
	ali := createScopeUser(t, ctx, db, "ali", "ali@example.com", now)
	conv := createScopeConversation(t, ctx, db, ali.ID, now)
	gone := createScopeMessage(t, ctx, messages, conv.ID, ali.ID, now)

	if err := messages.SoftDelete(ctx, gone.ID, now+1); err != nil {
		t.Fatal(err)
	}
	if err := messages.SoftDelete(ctx, gone.ID, now+2); !errors.Is(err, errcore.New(ctx, errs.MessageNotFoundKey)) {
		t.Fatalf("second delete = %v", err)
	}
	got, err := messages.GetByIDWithDeleted(ctx, gone.ID)
	if err != nil || got.DeletedAt == nil || *got.DeletedAt != now+1 {
		t.Fatalf("original deleted_at = %+v, %v", got, err)
	}
	if err := messages.SoftDelete(ctx, 0, now+3); !errors.Is(err, errcore.New(ctx, errs.MessageNotFoundKey)) {
		t.Fatalf("missing delete = %v", err)
	}
}

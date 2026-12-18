//nolint:all // test file
package repository

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
)

func TestMessageScopeGetAndList(t *testing.T) {
	ctx := context.Background()
	db := openScopeDB(t)
	now := timer.Millis(1_700_000_000_000)

	ali := createScopeUser(t, ctx, db, "ali", "ali@example.com", now)
	sam := createScopeUser(t, ctx, db, "sam", "sam@example.com", now)
	conv := createScopeConversation(t, ctx, db, ali.ID, now)
	other := createScopeConversation(t, ctx, db, sam.ID, now)
	aliMember := createScopeMember(t, ctx, db, conv.ID, ali.ID, now)
	samMember := createScopeMember(t, ctx, db, conv.ID, sam.ID, now)

	messages := NewMessage(db)
	first := createScopeMessage(t, ctx, messages, conv.ID, ali.ID, now)
	second := createScopeMessage(t, ctx, messages, conv.ID, ali.ID, now+1)
	third := createScopeMessage(t, ctx, messages, conv.ID, ali.ID, now+2)
	foreign := createScopeMessage(t, ctx, messages, other.ID, sam.ID, now)

	got, err := messages.Get(ctx, conv.ID, aliMember.ID, nil, second.ID)
	if err != nil || got.ID != second.ID {
		t.Fatalf("get = %+v, %v", got, err)
	}
	if _, err := messages.Get(ctx, conv.ID, aliMember.ID, nil, foreign.ID); !errors.Is(err, errcore.New(ctx, errs.MessageNotFoundKey)) {
		t.Fatalf("other conversation get = %v", err)
	}

	page, err := messages.List(ctx, conv.ID, aliMember.ID, nil, 10, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertMessageIDs(t, page.Items, third.ID, second.ID, first.ID)

	cleared := first.ID
	if _, err := messages.Get(ctx, conv.ID, aliMember.ID, &cleared, first.ID); !errors.Is(err, errcore.New(ctx, errs.MessageNotFoundKey)) {
		t.Fatalf("cleared get = %v", err)
	}
	clearedPage, err := messages.List(ctx, conv.ID, aliMember.ID, &cleared, 10, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertMessageIDs(t, clearedPage.Items, third.ID, second.ID)

	if _, err := NewMemberMessageDelete(db).Create(ctx, &model.MemberMessageDelete{
		MessageID: second.ID, MemberID: aliMember.ID, DeletedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := messages.Get(ctx, conv.ID, aliMember.ID, nil, second.ID); !errors.Is(err, errcore.New(ctx, errs.MessageNotFoundKey)) {
		t.Fatalf("hidden get = %v", err)
	}
	hiddenPage, err := messages.List(ctx, conv.ID, aliMember.ID, nil, 10, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertMessageIDs(t, hiddenPage.Items, third.ID, first.ID)

	still, err := messages.Get(ctx, conv.ID, samMember.ID, nil, second.ID)
	if err != nil || still.ID != second.ID {
		t.Fatalf("other member get = %+v, %v", still, err)
	}
}

func openScopeDB(t *testing.T) *database.DB {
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

func createScopeUser(t *testing.T, ctx context.Context, db *database.DB, username, email string, now timer.Millis) model.User {
	t.Helper()
	user, err := NewUser(db).Create(ctx, &model.User{
		Username: username, Email: email, PasswordHash: "hash", DisplayName: username,
		Status: constant.UserStatusOnline, CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	return user
}

func createScopeConversation(t *testing.T, ctx context.Context, db *database.DB, createdBy id.User, now timer.Millis) model.Conversation {
	t.Helper()
	conv, err := NewConversation(db).Create(ctx, &model.Conversation{
		Type: constant.ConversationTypeDirect, CreatedBy: createdBy, CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	return conv
}

func createScopeMember(t *testing.T, ctx context.Context, db *database.DB, conv id.Conversation, user id.User, now timer.Millis) model.Member {
	t.Helper()
	member, err := NewMember(db).Create(ctx, &model.Member{
		ConversationID: conv, UserID: user, LastReadAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	return member
}

func createScopeMessage(t *testing.T, ctx context.Context, messages *Message, conv id.Conversation, sender id.User, now timer.Millis) model.Message {
	t.Helper()
	msg, err := messages.Create(ctx, &model.Message{
		ConversationID: conv, SenderID: sender, Kind: constant.MessageKindText,
		CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	return msg
}

func assertMessageIDs(t *testing.T, items []model.Message, want ...id.Message) {
	t.Helper()
	if len(items) != len(want) {
		t.Fatalf("len = %d want %d", len(items), len(want))
	}
	for i, messageID := range want {
		if items[i].ID != messageID {
			t.Fatalf("items[%d] = %d want %d", i, items[i].ID, messageID)
		}
	}
}

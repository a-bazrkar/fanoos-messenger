//nolint:all // test file
package service

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/input"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	pkgcache "github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/cache"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/subscription"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/repository"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/service/cache"
)

func TestMessagesAroundWindow(t *testing.T) {
	ctx := context.Background()
	env := openHistoryEnv(t)
	now := timer.Millis(1_700_000_000_000)

	ali := env.user(t, "ali", "ali@example.com", now)
	sam := env.user(t, "sam", "sam@example.com", now)
	pat := env.user(t, "pat", "pat@example.com", now)
	conv := env.conversation(t, ali.ID, now)
	other := env.conversation(t, sam.ID, now)
	aliMember := env.member(t, conv.ID, ali.ID, now)
	env.member(t, conv.ID, sam.ID, now)

	ids := make([]id.Message, 0, 5)
	for i := 0; i < 5; i++ {
		ids = append(ids, env.message(t, conv.ID, ali.ID, now+timer.Millis(i)).ID)
	}
	foreign := env.message(t, other.ID, sam.ID, now)

	window, err := env.svc.MessagesAround(ctx, ali.ID, input.MessagesAround{
		ConversationID: conv.ID, Anchor: ids[2], Limit: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(window.Items) != 3 || window.Items[0].ID != ids[3] || window.Items[1].ID != ids[2] || window.Items[2].ID != ids[1] {
		t.Fatalf("window = %+v", window.Items)
	}
	if !window.HasMoreBefore || !window.HasMoreAfter {
		t.Fatalf("has more = before %v after %v", window.HasMoreBefore, window.HasMoreAfter)
	}

	if _, err := env.svc.MessagesAround(ctx, ali.ID, input.MessagesAround{
		ConversationID: conv.ID, Anchor: foreign.ID, Limit: 1,
	}); !errors.Is(err, errcore.New(ctx, errs.MessageNotFoundKey)) {
		t.Fatalf("foreign anchor = %v", err)
	}

	cleared := ids[1]
	moved, err := repository.NewMember(env.db).SetClearedBefore(ctx, aliMember.ID, cleared, now)
	if err != nil || !moved {
		t.Fatalf("clear history = %v, %v", moved, err)
	}
	if _, err := env.svc.MessagesAround(ctx, ali.ID, input.MessagesAround{
		ConversationID: conv.ID, Anchor: ids[1], Limit: 1,
	}); !errors.Is(err, errcore.New(ctx, errs.MessageNotFoundKey)) {
		t.Fatalf("cleared anchor = %v", err)
	}

	if _, err := repository.NewMemberMessageDelete(env.db).Create(ctx, &model.MemberMessageDelete{
		MessageID: ids[3], MemberID: aliMember.ID, DeletedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := env.svc.MessagesAround(ctx, ali.ID, input.MessagesAround{
		ConversationID: conv.ID, Anchor: ids[3], Limit: 1,
	}); !errors.Is(err, errcore.New(ctx, errs.MessageNotFoundKey)) {
		t.Fatalf("hidden anchor = %v", err)
	}

	if _, err := env.svc.MessagesAround(ctx, pat.ID, input.MessagesAround{
		ConversationID: conv.ID, Anchor: ids[2], Limit: 1,
	}); !errors.Is(err, errcore.New(ctx, errs.MemberNotFoundKey)) {
		t.Fatalf("non-member = %v", err)
	}
}

func TestMessagesKeepSoftDeletedTombstones(t *testing.T) {
	ctx := context.Background()
	env := openHistoryEnv(t)
	now := timer.Millis(1_700_000_000_000)

	ali := env.user(t, "ali", "ali@example.com", now)
	conv := env.conversation(t, ali.ID, now)
	env.member(t, conv.ID, ali.ID, now)

	live := env.message(t, conv.ID, ali.ID, now)
	gone := env.message(t, conv.ID, ali.ID, now+1)
	if err := repository.NewMessage(env.db).SoftDelete(ctx, gone.ID, now+2); err != nil {
		t.Fatal(err)
	}

	page, err := env.svc.Messages(ctx, ali.ID, input.ListMessages{ConversationID: conv.ID, Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 2 || page.Items[0].ID != gone.ID || page.Items[1].ID != live.ID {
		t.Fatalf("history = %+v", page.Items)
	}
	if page.Items[0].DeletedAt == nil {
		t.Fatal("deleted message missing tombstone")
	}

	window, err := env.svc.MessagesAround(ctx, ali.ID, input.MessagesAround{
		ConversationID: conv.ID, Anchor: gone.ID, Limit: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(window.Items) != 2 || window.Items[0].ID != gone.ID || window.Items[0].DeletedAt == nil {
		t.Fatalf("around tombstone = %+v", window.Items)
	}
}

type historyEnv struct {
	db  *database.DB
	svc *Service
}

func openHistoryEnv(t *testing.T) historyEnv {
	t.Helper()
	ctx := context.Background()
	db, transactor, err := database.New(ctx, database.Config{
		Path: ":memory:", MaxOpenConns: 1, MaxIdleConns: 1,
		BusyTimeout: time.Second, SlowThreshold: 200 * time.Millisecond, LogLevel: database.LogWarn,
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
	repo := Repository{
		Conversation: ConversationRepos{ConversationRepository: repository.NewConversation(db)},
		Member: MemberRepos{
			MemberRepository: repository.NewMember(db),
			Group:            repository.NewMemberGroup(db),
		},
		Message: MessageRepos{MessageRepository: repository.NewMessage(db)},
	}
	svc := NewService(Dependencies{
		Transactor: transactor,
		Repo:       repo,
		Clock:      timer.New(),
		Watchers:   subscription.New[id.User, domain.WatchAccess](200),
		Cache: Caches{
			Member: cache.NewMembers(repo.Member, pkgcache.Config{MaxSize: 100, TTL: time.Hour}),
		},
	})
	return historyEnv{db: db, svc: svc}
}

func (e historyEnv) user(t *testing.T, username, email string, now timer.Millis) model.User {
	t.Helper()
	user, err := repository.NewUser(e.db).Create(context.Background(), &model.User{
		Username: username, Email: email, PasswordHash: "hash", DisplayName: username,
		CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	return user
}

func (e historyEnv) conversation(t *testing.T, createdBy id.User, now timer.Millis) model.Conversation {
	t.Helper()
	conv, err := repository.NewConversation(e.db).Create(context.Background(), &model.Conversation{
		Type: constant.ConversationTypeDirect, CreatedBy: createdBy, CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	return conv
}

func (e historyEnv) member(t *testing.T, conv id.Conversation, user id.User, now timer.Millis) model.Member {
	t.Helper()
	member, err := repository.NewMember(e.db).Create(context.Background(), &model.Member{
		ConversationID: conv, UserID: user, LastReadAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	return member
}

func (e historyEnv) message(t *testing.T, conv id.Conversation, sender id.User, now timer.Millis) model.Message {
	t.Helper()
	msg, err := repository.NewMessage(e.db).Create(context.Background(), &model.Message{
		ConversationID: conv, SenderID: sender, Kind: constant.MessageKindText,
		CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	return msg
}

package cache

import (
	"context"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	pkgcache "github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/cache"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/repository"
)

func TestGetActiveMembersOrdered(t *testing.T) {
	env := openEnv(t)
	now := timer.Millis(1_700_000_000_000)
	a := env.user(t, "a", now)
	b := env.user(t, "b", now)
	c := env.user(t, "c", now)
	d := env.user(t, "d", now)

	direct := env.direct(t, a.ID, now)
	env.member(t, direct.ID, b.ID, now)
	env.member(t, direct.ID, a.ID, now)
	got, err := env.cache.Get(context.Background(), direct.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != a.ID || got[1] != b.ID {
		t.Fatalf("direct = %v, want [%d %d]", got, a.ID, b.ID)
	}

	group := env.group(t, a.ID, now)
	active := env.member(t, group.ID, a.ID, now)
	left := env.member(t, group.ID, d.ID, now)
	env.groupRow(t, active.ID, now, nil)
	leftAt := now
	env.groupRow(t, left.ID, now, &leftAt)
	env.groupRow(t, env.member(t, group.ID, c.ID, now).ID, now, nil)

	got, err = env.cache.Get(context.Background(), group.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != a.ID || got[1] != c.ID {
		t.Fatalf("group = %v, want [%d %d]", got, a.ID, c.ID)
	}
}

func TestGetServesCacheUntilInvalidate(t *testing.T) {
	env := openEnv(t)
	now := timer.Millis(1_700_000_000_000)
	a := env.user(t, "a", now)
	b := env.user(t, "b", now)
	conv := env.direct(t, a.ID, now)
	env.member(t, conv.ID, a.ID, now)

	got, err := env.cache.Get(context.Background(), conv.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != a.ID {
		t.Fatalf("first = %v", got)
	}

	env.member(t, conv.ID, b.ID, now)
	got, err = env.cache.Get(context.Background(), conv.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != a.ID {
		t.Fatalf("stale = %v", got)
	}

	env.cache.Invalidate(conv.ID)
	got, err = env.cache.Get(context.Background(), conv.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != a.ID || got[1] != b.ID {
		t.Fatalf("after invalidate = %v", got)
	}
}

func TestGetReturnsClone(t *testing.T) {
	env := openEnv(t)
	now := timer.Millis(1_700_000_000_000)
	a := env.user(t, "a", now)
	conv := env.direct(t, a.ID, now)
	env.member(t, conv.ID, a.ID, now)

	got, err := env.cache.Get(context.Background(), conv.ID)
	if err != nil {
		t.Fatal(err)
	}
	got[0] = 0
	again, err := env.cache.Get(context.Background(), conv.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(again) != 1 || again[0] != a.ID {
		t.Fatalf("clone mutated cache: %v", again)
	}
}

func TestUnknownConversationNotStored(t *testing.T) {
	env := openEnv(t)
	now := timer.Millis(1_700_000_000_000)
	a := env.user(t, "a", now)

	got, err := env.cache.Get(context.Background(), id.Conversation(999999))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("unknown = %v", got)
	}

	conv := env.direct(t, a.ID, now)
	got, err = env.cache.Get(context.Background(), conv.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("empty = %v", got)
	}
	env.member(t, conv.ID, a.ID, now)
	got, err = env.cache.Get(context.Background(), conv.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != a.ID {
		t.Fatalf("after add = %v", got)
	}
}

func TestRepositoryErrorNotCached(t *testing.T) {
	env := openEnv(t)
	now := timer.Millis(1_700_000_000_000)
	a := env.user(t, "a", now)
	conv := env.direct(t, a.ID, now)
	env.member(t, conv.ID, a.ID, now)

	if err := env.db.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := env.cache.Get(context.Background(), conv.ID); err == nil {
		t.Fatal("expected repository error")
	}

	env.reopen(t)
	got, err := env.cache.Get(context.Background(), conv.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != a.ID {
		t.Fatalf("after reopen = %v", got)
	}
}

func TestConcurrentGetAndInvalidate(t *testing.T) {
	env := openEnv(t)
	now := timer.Millis(1_700_000_000_000)
	a := env.user(t, "a", now)
	conv := env.direct(t, a.ID, now)
	env.member(t, conv.ID, a.ID, now)

	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			_, _ = env.cache.Get(context.Background(), conv.ID)
		}()
		go func() {
			defer wg.Done()
			env.cache.Invalidate(conv.ID)
		}()
	}
	wg.Wait()
}

type env struct {
	path  string
	db    *database.DB
	cache *Members
}

func openEnv(t *testing.T) *env {
	t.Helper()
	e := &env{path: filepath.Join(t.TempDir(), "members.db")}
	e.reopen(t)
	mig, err := database.NewMigrator(e.db, filepath.Join("..", "..", "..", "migration"))
	if err != nil {
		t.Fatal(err)
	}
	if err := mig.Up(context.Background(), 0); err != nil {
		t.Fatal(err)
	}
	return e
}

func (e *env) reopen(t *testing.T) {
	t.Helper()
	db, _, err := database.New(context.Background(), database.Config{
		Path: e.path, MaxOpenConns: 1, MaxIdleConns: 1,
		BusyTimeout: time.Second, SlowThreshold: 200 * time.Millisecond, LogLevel: database.LogWarn,
	}, logger.Nop())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	e.db = db
	if e.cache == nil {
		e.cache = NewMembers(repository.NewMember(db), pkgcache.Config{MaxSize: 100, TTL: time.Hour})
	} else {
		e.cache.repo = repository.NewMember(db)
	}
}

func (e *env) user(t *testing.T, name string, now timer.Millis) model.User {
	t.Helper()
	user, err := repository.NewUser(e.db).Create(context.Background(), &model.User{
		Username: name, Email: name + "@example.com", PasswordHash: "hash", DisplayName: name,
		CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	return user
}

func (e *env) direct(t *testing.T, createdBy id.User, now timer.Millis) model.Conversation {
	t.Helper()
	conv, err := repository.NewConversation(e.db).Create(context.Background(), &model.Conversation{
		Type: constant.ConversationTypeDirect, CreatedBy: createdBy, CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	return conv
}

func (e *env) group(t *testing.T, createdBy id.User, now timer.Millis) model.Conversation {
	t.Helper()
	conv, err := repository.NewConversation(e.db).Create(context.Background(), &model.Conversation{
		Type: constant.ConversationTypeGroup, CreatedBy: createdBy, CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repository.NewConversationGroup(e.db).Create(context.Background(), &model.ConversationGroup{
		ConversationID: conv.ID, Name: "g", IsHistoryVisible: true,
	}); err != nil {
		t.Fatal(err)
	}
	return conv
}

func (e *env) member(t *testing.T, conv id.Conversation, user id.User, now timer.Millis) model.Member {
	t.Helper()
	member, err := repository.NewMember(e.db).Create(context.Background(), &model.Member{
		ConversationID: conv, UserID: user, LastReadAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	return member
}

func (e *env) groupRow(t *testing.T, memberID id.Member, now timer.Millis, leftAt *timer.Millis) {
	t.Helper()
	row := model.MemberGroup{
		MemberID: memberID, Role: constant.MemberRoleMember,
		NotificationLevel: constant.NotificationLevelAll, JoinedAt: now,
	}
	if leftAt != nil {
		reason := constant.LeftReasonLeft
		row.LeftAt = leftAt
		row.LeftReason = &reason
	}
	if _, err := repository.NewMemberGroup(e.db).Create(context.Background(), &row); err != nil {
		t.Fatal(err)
	}
}

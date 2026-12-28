//nolint:all // test file
package cache

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/repository"
)

func TestRevokedAddHasPrune(t *testing.T) {
	revoked := NewRevoked()
	revoked.Add([]id.Session{1, 2}, 100)
	if !revoked.Has(1) || !revoked.Has(2) || revoked.Has(3) {
		t.Fatal("add/has mismatch")
	}
	revoked.Prune(100)
	if !revoked.Has(1) || !revoked.Has(2) {
		t.Fatal("prune dropped entries at the cutoff")
	}
	revoked.Prune(101)
	if revoked.Has(1) || revoked.Has(2) {
		t.Fatal("prune kept entries before the cutoff")
	}
}

func TestRevokedRebuildFromListRevokedSince(t *testing.T) {
	ctx := context.Background()
	db, _, err := database.New(ctx, database.Config{
		Path: ":memory:", MaxOpenConns: 1, MaxIdleConns: 1,
		BusyTimeout: time.Second, SlowThreshold: 200 * time.Millisecond, LogLevel: database.LogWarn,
	}, logger.Nop())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	mig, err := database.NewMigrator(db, filepath.Join("..", "..", "..", "migration"))
	if err != nil {
		t.Fatal(err)
	}
	if err := mig.Up(ctx, 0); err != nil {
		t.Fatal(err)
	}

	now := timer.Millis(1_700_000_000_000)
	user, err := repository.NewUser(db).Create(ctx, &model.User{
		Username: "ali", Email: "ali@example.com", PasswordHash: "hash", DisplayName: "Ali",
		CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	sessions := repository.NewUserSession(db)
	old, err := sessions.Create(ctx, &model.UserSession{
		UserID: user.ID, InstallationKey: "phone-1", RefreshHash: "old-hash",
		CreatedAt: now, LastSeenAt: now, ExpiresAt: now + 10,
	})
	if err != nil {
		t.Fatal(err)
	}
	recent, err := sessions.Create(ctx, &model.UserSession{
		UserID: user.ID, InstallationKey: "laptop-1", RefreshHash: "recent-hash",
		CreatedAt: now, LastSeenAt: now, ExpiresAt: now + 10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sessions.Revoke(ctx, user.ID, old.ID, now+1); err != nil {
		t.Fatal(err)
	}
	if _, err := sessions.Revoke(ctx, user.ID, recent.ID, now+10); err != nil {
		t.Fatal(err)
	}

	rows, err := sessions.ListRevokedSince(ctx, now+10)
	if err != nil {
		t.Fatal(err)
	}
	revoked := NewRevoked()
	revoked.Rebuild(rows)
	if revoked.Has(old.ID) {
		t.Fatal("rebuild included a session revoked before since")
	}
	if !revoked.Has(recent.ID) {
		t.Fatal("rebuild missed a session revoked at since")
	}
}

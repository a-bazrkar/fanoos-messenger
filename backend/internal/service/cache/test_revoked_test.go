//nolint:all // test file
package cache

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/repository"
)

func TestRevokedAddHas(t *testing.T) {
	now := timer.Millis(1_700_000_000_000)
	revoked := NewRevoked(time.Minute, func() timer.Millis { return now })
	revoked.Add([]id.Session{1, 2}, now)
	if !revoked.Has(1) || !revoked.Has(2) || revoked.Has(3) {
		t.Fatal("add/has mismatch")
	}
}

func TestRevokedExpiresAfterAccessTTLAndSlack(t *testing.T) {
	clock := timer.New()
	revoked := NewRevoked(20*time.Millisecond, clock.Now)
	revoked.Add([]id.Session{1}, clock.Now())
	if !revoked.Has(1) {
		t.Fatal("missing after add")
	}
	deadline := time.Now().Add(constant.RevokedSlack + 20*time.Millisecond + 2*time.Second)
	for time.Now().Before(deadline) {
		if !revoked.Has(1) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("entry did not expire")
}

func TestRevokedRebuildSkipsNonPositiveTTL(t *testing.T) {
	now := timer.Millis(1_700_000_000_000)
	old := now.Add(-(time.Minute + constant.RevokedSlack + time.Millisecond))
	revoked := NewRevoked(time.Minute, func() timer.Millis { return now })
	revoked.Rebuild([]model.UserSession{
		{ID: 1, RevokedAt: &old},
		{ID: 2, RevokedAt: &now},
	})
	if revoked.Has(1) {
		t.Fatal("rebuild stored a row whose remaining ttl was <= 0")
	}
	if !revoked.Has(2) {
		t.Fatal("rebuild missed a live row")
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

	now := timer.New().Now()
	user, err := repository.NewUser(db).Create(ctx, &model.User{
		Username: "ali", Email: "ali@example.com", PasswordHash: "hash", DisplayName: "Ali",
		CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	sessions := repository.NewUserSession(db)
	old, err := sessions.Create(ctx, &model.UserSession{
		UserID: user.ID, SessionKey: "phone-1",
		CreatedAt: now, LastSeenAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repository.NewUserSessionToken(db).Create(ctx, &model.UserSessionToken{
		SessionID: old.ID, RefreshTokenHash: "old-hash", CreatedAt: now, ExpiresAt: now + 10,
	}); err != nil {
		t.Fatal(err)
	}
	recent, err := sessions.Create(ctx, &model.UserSession{
		UserID: user.ID, SessionKey: "laptop-1",
		CreatedAt: now, LastSeenAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repository.NewUserSessionToken(db).Create(ctx, &model.UserSessionToken{
		SessionID: recent.ID, RefreshTokenHash: "recent-hash", CreatedAt: now, ExpiresAt: now + 10,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := sessions.Revoke(ctx, user.ID, old.ID, now-1); err != nil {
		t.Fatal(err)
	}
	if _, err := sessions.Revoke(ctx, user.ID, recent.ID, now); err != nil {
		t.Fatal(err)
	}

	rows, err := sessions.ListRevokedSince(ctx, now)
	if err != nil {
		t.Fatal(err)
	}
	revoked := NewRevoked(time.Minute, func() timer.Millis { return now })
	revoked.Rebuild(rows)
	if revoked.Has(old.ID) {
		t.Fatal("rebuild included a session revoked before since")
	}
	if !revoked.Has(recent.ID) {
		t.Fatal("rebuild missed a session revoked at since")
	}
}

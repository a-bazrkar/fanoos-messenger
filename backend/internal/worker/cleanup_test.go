//nolint:all // test file
package worker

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

func TestCleanupDeletesOnlyOldRows(t *testing.T) {
	ctx := context.Background()
	db := openCleanupDB(t)
	clock := timer.New()
	now := clock.Now()
	retention := 720 * time.Hour
	old := now.Add(-(retention + time.Hour))
	recent := now.Add(-time.Hour)

	user, err := repository.NewUser(db).Create(ctx, &model.User{
		Username: "ali", Email: "ali@example.com", PasswordHash: "hash", DisplayName: "Ali",
		CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}

	sessions := repository.NewUserSession(db)
	logs := repository.NewUserSessionLog(db)

	oldRevoked := insertSession(t, ctx, sessions, user.ID, "old-revoked", now, now.Add(time.Hour), &old)
	recentRevoked := insertSession(t, ctx, sessions, user.ID, "recent-revoked", now, now.Add(time.Hour), &recent)
	oldExpired := insertSession(t, ctx, sessions, user.ID, "old-expired", old, old, nil)
	live := insertSession(t, ctx, sessions, user.ID, "live", now, now.Add(time.Hour), nil)

	oldLog := insertLog(t, ctx, logs, oldRevoked.ID, user.ID, old)
	recentLog := insertLog(t, ctx, logs, recentRevoked.ID, user.ID, recent)

	cleanup := NewCleanup(sessions, logs, clock, retention, time.Hour, logger.Nop())
	if err := cleanup.RunOnce(ctx); err != nil {
		t.Fatal(err)
	}

	assertSessionGone(t, ctx, sessions, oldRevoked.ID)
	assertSessionGone(t, ctx, sessions, oldExpired.ID)
	assertSessionKept(t, ctx, sessions, recentRevoked.ID)
	assertSessionKept(t, ctx, sessions, live.ID)

	var remaining []model.UserSessionLog
	if err := db.GORM(ctx).Find(&remaining).Error; err != nil {
		t.Fatal(err)
	}
	if len(remaining) != 1 || remaining[0].ID != recentLog.ID {
		t.Fatalf("logs = %+v, want only %d", remaining, recentLog.ID)
	}
	_ = oldLog
}

func openCleanupDB(t *testing.T) *database.DB {
	t.Helper()
	ctx := context.Background()
	db, _, err := database.New(ctx, database.Config{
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
	return db
}

func insertSession(t *testing.T, ctx context.Context, sessions *repository.UserSession, userID id.User, key string, created, expires timer.Millis, revoked *timer.Millis) model.UserSession {
	t.Helper()
	row, err := sessions.Create(ctx, &model.UserSession{
		UserID: userID, InstallationKey: key, RefreshHash: key + "-hash",
		CreatedAt: created, LastSeenAt: created, ExpiresAt: expires, RevokedAt: revoked,
	})
	if err != nil {
		t.Fatal(err)
	}
	return row
}

func insertLog(t *testing.T, ctx context.Context, logs *repository.UserSessionLog, sessionID id.Session, userID id.User, at timer.Millis) model.UserSessionLog {
	t.Helper()
	row, err := logs.Create(ctx, &model.UserSessionLog{
		SessionID: sessionID, UserID: userID, Kind: constant.SessionLogKindLogin, CreatedAt: at,
	})
	if err != nil {
		t.Fatal(err)
	}
	return row
}

func assertSessionGone(t *testing.T, ctx context.Context, sessions *repository.UserSession, sessionID id.Session) {
	t.Helper()
	if _, err := sessions.GetByID(ctx, sessionID); err == nil {
		t.Fatalf("session %d still present", sessionID)
	}
}

func assertSessionKept(t *testing.T, ctx context.Context, sessions *repository.UserSession, sessionID id.Session) {
	t.Helper()
	if _, err := sessions.GetByID(ctx, sessionID); err != nil {
		t.Fatalf("session %d missing: %v", sessionID, err)
	}
}

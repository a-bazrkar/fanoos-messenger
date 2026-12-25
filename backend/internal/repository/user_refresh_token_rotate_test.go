//nolint:all // test file
package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
)

func TestRefreshTokenRotateCreatesNewRow(t *testing.T) {
	ctx := context.Background()
	db := openScopeDB(t)
	now := timer.Millis(1_700_000_000_000)

	user := createScopeUser(t, ctx, db, "ali", "ali@example.com", now)
	session, err := NewUserSession(db).Create(ctx, &model.UserSession{
		UserID: user.ID, InstallationKey: "phone-1", CreatedAt: now, LastSeenAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	tokens := NewUserRefreshToken(db)
	row, err := tokens.Create(ctx, &model.UserRefreshToken{
		UserID: user.ID, SessionID: session.ID, TokenHash: "hash-1", CreatedAt: now, ExpiresAt: now + 10,
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := tokens.Rotate(ctx, row.ID, "hash-1", now); err != nil {
		t.Fatal(err)
	}
	next, err := tokens.Create(ctx, &model.UserRefreshToken{
		UserID: user.ID, SessionID: session.ID, TokenHash: "hash-2", CreatedAt: now, ExpiresAt: now + 20,
	})
	if err != nil {
		t.Fatal(err)
	}
	if next.ID == row.ID {
		t.Fatal("rotate reused the same token row")
	}

	rotated, err := tokens.GetByHashWithRotate(ctx, "hash-1")
	if err != nil || rotated.ID != row.ID || rotated.RotatedAt == nil {
		t.Fatalf("rotated = %+v, %v", rotated, err)
	}
	if _, err := tokens.GetByHash(ctx, "hash-1", now); !errors.Is(err, errcore.New(ctx, errs.RefreshTokenNotFoundKey)) {
		t.Fatalf("old hash still live = %v", err)
	}
	live, err := tokens.GetByHash(ctx, "hash-2", now)
	if err != nil || live.ID != next.ID {
		t.Fatalf("live = %+v, %v", live, err)
	}
	if err := tokens.Rotate(ctx, row.ID, "hash-1", now); !errors.Is(err, errcore.New(ctx, errs.AuthInvalidTokenKey)) {
		t.Fatalf("stale rotate = %v", err)
	}
}

func TestRefreshTokenLiveBySession(t *testing.T) {
	ctx := context.Background()
	db := openScopeDB(t)
	now := timer.Millis(1_700_000_000_000)

	user := createScopeUser(t, ctx, db, "ali", "ali@example.com", now)
	phone, err := NewUserSession(db).Create(ctx, &model.UserSession{
		UserID: user.ID, InstallationKey: "phone-1", CreatedAt: now, LastSeenAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	laptop, err := NewUserSession(db).Create(ctx, &model.UserSession{
		UserID: user.ID, InstallationKey: "laptop-1", CreatedAt: now, LastSeenAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}

	tokens := NewUserRefreshToken(db)
	first, err := tokens.Create(ctx, &model.UserRefreshToken{
		UserID: user.ID, SessionID: phone.ID, TokenHash: "phone-a", CreatedAt: now, ExpiresAt: now + 10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tokens.Create(ctx, &model.UserRefreshToken{
		UserID: user.ID, SessionID: phone.ID, TokenHash: "phone-b", CreatedAt: now, ExpiresAt: now + 10,
	}); err == nil {
		t.Fatal("second live token for one session was accepted")
	}
	if _, err := tokens.Create(ctx, &model.UserRefreshToken{
		UserID: user.ID, SessionID: laptop.ID, TokenHash: "laptop-a", CreatedAt: now, ExpiresAt: now + 10,
	}); err != nil {
		t.Fatal(err)
	}

	live, err := tokens.GetActiveBySession(ctx, phone.ID, now)
	if err != nil || live.ID != first.ID {
		t.Fatalf("live by session = %+v, %v", live, err)
	}
	listed, err := tokens.ListActiveBySession(ctx, phone.ID, now)
	if err != nil || len(listed) != 1 || listed[0].ID != first.ID {
		t.Fatalf("list by session = %+v, %v", listed, err)
	}

	rows, err := tokens.CountActiveByUser(ctx, user.ID, now)
	if err != nil || rows != 2 {
		t.Fatalf("token rows = %d, %v", rows, err)
	}
	sessions, err := NewUserSession(db).CountActiveByUser(ctx, user.ID)
	if err != nil || sessions != 2 {
		t.Fatalf("session count = %d, %v", sessions, err)
	}
}

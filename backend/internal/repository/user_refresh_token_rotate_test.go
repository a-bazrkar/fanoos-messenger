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

func TestRefreshTokenRotateAndPreviousHash(t *testing.T) {
	ctx := context.Background()
	db := openScopeDB(t)
	now := timer.Millis(1_700_000_000_000)

	user := createScopeUser(t, ctx, db, "ali", "ali@example.com", now)
	device, err := NewUserDevice(db).Create(ctx, &model.UserDevice{
		UserID: user.ID, DeviceKey: "phone-1", CreatedAt: now, LastSeenAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	tokens := NewUserRefreshToken(db)
	row, err := tokens.Create(ctx, &model.UserRefreshToken{
		UserID: user.ID, DeviceID: device.ID, TokenHash: "hash-1", CreatedAt: now, ExpiresAt: now + 10,
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := tokens.Rotate(ctx, row.ID, "hash-1", "hash-2", now+20, now); err != nil {
		t.Fatal(err)
	}
	rotated, err := tokens.GetByHash(ctx, "hash-2", now)
	if err != nil || rotated.ID != row.ID || rotated.PreviousTokenHash == nil || *rotated.PreviousTokenHash != "hash-1" {
		t.Fatalf("rotated = %+v, %v", rotated, err)
	}
	if _, err := tokens.GetByHash(ctx, "hash-1", now); !errors.Is(err, errcore.New(ctx, errs.RefreshTokenNotFoundKey)) {
		t.Fatalf("old hash still live = %v", err)
	}
	previous, err := tokens.GetByPreviousHash(ctx, "hash-1")
	if err != nil || previous.ID != row.ID {
		t.Fatalf("previous hash = %+v, %v", previous, err)
	}
	if err := tokens.Rotate(ctx, row.ID, "hash-1", "hash-3", now+30, now); !errors.Is(err, errcore.New(ctx, errs.AuthInvalidTokenKey)) {
		t.Fatalf("stale rotate = %v", err)
	}
	if err := tokens.Rotate(ctx, row.ID, "missing", "hash-3", now+30, now); !errors.Is(err, errcore.New(ctx, errs.AuthInvalidTokenKey)) {
		t.Fatalf("wrong old hash = %v", err)
	}

	if err := tokens.Revoke(ctx, row.ID, now+1); err != nil {
		t.Fatal(err)
	}
	if err := tokens.Rotate(ctx, row.ID, "hash-2", "hash-4", now+40, now); !errors.Is(err, errcore.New(ctx, errs.AuthInvalidTokenKey)) {
		t.Fatalf("rotate revoked = %v", err)
	}
	revokedPrevious, err := tokens.GetByPreviousHash(ctx, "hash-1")
	if err != nil || revokedPrevious.RevokedAt == nil {
		t.Fatalf("previous hash after revoke = %+v, %v", revokedPrevious, err)
	}
}

func TestRefreshTokenLiveByDeviceAndDistinctCount(t *testing.T) {
	ctx := context.Background()
	db := openScopeDB(t)
	now := timer.Millis(1_700_000_000_000)

	user := createScopeUser(t, ctx, db, "ali", "ali@example.com", now)
	phone, err := NewUserDevice(db).Create(ctx, &model.UserDevice{
		UserID: user.ID, DeviceKey: "phone-1", CreatedAt: now, LastSeenAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	laptop, err := NewUserDevice(db).Create(ctx, &model.UserDevice{
		UserID: user.ID, DeviceKey: "laptop-1", CreatedAt: now, LastSeenAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}

	tokens := NewUserRefreshToken(db)
	first, err := tokens.Create(ctx, &model.UserRefreshToken{
		UserID: user.ID, DeviceID: phone.ID, TokenHash: "phone-a", CreatedAt: now, ExpiresAt: now + 10,
	})
	if err != nil {
		t.Fatal(err)
	}
	second, err := tokens.Create(ctx, &model.UserRefreshToken{
		UserID: user.ID, DeviceID: phone.ID, TokenHash: "phone-b", CreatedAt: now, ExpiresAt: now + 10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tokens.Create(ctx, &model.UserRefreshToken{
		UserID: user.ID, DeviceID: laptop.ID, TokenHash: "laptop-a", CreatedAt: now, ExpiresAt: now + 10,
	}); err != nil {
		t.Fatal(err)
	}

	live, err := tokens.GetActiveByDevice(ctx, phone.ID, now)
	if err != nil || live.ID != second.ID {
		t.Fatalf("live by device = %+v, %v", live, err)
	}
	listed, err := tokens.ListActiveByDevice(ctx, phone.ID, now)
	if err != nil || len(listed) != 2 || listed[0].ID != second.ID || listed[1].ID != first.ID {
		t.Fatalf("list by device = %+v, %v", listed, err)
	}

	rows, err := tokens.CountActiveByUser(ctx, user.ID, now)
	if err != nil || rows != 3 {
		t.Fatalf("token rows = %d, %v", rows, err)
	}
	devices, err := tokens.CountActiveDevicesByUser(ctx, user.ID, now)
	if err != nil || devices != 2 {
		t.Fatalf("device count = %d, %v", devices, err)
	}
}

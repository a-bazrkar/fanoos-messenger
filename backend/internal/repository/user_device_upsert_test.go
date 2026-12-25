//nolint:all // test file
package repository

import (
	"context"
	"testing"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
)

func TestUserDeviceUpsertKeepsStoredNameWhenNil(t *testing.T) {
	ctx := context.Background()
	db := openScopeDB(t)
	now := timer.Millis(1_700_000_000_000)
	later := now + 10

	user := createScopeUser(t, ctx, db, "ali", "ali@example.com", now)
	devices := NewUserDevice(db)

	name := "Pixel"
	ua := "test"
	device, err := devices.Upsert(ctx, &model.UserDevice{
		UserID: user.ID, DeviceKey: "phone-1", Name: &name, UserAgent: &ua, CreatedAt: now, LastSeenAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	if device.ID == 0 {
		t.Fatal("inserted device id was not returned")
	}
	firstID := device.ID

	renamed := "Pixel 8"
	ua2 := "test-2"
	device, err = devices.Upsert(ctx, &model.UserDevice{
		UserID: user.ID, DeviceKey: "phone-1", Name: &renamed, UserAgent: &ua2, CreatedAt: later, LastSeenAt: later,
	})
	if err != nil {
		t.Fatal(err)
	}
	if device.ID != firstID {
		t.Fatalf("upsert id = %d, want %d", device.ID, firstID)
	}
	if device.CreatedAt != now {
		t.Fatalf("created_at = %d, want %d", device.CreatedAt, now)
	}
	if device.Name == nil || *device.Name != "Pixel 8" {
		t.Fatalf("renamed device = %+v", device)
	}

	ua3 := "test-3"
	device, err = devices.Upsert(ctx, &model.UserDevice{
		UserID: user.ID, DeviceKey: "phone-1", UserAgent: &ua3, CreatedAt: later + 10, LastSeenAt: later + 10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if device.ID != firstID {
		t.Fatalf("nil-name upsert id = %d, want %d", device.ID, firstID)
	}
	if device.Name == nil || *device.Name != "Pixel 8" {
		t.Fatalf("nil name overwrote stored name: %+v", device)
	}
	if device.UserAgent == nil || *device.UserAgent != "test-3" {
		t.Fatalf("user agent = %+v", device.UserAgent)
	}
	if device.LastSeenAt != later+10 {
		t.Fatalf("last_seen_at = %d", device.LastSeenAt)
	}

	stored, err := devices.GetByDeviceKey(ctx, user.ID, "phone-1")
	if err != nil {
		t.Fatal(err)
	}
	if stored.ID != firstID || stored.Name == nil || *stored.Name != "Pixel 8" {
		t.Fatalf("stored device = %+v", stored)
	}
}

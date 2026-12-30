//nolint:all // test file
package repository

import (
	"context"
	"slices"
	"testing"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/helper"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
)

func TestSessionRevokeReturnsIDs(t *testing.T) {
	ctx := context.Background()
	db := openScopeDB(t)
	now := timer.Millis(1_700_000_000_000)
	user := createScopeUser(t, ctx, db, "ali", "ali@example.com", now)
	sessions := NewUserSession(db)

	phone := createScopeSession(t, ctx, sessions, user.ID, "phone-1", now)
	ids, err := sessions.Revoke(ctx, user.ID, phone.ID, now+1)
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 1 || ids[0] != phone.ID {
		t.Fatalf("revoke ids = %v", ids)
	}
	ids, err = sessions.Revoke(ctx, user.ID, phone.ID, now+2)
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 0 {
		t.Fatalf("second revoke ids = %v", ids)
	}
}

func TestRevokeAllAndOthersReturnEveryID(t *testing.T) {
	ctx := context.Background()
	db := openScopeDB(t)
	now := timer.Millis(1_700_000_000_000)
	user := createScopeUser(t, ctx, db, "ali", "ali@example.com", now)
	sessions := NewUserSession(db)

	phone := createScopeSession(t, ctx, sessions, user.ID, "phone-1", now)
	laptop := createScopeSession(t, ctx, sessions, user.ID, "laptop-1", now)
	tablet := createScopeSession(t, ctx, sessions, user.ID, "tablet-1", now)
	watch := createScopeSession(t, ctx, sessions, user.ID, "watch-1", now)

	others, err := sessions.RevokeOthersByUser(ctx, user.ID, phone.ID, now+1)
	if err != nil {
		t.Fatal(err)
	}
	assertSessionIDs(t, others, laptop.ID, tablet.ID, watch.ID)

	live, err := sessions.ListActiveByUser(ctx, user.ID, now+1)
	if err != nil {
		t.Fatal(err)
	}
	if len(live) != 1 || live[0].ID != phone.ID {
		t.Fatalf("kept sessions = %+v", live)
	}

	all, err := sessions.RevokeAllByUser(ctx, user.ID, now+2)
	if err != nil {
		t.Fatal(err)
	}
	assertSessionIDs(t, all, phone.ID)
}

func TestRevokeAllByUserReturnsThreeOrMoreIDs(t *testing.T) {
	ctx := context.Background()
	db := openScopeDB(t)
	now := timer.Millis(1_700_000_000_000)
	user := createScopeUser(t, ctx, db, "ali", "ali@example.com", now)
	sessions := NewUserSession(db)

	phone := createScopeSession(t, ctx, sessions, user.ID, "phone-1", now)
	laptop := createScopeSession(t, ctx, sessions, user.ID, "laptop-1", now)
	tablet := createScopeSession(t, ctx, sessions, user.ID, "tablet-1", now)

	ids, err := sessions.RevokeAllByUser(ctx, user.ID, now+1)
	if err != nil {
		t.Fatal(err)
	}
	assertSessionIDs(t, ids, phone.ID, laptop.ID, tablet.ID)
}

func TestListRevokedSince(t *testing.T) {
	ctx := context.Background()
	db := openScopeDB(t)
	now := timer.Millis(1_700_000_000_000)
	user := createScopeUser(t, ctx, db, "ali", "ali@example.com", now)
	sessions := NewUserSession(db)

	old := createScopeSession(t, ctx, sessions, user.ID, "phone-1", now)
	recent := createScopeSession(t, ctx, sessions, user.ID, "laptop-1", now)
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
	if len(rows) != 1 || rows[0].ID != recent.ID || rows[0].RevokedAt == nil || *rows[0].RevokedAt != now+10 {
		t.Fatalf("revoked since = %+v", rows)
	}
}

func TestSessionUpdateKeepsEmptyNameAndUserAgent(t *testing.T) {
	ctx := context.Background()
	db := openScopeDB(t)
	now := timer.Millis(1_700_000_000_000)
	user := createScopeUser(t, ctx, db, "ali", "ali@example.com", now)
	sessions := NewUserSession(db)

	created, err := sessions.Create(ctx, &model.UserSession{
		UserID: user.ID, SessionKey: "phone-1",
		Name: helper.OptionalString("Pixel"), UserAgent: helper.OptionalString("test-agent"),
		CreatedAt: now, LastSeenAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	tokens := NewUserSessionToken(db)
	if _, err := tokens.Create(ctx, &model.UserSessionToken{
		SessionID: created.ID, RefreshTokenHash: "hash-1", CreatedAt: now, ExpiresAt: now + 3_600_000,
	}); err != nil {
		t.Fatal(err)
	}
	if err := tokens.Rotate(ctx, domain.SessionTokenRotation{
		SessionID: created.ID, OldHash: "hash-1", NewHash: "hash-2",
		ExpiresAt: now + 3_600_000, RotatedAt: now + 5,
	}); err != nil {
		t.Fatal(err)
	}
	if err := sessions.Touch(ctx, domain.SessionActivity{
		SessionID: created.ID, LastSeenAt: now + 5,
	}); err != nil {
		t.Fatal(err)
	}
	got, err := sessions.GetByID(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name == nil || *got.Name != "Pixel" {
		t.Fatalf("name = %v", got.Name)
	}
	if got.UserAgent == nil || *got.UserAgent != "test-agent" {
		t.Fatalf("user agent = %v", got.UserAgent)
	}
	if got.LastSeenAt != now+5 {
		t.Fatalf("rotated = %+v", got)
	}
	token, err := tokens.Get(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if token.RefreshTokenHash != "hash-2" {
		t.Fatalf("token = %+v", token)
	}
}

func createScopeSession(t *testing.T, ctx context.Context, sessions *UserSession, userID id.User, sessionKey string, now timer.Millis) model.UserSession {
	t.Helper()
	row, err := sessions.Create(ctx, &model.UserSession{
		UserID: userID, SessionKey: sessionKey,
		CreatedAt: now, LastSeenAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewUserSessionToken(sessions.db).Create(ctx, &model.UserSessionToken{
		SessionID: row.ID, RefreshTokenHash: sessionKey + "-hash",
		CreatedAt: now, ExpiresAt: now + 3_600_000,
	}); err != nil {
		t.Fatal(err)
	}
	return row
}

func assertSessionIDs(t *testing.T, got []id.Session, want ...id.Session) {
	t.Helper()
	got = slices.Clone(got)
	want = slices.Clone(want)
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("session ids = %v, want %v", got, want)
	}
}

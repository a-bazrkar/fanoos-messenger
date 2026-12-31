//nolint:all // test file
package service

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/input"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/geoip"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/token"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/repository"
)

type stubLocator struct {
	loc geoip.Location
}

func (s stubLocator) Lookup(string) (geoip.Location, bool) {
	return s.loc, true
}

func TestRefreshRotationWritesLogAndHash(t *testing.T) {
	ctx := context.Background()
	env := openAuthEnv(t)
	registered, err := env.svc.Register(ctx, input.Register{
		Username: "ali", Email: "ali@example.com", Password: "password1",
		DisplayName: "Ali", SessionKey: "phone-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	oldHash := token.HashRefresh(registered.RefreshToken)
	loginLogs := listLogs(t, env, registered.SessionID, constant.SessionLogEventLogin)
	if len(loginLogs) != 1 || loginLogs[0].TokenHash == nil || *loginLogs[0].TokenHash != oldHash {
		t.Fatalf("login logs = %+v", loginLogs)
	}
	refreshed, err := env.svc.Refresh(ctx, input.Refresh{RefreshToken: registered.RefreshToken})
	if err != nil {
		t.Fatal(err)
	}
	liveToken, err := repository.NewUserSessionToken(env.db).Get(ctx, registered.SessionID)
	if err != nil {
		t.Fatal(err)
	}
	if liveToken.RefreshTokenHash != token.HashRefresh(refreshed.RefreshToken) || liveToken.RefreshTokenHash == oldHash {
		t.Fatalf("refresh hash = %s", liveToken.RefreshTokenHash)
	}
	logs := listLogs(t, env, registered.SessionID, constant.SessionLogEventRotate)
	if len(logs) != 1 || logs[0].TokenHash == nil || *logs[0].TokenHash != oldHash {
		t.Fatalf("rotate logs = %+v", logs)
	}
	rotate, err := repository.NewUserSessionLog(env.db).GetRotateByHash(ctx, oldHash)
	if err != nil || rotate.Event != constant.SessionLogEventRotate || rotate.SessionID != registered.SessionID {
		t.Fatalf("rotate by hash = %+v, %v", rotate, err)
	}
}

func TestRefreshReplayDetectionOnAndOff(t *testing.T) {
	ctx := context.Background()
	env := openAuthEnvGrace(t, 0)
	registered, err := env.svc.Register(ctx, input.Register{
		Username: "ali", Email: "ali@example.com", Password: "password1",
		DisplayName: "Ali", SessionKey: "phone-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	refreshed, err := env.svc.Refresh(ctx, input.Refresh{RefreshToken: registered.RefreshToken})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.svc.Refresh(ctx, input.Refresh{RefreshToken: registered.RefreshToken}); !errors.Is(err, errcore.New(ctx, errs.AuthInvalidTokenKey)) {
		t.Fatalf("reuse = %v", err)
	}
	session, err := repository.NewUserSession(env.db).GetByID(ctx, registered.SessionID)
	if err != nil || session.RevokedAt == nil {
		t.Fatalf("detection on session = %+v, %v", session, err)
	}
	if logs := listLogs(t, env, registered.SessionID, constant.SessionLogEventRevoke); len(logs) != 1 {
		t.Fatalf("reuse revoke logs = %+v", logs)
	}
	if logs := listLogs(t, env, registered.SessionID, constant.SessionLogEventRevoke); logs[0].ReasonKey == nil || *logs[0].ReasonKey != constant.SessionLogReasonKeyRefreshTokenReuse {
		t.Fatalf("reuse reason = %+v", logs)
	}
	if logs := listLogs(t, env, registered.SessionID, constant.SessionLogEventRevoke); logs[0].TokenHash == nil || *logs[0].TokenHash != token.HashRefresh(refreshed.RefreshToken) {
		t.Fatalf("reuse revoke hash = %+v", logs)
	}

	off := openAuthEnvGrace(t, 0)
	off.svc.policy.ReuseDetection = false
	other, err := off.svc.Register(ctx, input.Register{
		Username: "bob", Email: "bob@example.com", Password: "password1",
		DisplayName: "Bob", SessionKey: "phone-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	live, err := off.svc.Refresh(ctx, input.Refresh{RefreshToken: other.RefreshToken})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := off.svc.Refresh(ctx, input.Refresh{RefreshToken: other.RefreshToken}); !errors.Is(err, errcore.New(ctx, errs.AuthInvalidTokenKey)) {
		t.Fatalf("reject = %v", err)
	}
	kept, err := repository.NewUserSession(off.db).GetByID(ctx, other.SessionID)
	if err != nil || kept.RevokedAt != nil {
		t.Fatalf("detection off session = %+v, %v", kept, err)
	}
	if _, err := off.svc.Refresh(ctx, input.Refresh{RefreshToken: live.RefreshToken}); err != nil {
		t.Fatalf("live token after reject = %v", err)
	}
}

func TestSessionLifetimeCap(t *testing.T) {
	ctx := context.Background()
	env := openAuthEnv(t)
	env.svc.policy.MaxLifetime = 30 * time.Minute
	registered, err := env.svc.Register(ctx, input.Register{
		Username: "ali", Email: "ali@example.com", Password: "password1",
		DisplayName: "Ali", SessionKey: "phone-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	session, err := repository.NewUserSession(env.db).GetByID(ctx, registered.SessionID)
	if err != nil {
		t.Fatal(err)
	}
	want := session.CreatedAt.Add(30 * time.Minute)
	liveToken, err := repository.NewUserSessionToken(env.db).Get(ctx, registered.SessionID)
	if err != nil {
		t.Fatal(err)
	}
	if liveToken.ExpiresAt != want {
		t.Fatalf("expires = %d, want %d", liveToken.ExpiresAt, want)
	}

	if err := env.db.GORM(ctx).Model(&model.UserSession{}).Where("id = ?", registered.SessionID).
		Update("created_at", env.svc.clock.Now().Add(-time.Hour)).Error; err != nil {
		t.Fatal(err)
	}
	if err := env.db.GORM(ctx).Model(&model.UserSessionToken{}).Where("session_id = ?", registered.SessionID).
		Update("expires_at", env.svc.clock.Now().Add(time.Hour)).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := env.svc.Refresh(ctx, input.Refresh{RefreshToken: registered.RefreshToken}); !errors.Is(err, errcore.New(ctx, errs.AuthInvalidTokenKey)) {
		t.Fatalf("refresh past lifetime = %v", err)
	}

	open := openAuthEnv(t)
	open.svc.policy.MaxLifetime = 0
	free, err := open.svc.Register(ctx, input.Register{
		Username: "bob", Email: "bob@example.com", Password: "password1",
		DisplayName: "Bob", SessionKey: "phone-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	row, err := repository.NewUserSession(open.db).GetByID(ctx, free.SessionID)
	if err != nil {
		t.Fatal(err)
	}
	tokenRow, err := repository.NewUserSessionToken(open.db).Get(ctx, free.SessionID)
	if err != nil {
		t.Fatal(err)
	}
	if tokenRow.ExpiresAt != row.CreatedAt.Add(time.Hour) {
		t.Fatalf("uncapped expires = %d", tokenRow.ExpiresAt)
	}
}

func TestExpiredSessionDoesNotCountAsActive(t *testing.T) {
	ctx := context.Background()
	env := openAuthEnv(t)
	env.svc.policy.MaxActive = 1
	registered, err := env.svc.Register(ctx, input.Register{
		Username: "ali", Email: "ali@example.com", Password: "password1",
		DisplayName: "Ali", SessionKey: "phone-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := env.db.GORM(ctx).Model(&model.UserSessionToken{}).Where("session_id = ?", registered.SessionID).
		Update("expires_at", env.svc.clock.Now().Add(-time.Second)).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := env.svc.Login(ctx, input.Login{
		Login: "ali", Password: "password1", SessionKey: "laptop-1",
	}); err != nil {
		t.Fatal(err)
	}
}

func TestLocationStoreFlags(t *testing.T) {
	ctx := context.Background()
	for i, tc := range []struct {
		ip, country, city bool
	}{
		{false, false, false}, {false, false, true}, {false, true, false}, {false, true, true},
		{true, false, false}, {true, false, true}, {true, true, false}, {true, true, true},
	} {
		env := openAuthEnv(t)
		env.svc.policy.StoreIP = tc.ip
		env.svc.policy.StoreCountry = tc.country
		env.svc.policy.StoreCity = tc.city
		env.svc.geoip = stubLocator{loc: geoip.Location{Country: "IR", City: "Tehran"}}
		registered, err := env.svc.Register(ctx, input.Register{
			Username: "ali" + strconv.Itoa(i), Email: "ali" + strconv.Itoa(i) + "@example.com", Password: "password1",
			DisplayName: "Ali", SessionKey: "phone-1", IP: "8.8.8.8",
		})
		if err != nil {
			t.Fatal(err)
		}
		session, err := repository.NewUserSession(env.db).GetByID(ctx, registered.SessionID)
		if err != nil {
			t.Fatal(err)
		}
		assertStored(t, session.IP, tc.ip, "8.8.8.8")
		assertStored(t, session.Country, tc.country, "IR")
		assertStored(t, session.City, tc.city, "Tehran")
		loginLogs := listLogs(t, env, registered.SessionID, constant.SessionLogEventLogin)
		if len(loginLogs) != 1 {
			t.Fatalf("login logs = %+v", loginLogs)
		}
		assertStored(t, loginLogs[0].IP, tc.ip, "8.8.8.8")
		assertStored(t, loginLogs[0].Country, tc.country, "IR")
		assertStored(t, loginLogs[0].City, tc.city, "Tehran")

		if _, err := env.svc.Refresh(ctx, input.Refresh{RefreshToken: registered.RefreshToken, IP: "8.8.8.8"}); err != nil {
			t.Fatal(err)
		}
		rotateLogs := listLogs(t, env, registered.SessionID, constant.SessionLogEventRotate)
		if len(rotateLogs) != 1 {
			t.Fatalf("rotate logs = %+v", rotateLogs)
		}
		assertStored(t, rotateLogs[0].IP, tc.ip, "8.8.8.8")
		assertStored(t, rotateLogs[0].Country, tc.country, "IR")
		assertStored(t, rotateLogs[0].City, tc.city, "Tehran")
	}
}

func TestRefreshKeepsStoredLocationWhenLookupUnknown(t *testing.T) {
	ctx := context.Background()
	env := openAuthEnv(t)
	env.svc.geoip = stubLocator{loc: geoip.Location{Country: "IR", City: "Tehran"}}
	registered, err := env.svc.Register(ctx, input.Register{
		Username: "ali", Email: "ali@example.com", Password: "password1",
		DisplayName: "Ali", SessionKey: "phone-1", IP: "8.8.8.8",
	})
	if err != nil {
		t.Fatal(err)
	}
	env.svc.geoip = stubLocator{loc: geoip.Location{}}
	if _, err := env.svc.Refresh(ctx, input.Refresh{RefreshToken: registered.RefreshToken, IP: "8.8.8.8"}); err != nil {
		t.Fatal(err)
	}
	session, err := repository.NewUserSession(env.db).GetByID(ctx, registered.SessionID)
	if err != nil {
		t.Fatal(err)
	}
	if session.Country == nil || *session.Country != "IR" {
		t.Fatalf("country = %v", session.Country)
	}
	if session.City == nil || *session.City != "Tehran" {
		t.Fatalf("city = %v", session.City)
	}
}

func TestLogoutRevokeLogsHaveNullLocation(t *testing.T) {
	ctx := context.Background()
	env := openAuthEnv(t)
	env.svc.geoip = stubLocator{loc: geoip.Location{Country: "IR", City: "Tehran"}}
	registered, err := env.svc.Register(ctx, input.Register{
		Username: "ali", Email: "ali@example.com", Password: "password1",
		DisplayName: "Ali", SessionKey: "phone-1", IP: "8.8.8.8",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := env.svc.Logout(ctx, input.Logout{UserID: registered.User.ID, SessionID: registered.SessionID}); err != nil {
		t.Fatal(err)
	}
	logs := listLogs(t, env, registered.SessionID, constant.SessionLogEventRevoke)
	if len(logs) != 1 || logs[0].IP != nil || logs[0].Country != nil || logs[0].City != nil {
		t.Fatalf("logout logs = %+v", logs)
	}
}

func TestUserAgentTruncatesOnRuneBoundary(t *testing.T) {
	ctx := context.Background()
	env := openAuthEnv(t)
	long := strings.Repeat("a", 511) + "€" + "tail"
	registered, err := env.svc.Register(ctx, input.Register{
		Username: "ali", Email: "ali@example.com", Password: "password1",
		DisplayName: "Ali", SessionKey: "phone-1", UserAgent: long,
	})
	if err != nil {
		t.Fatal(err)
	}
	session, err := repository.NewUserSession(env.db).GetByID(ctx, registered.SessionID)
	if err != nil {
		t.Fatal(err)
	}
	if session.UserAgent == nil || utf8.RuneCountInString(*session.UserAgent) != 512 || !utf8.ValidString(*session.UserAgent) {
		t.Fatalf("user agent = %v", session.UserAgent)
	}
	if strings.Contains(*session.UserAgent, "tail") {
		t.Fatal("user agent was not truncated")
	}
	logs := listLogs(t, env, registered.SessionID, constant.SessionLogEventLogin)
	if len(logs) != 1 || logs[0].UserAgent == nil || *logs[0].UserAgent != *session.UserAgent {
		t.Fatalf("login log agent = %+v", logs)
	}
}

func TestGraceRetryRejectsDeletedUserAndExpiredLifetime(t *testing.T) {
	ctx := context.Background()
	env := openAuthEnv(t)
	registered, err := env.svc.Register(ctx, input.Register{
		Username: "ali", Email: "ali@example.com", Password: "password1",
		DisplayName: "Ali", SessionKey: "phone-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.svc.Refresh(ctx, input.Refresh{RefreshToken: registered.RefreshToken}); err != nil {
		t.Fatal(err)
	}
	if err := repository.NewUser(env.db).SoftDelete(ctx, registered.User.ID, env.svc.clock.Now()); err != nil {
		t.Fatal(err)
	}
	if _, err := env.svc.Refresh(ctx, input.Refresh{RefreshToken: registered.RefreshToken}); !errors.Is(err, errcore.New(ctx, errs.AuthInvalidTokenKey)) {
		t.Fatalf("grace deleted user = %v", err)
	}

	life := openAuthEnv(t)
	life.svc.policy.MaxLifetime = time.Hour
	other, err := life.svc.Register(ctx, input.Register{
		Username: "bob", Email: "bob@example.com", Password: "password1",
		DisplayName: "Bob", SessionKey: "phone-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := life.svc.Refresh(ctx, input.Refresh{RefreshToken: other.RefreshToken}); err != nil {
		t.Fatal(err)
	}
	if err := life.db.GORM(ctx).Model(&model.UserSession{}).Where("id = ?", other.SessionID).
		Update("created_at", life.svc.clock.Now().Add(-2*time.Hour)).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := life.svc.Refresh(ctx, input.Refresh{RefreshToken: other.RefreshToken}); !errors.Is(err, errcore.New(ctx, errs.AuthInvalidTokenKey)) {
		t.Fatalf("grace lifetime = %v", err)
	}
}

func TestSessionLogsForLoginRotateRevoke(t *testing.T) {
	ctx := context.Background()
	env := openAuthEnv(t)
	registered, err := env.svc.Register(ctx, input.Register{
		Username: "ali", Email: "ali@example.com", Password: "password1",
		DisplayName: "Ali", SessionKey: "phone-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	issuedHash := token.HashRefresh(registered.RefreshToken)
	if logs := listLogs(t, env, registered.SessionID, constant.SessionLogEventLogin); len(logs) != 1 || logs[0].TokenHash == nil || *logs[0].TokenHash != issuedHash {
		t.Fatalf("login logs = %+v", logs)
	}
	refreshed, err := env.svc.Refresh(ctx, input.Refresh{RefreshToken: registered.RefreshToken})
	if err != nil {
		t.Fatal(err)
	}
	if logs := listLogs(t, env, registered.SessionID, constant.SessionLogEventRotate); len(logs) != 1 || logs[0].TokenHash == nil || *logs[0].TokenHash != issuedHash {
		t.Fatalf("rotate logs = %+v", logs)
	}
	if err := env.svc.Logout(ctx, input.Logout{UserID: registered.User.ID, SessionID: registered.SessionID}); err != nil {
		t.Fatal(err)
	}
	if logs := listLogs(t, env, registered.SessionID, constant.SessionLogEventRevoke); len(logs) != 1 {
		t.Fatalf("revoke logs = %+v", logs)
	}
	if logs := listLogs(t, env, registered.SessionID, constant.SessionLogEventRevoke); logs[0].ReasonKey == nil || *logs[0].ReasonKey != constant.SessionLogReasonKeyLogout {
		t.Fatalf("logout reason = %+v", logs)
	}
	if logs := listLogs(t, env, registered.SessionID, constant.SessionLogEventRevoke); logs[0].TokenHash == nil || *logs[0].TokenHash != token.HashRefresh(refreshed.RefreshToken) {
		t.Fatalf("revoke hash = %+v", logs)
	}
}

func TestSessionLoggingOffWritesNothing(t *testing.T) {
	ctx := context.Background()
	env := openAuthEnv(t)
	env.svc.policy.SessionLogging = false
	env.svc.policy.ReuseDetection = false
	registered, err := env.svc.Register(ctx, input.Register{
		Username: "ali", Email: "ali@example.com", Password: "password1",
		DisplayName: "Ali", SessionKey: "phone-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.svc.Refresh(ctx, input.Refresh{RefreshToken: registered.RefreshToken}); err != nil {
		t.Fatal(err)
	}
	if err := env.svc.Logout(ctx, input.Logout{UserID: registered.User.ID, SessionID: registered.SessionID}); err != nil {
		t.Fatal(err)
	}
	var count int64
	if err := env.db.GORM(ctx).Model(&model.UserSessionLog{}).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("logs = %d", count)
	}
}

func TestDoubleSubmitHitsGracePath(t *testing.T) {
	ctx := context.Background()
	env := openAuthEnv(t)
	registered, err := env.svc.Register(ctx, input.Register{
		Username: "ali", Email: "ali@example.com", Password: "password1",
		DisplayName: "Ali", SessionKey: "phone-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	first, err := env.svc.Refresh(ctx, input.Refresh{RefreshToken: registered.RefreshToken})
	if err != nil {
		t.Fatal(err)
	}
	second, err := env.svc.Refresh(ctx, input.Refresh{RefreshToken: registered.RefreshToken})
	if err != nil {
		t.Fatal(err)
	}
	if second.RefreshToken == first.RefreshToken || second.RefreshToken == registered.RefreshToken {
		t.Fatal("grace retry did not issue a new token")
	}
	logs := listLogs(t, env, registered.SessionID, constant.SessionLogEventRotate)
	if len(logs) != 2 {
		t.Fatalf("rotate logs = %d", len(logs))
	}
}

func listLogs(t *testing.T, env authEnv, sessionID id.Session, event constant.SessionLogEvent) []model.UserSessionLog {
	t.Helper()
	var logs []model.UserSessionLog
	if err := env.db.GORM(context.Background()).
		Where("session_id = ? AND event = ?", sessionID, event).
		Find(&logs).Error; err != nil {
		t.Fatal(err)
	}
	return logs
}

func assertStored(t *testing.T, got *string, store bool, want string) {
	t.Helper()
	if store {
		if got == nil || *got != want {
			t.Fatalf("stored = %v, want %s", got, want)
		}
		return
	}
	if got != nil {
		t.Fatalf("stored = %v, want nil", got)
	}
}

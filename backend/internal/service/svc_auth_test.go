//nolint:all // test file
package service

import (
	"context"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/input"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/event"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/hashid"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/token"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/repository"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/service/cache"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/transport/response"
)

type nopPublisher struct{}

func (nopPublisher) PublishEvent([]id.User, event.Event)                    {}
func (nopPublisher) PublishEventToSession(id.User, id.Session, event.Event) {}

type recordingAuthPub struct {
	mu       sync.Mutex
	sessions []publishedSession
}

type publishedSession struct {
	user    id.User
	session id.Session
	event   event.Event
}

func (p *recordingAuthPub) PublishEvent([]id.User, event.Event) {}

func (p *recordingAuthPub) PublishEventToSession(user id.User, session id.Session, e event.Event) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.sessions = append(p.sessions, publishedSession{user: user, session: session, event: e})
}

func (p *recordingAuthPub) snapshot() []publishedSession {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]publishedSession(nil), p.sessions...)
}

type recordingSessions struct {
	stubSessions
	mu           sync.Mutex
	userKicks    []id.User
	sessionKicks []sessionKick
}

type sessionKick struct {
	user    id.User
	session id.Session
}

func (s *recordingSessions) Disconnect(user id.User) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.userKicks = append(s.userKicks, user)
}

func (s *recordingSessions) DisconnectSession(user id.User, session id.Session) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessionKicks = append(s.sessionKicks, sessionKick{user: user, session: session})
}

func (s *recordingSessions) kickedSessions() []sessionKick {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]sessionKick(nil), s.sessionKicks...)
}

func (s *recordingSessions) kickedUsers() []id.User {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]id.User(nil), s.userKicks...)
}

func TestMain(m *testing.M) {
	if err := hashid.Init(hashid.Config{
		Salt:      "service-test-salt",
		MinLength: 10,
		Alphabet:  "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890",
	}); err != nil {
		panic(err)
	}
	errcore.MustRegisterCategories(errs.Categories()...)
	errcore.MustLoad(errs.Catalogs()...)
	os.Exit(m.Run())
}

func TestAuthRegisterLoginRefreshLogout(t *testing.T) {
	ctx := context.Background()
	env := openAuthEnv(t)

	registered, err := env.svc.Register(ctx, input.Register{
		Username: "ali", Email: "ali@example.com", Password: "password1",
		DisplayName: "Ali", InstallationKey: "phone-1", Name: "Pixel",
		UserAgent: "test",
	})
	if err != nil {
		t.Fatal(err)
	}
	if registered.AccessToken == "" || registered.RefreshToken == "" || registered.User.ID == 0 {
		t.Fatalf("register = %+v", registered)
	}

	if _, err := env.svc.Register(ctx, input.Register{
		Username: "ali", Email: "other@example.com", Password: "password1",
		DisplayName: "Ali", InstallationKey: "phone-2",
	}); !errors.Is(err, errcore.New(ctx, errs.UserAlreadyExistsKey)) {
		t.Fatalf("duplicate = %v", err)
	}

	if _, err := env.svc.Login(ctx, input.Login{
		Login: "ali", Password: "wrong-password", InstallationKey: "phone-1",
	}); !errors.Is(err, errcore.New(ctx, errs.UserInvalidCredentialsKey)) {
		t.Fatalf("bad password = %v", err)
	}

	loggedIn, err := env.svc.Login(ctx, input.Login{
		Login: "ali@example.com", Password: "password1", InstallationKey: "phone-1", Name: "Pixel",
	})
	if err != nil {
		t.Fatal(err)
	}
	if loggedIn.SessionID == registered.SessionID {
		t.Fatalf("same installation login reused session %d", loggedIn.SessionID)
	}
	if _, err := env.svc.Authenticate(ctx, input.Authenticate{AccessToken: registered.AccessToken}); !errors.Is(err, errcore.New(ctx, errs.AuthInvalidTokenKey)) {
		t.Fatalf("old session still live after re-login = %v", err)
	}

	identity, err := env.svc.Authenticate(ctx, input.Authenticate{AccessToken: loggedIn.AccessToken})
	if err != nil {
		t.Fatal(err)
	}
	if identity.UserID != loggedIn.User.ID || identity.SessionID != loggedIn.SessionID {
		t.Fatalf("identity = %+v", identity)
	}

	refreshed, err := env.svc.Refresh(ctx, input.Refresh{
		RefreshToken: loggedIn.RefreshToken,
	})
	if err != nil {
		t.Fatal(err)
	}
	if refreshed.RefreshToken == loggedIn.RefreshToken {
		t.Fatal("refresh token was not rotated")
	}
	if refreshed.SessionID != loggedIn.SessionID {
		t.Fatalf("refresh session = %d, want %d", refreshed.SessionID, loggedIn.SessionID)
	}
	if _, err := env.svc.Authenticate(ctx, input.Authenticate{AccessToken: loggedIn.AccessToken}); err != nil {
		t.Fatalf("old access after refresh = %v", err)
	}

	var tokenCount int64
	if err := env.db.GORM(ctx).Model(&model.UserRefreshToken{}).
		Where("session_id = ?", loggedIn.SessionID).
		Count(&tokenCount).Error; err != nil {
		t.Fatal(err)
	}
	if tokenCount != 2 {
		t.Fatalf("token rows after refresh = %d", tokenCount)
	}

	again, err := env.svc.Login(ctx, input.Login{
		Login: "ali", Password: "password1", InstallationKey: "laptop-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	identity, err = env.svc.Authenticate(ctx, input.Authenticate{AccessToken: again.AccessToken})
	if err != nil {
		t.Fatal(err)
	}
	sessions, err := env.svc.ListSessions(ctx, input.ListSessions{UserID: again.User.ID, SessionID: identity.SessionID})
	if err != nil {
		t.Fatal(err)
	}
	if len(sessions) == 0 {
		t.Fatal("expected sessions")
	}

	if err := env.svc.ChangePassword(ctx, input.ChangePassword{
		UserID: again.User.ID, SessionID: again.SessionID,
		CurrentPassword: "password1", NewPassword: "password2",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := env.svc.Login(ctx, input.Login{
		Login: "ali", Password: "password1", InstallationKey: "laptop-1",
	}); !errors.Is(err, errcore.New(ctx, errs.UserInvalidCredentialsKey)) {
		t.Fatalf("old password = %v", err)
	}

	if err := env.svc.Logout(ctx, input.Logout{UserID: again.User.ID, SessionID: again.SessionID}); err != nil {
		t.Fatal(err)
	}
	if _, err := env.svc.Authenticate(ctx, input.Authenticate{AccessToken: again.AccessToken}); !errors.Is(err, errcore.New(ctx, errs.AuthInvalidTokenKey)) {
		t.Fatalf("after logout = %v", err)
	}
}

func TestAuthSessionReloginAndName(t *testing.T) {
	ctx := context.Background()
	env := openAuthEnv(t)

	registered, err := env.svc.Register(ctx, input.Register{
		Username: "ali", Email: "ali@example.com", Password: "password1",
		DisplayName: "Ali", InstallationKey: "phone-1", Name: "Pixel",
	})
	if err != nil {
		t.Fatal(err)
	}

	loggedIn, err := env.svc.Login(ctx, input.Login{
		Login: "ali", Password: "password1", InstallationKey: "phone-1", Name: "Pixel 8",
	})
	if err != nil {
		t.Fatal(err)
	}

	var sessionCount int64
	if err := env.db.GORM(ctx).Model(&model.UserSession{}).
		Where("user_id = ? AND installation_key = ?", registered.User.ID, "phone-1").
		Count(&sessionCount).Error; err != nil {
		t.Fatal(err)
	}
	if sessionCount != 2 {
		t.Fatalf("session rows = %d", sessionCount)
	}
	session, err := repository.NewUserSession(env.db).GetActiveByInstallationKey(ctx, registered.User.ID, "phone-1")
	if err != nil {
		t.Fatal(err)
	}
	if session.ID != loggedIn.SessionID {
		t.Fatalf("active session = %d, want %d", session.ID, loggedIn.SessionID)
	}
	if session.Name == nil || *session.Name != "Pixel 8" {
		t.Fatalf("session name = %v", session.Name)
	}

	other, err := env.svc.Register(ctx, input.Register{
		Username: "bob", Email: "bob@example.com", Password: "password1",
		DisplayName: "Bob", InstallationKey: "phone-1", Name: "Bob Phone",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := env.db.GORM(ctx).Model(&model.UserSession{}).
		Where("installation_key = ?", "phone-1").
		Count(&sessionCount).Error; err != nil {
		t.Fatal(err)
	}
	if sessionCount != 3 {
		t.Fatalf("shared installation_key rows = %d", sessionCount)
	}
	if _, err := repository.NewUserSession(env.db).GetActiveByInstallationKey(ctx, other.User.ID, "phone-1"); err != nil {
		t.Fatal(err)
	}

	cols := tableColumns(t, env, "user_refresh_tokens")
	if _, ok := cols["revoked_at"]; ok {
		t.Fatal("revoked_at should be dropped")
	}
	if _, ok := cols["previous_token_hash"]; ok {
		t.Fatal("previous_token_hash should be dropped")
	}
	if _, ok := cols["rotated_at"]; !ok {
		t.Fatal("rotated_at is missing")
	}

	refreshed, err := env.svc.Refresh(ctx, input.Refresh{
		RefreshToken: loggedIn.RefreshToken, UserAgent: "test-refresh",
	})
	if err != nil {
		t.Fatal(err)
	}
	if refreshed.RefreshToken == loggedIn.RefreshToken {
		t.Fatal("refresh token was not rotated")
	}
}

func TestRefreshUnknownHashIsInvalidOnly(t *testing.T) {
	ctx := context.Background()
	env := openAuthEnv(t)
	registered, err := env.svc.Register(ctx, input.Register{
		Username: "ali", Email: "ali@example.com", Password: "password1",
		DisplayName: "Ali", InstallationKey: "phone-1",
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := env.svc.Refresh(ctx, input.Refresh{RefreshToken: "unknown-refresh-token"}); !errors.Is(err, errcore.New(ctx, errs.AuthInvalidTokenKey)) {
		t.Fatalf("unknown hash = %v", err)
	}
	if _, err := env.svc.Authenticate(ctx, input.Authenticate{AccessToken: registered.AccessToken}); err != nil {
		t.Fatalf("unknown hash revoked a live session: %v", err)
	}
}

func TestRefreshRotatedTokenRevokesOnlyThatSession(t *testing.T) {
	ctx := context.Background()
	env := openAuthEnvGrace(t, 0)

	phone, err := env.svc.Register(ctx, input.Register{
		Username: "ali", Email: "ali@example.com", Password: "password1",
		DisplayName: "Ali", InstallationKey: "phone-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	laptop, err := env.svc.Login(ctx, input.Login{
		Login: "ali", Password: "password1", InstallationKey: "laptop-1",
	})
	if err != nil {
		t.Fatal(err)
	}

	refreshed, err := env.svc.Refresh(ctx, input.Refresh{RefreshToken: phone.RefreshToken})
	if err != nil {
		t.Fatal(err)
	}

	env.pub.sessions = nil
	env.sessions.sessionKicks = nil
	if _, err := env.svc.Refresh(ctx, input.Refresh{RefreshToken: phone.RefreshToken}); !errors.Is(err, errcore.New(ctx, errs.AuthInvalidTokenKey)) {
		t.Fatalf("replay = %v", err)
	}

	session, err := repository.NewUserSession(env.db).GetByID(ctx, phone.SessionID)
	if err != nil {
		t.Fatal(err)
	}
	if session.RevokedAt == nil {
		t.Fatal("reuse did not revoke the session")
	}
	if _, err := env.svc.Authenticate(ctx, input.Authenticate{AccessToken: refreshed.AccessToken}); !errors.Is(err, errcore.New(ctx, errs.AuthInvalidTokenKey)) {
		t.Fatalf("replayed session still live = %v", err)
	}
	if _, err := env.svc.Authenticate(ctx, input.Authenticate{AccessToken: laptop.AccessToken}); err != nil {
		t.Fatalf("other session revoked by replay: %v", err)
	}

	kicks := env.sessions.kickedSessions()
	if len(kicks) != 1 {
		t.Fatalf("session kicks = %+v", kicks)
	}
	events := env.pub.snapshot()
	if len(events) != 1 || events[0].event.Name != constant.EventSessionRevoked || events[0].session != kicks[0].session {
		t.Fatalf("reuse events = %+v", events)
	}
}

func TestRefreshGraceRetryIssuesNewToken(t *testing.T) {
	ctx := context.Background()
	env := openAuthEnv(t)
	registered, err := env.svc.Register(ctx, input.Register{
		Username: "ali", Email: "ali@example.com", Password: "password1",
		DisplayName: "Ali", InstallationKey: "phone-1",
	})
	if err != nil {
		t.Fatal(err)
	}

	first, err := env.svc.Refresh(ctx, input.Refresh{RefreshToken: registered.RefreshToken})
	if err != nil {
		t.Fatal(err)
	}
	retry, err := env.svc.Refresh(ctx, input.Refresh{RefreshToken: registered.RefreshToken})
	if err != nil {
		t.Fatal(err)
	}
	if retry.RefreshToken == first.RefreshToken || retry.RefreshToken == registered.RefreshToken {
		t.Fatal("grace retry did not issue a new refresh token")
	}
	if _, err := env.svc.Authenticate(ctx, input.Authenticate{AccessToken: retry.AccessToken}); err != nil {
		t.Fatalf("session after grace retry = %v", err)
	}
	if _, err := env.svc.Refresh(ctx, input.Refresh{RefreshToken: retry.RefreshToken}); err != nil {
		t.Fatalf("retry refresh token unusable: %v", err)
	}

	live, err := repository.NewUserRefreshToken(env.db).ListUnrotated(ctx, 10)
	if err != nil {
		t.Fatal(err)
	}
	sessionLive := 0
	for _, row := range live {
		if row.SessionID == registered.SessionID {
			sessionLive++
		}
	}
	if sessionLive != 1 {
		t.Fatalf("unrotated tokens for session = %d", sessionLive)
	}
}

func TestRefreshReuseAfterWindowRevokesSession(t *testing.T) {
	ctx := context.Background()
	env := openAuthEnv(t)
	registered, err := env.svc.Register(ctx, input.Register{
		Username: "ali", Email: "ali@example.com", Password: "password1",
		DisplayName: "Ali", InstallationKey: "phone-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	refreshed, err := env.svc.Refresh(ctx, input.Refresh{RefreshToken: registered.RefreshToken})
	if err != nil {
		t.Fatal(err)
	}

	oldHash := token.HashRefresh(registered.RefreshToken)
	rotatedAt := env.svc.clock.Now().Add(-11 * time.Second)
	if err := env.db.GORM(ctx).Model(&model.UserRefreshToken{}).
		Where("token_hash = ?", oldHash).
		Update("rotated_at", rotatedAt).Error; err != nil {
		t.Fatal(err)
	}

	env.pub.sessions = nil
	env.sessions.sessionKicks = nil
	if _, err := env.svc.Refresh(ctx, input.Refresh{RefreshToken: registered.RefreshToken}); !errors.Is(err, errcore.New(ctx, errs.AuthInvalidTokenKey)) {
		t.Fatalf("reuse after window = %v", err)
	}
	session, err := repository.NewUserSession(env.db).GetByID(ctx, registered.SessionID)
	if err != nil {
		t.Fatal(err)
	}
	if session.RevokedAt == nil {
		t.Fatal("reuse after window did not revoke the session")
	}
	if _, err := env.svc.Authenticate(ctx, input.Authenticate{AccessToken: refreshed.AccessToken}); !errors.Is(err, errcore.New(ctx, errs.AuthInvalidTokenKey)) {
		t.Fatalf("session still live after reuse = %v", err)
	}
	kicks := env.sessions.kickedSessions()
	if len(kicks) != 1 || kicks[0].session != registered.SessionID {
		t.Fatalf("session kicks = %+v", kicks)
	}
}

func TestRefreshReturnsNewLiveToken(t *testing.T) {
	ctx := context.Background()
	env := openAuthEnv(t)
	registered, err := env.svc.Register(ctx, input.Register{
		Username: "ali", Email: "ali@example.com", Password: "password1",
		DisplayName: "Ali", InstallationKey: "phone-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	tokens := repository.NewUserRefreshToken(env.db)
	before, err := tokens.GetByHashWithRotate(ctx, token.HashRefresh(registered.RefreshToken))
	if err != nil {
		t.Fatal(err)
	}

	refreshed, err := env.svc.Refresh(ctx, input.Refresh{RefreshToken: registered.RefreshToken})
	if err != nil {
		t.Fatal(err)
	}
	live, err := tokens.GetByHash(ctx, token.HashRefresh(refreshed.RefreshToken), env.svc.clock.Now())
	if err != nil {
		t.Fatal(err)
	}
	if live.ID == before.ID {
		t.Fatal("refresh kept the old token id")
	}
	active, err := tokens.GetActiveBySession(ctx, registered.SessionID, env.svc.clock.Now())
	if err != nil {
		t.Fatal(err)
	}
	if active.ID != live.ID {
		t.Fatalf("live token id = %d, want %d", active.ID, live.ID)
	}
}

func TestLoginSameInstallationCreatesNewSession(t *testing.T) {
	ctx := context.Background()
	env := openAuthEnv(t)

	registered, err := env.svc.Register(ctx, input.Register{
		Username: "ali", Email: "ali@example.com", Password: "password1",
		DisplayName: "Ali", InstallationKey: "phone-1", Name: "Pixel",
	})
	if err != nil {
		t.Fatal(err)
	}

	loggedIn, err := env.svc.Login(ctx, input.Login{
		Login: "ali", Password: "password1", InstallationKey: "phone-1", Name: "Pixel",
	})
	if err != nil {
		t.Fatal(err)
	}
	if loggedIn.SessionID == registered.SessionID {
		t.Fatalf("session id stayed %d", registered.SessionID)
	}

	session, err := repository.NewUserSession(env.db).GetActiveByInstallationKey(ctx, registered.User.ID, "phone-1")
	if err != nil {
		t.Fatal(err)
	}
	live, err := repository.NewUserRefreshToken(env.db).ListActiveBySession(ctx, session.ID, env.svc.clock.Now())
	if err != nil {
		t.Fatal(err)
	}
	if len(live) != 1 || live[0].SessionID != loggedIn.SessionID {
		t.Fatalf("live tokens = %+v", live)
	}
	if _, err := env.svc.Authenticate(ctx, input.Authenticate{AccessToken: registered.AccessToken}); !errors.Is(err, errcore.New(ctx, errs.AuthInvalidTokenKey)) {
		t.Fatalf("register access after same-installation login = %v", err)
	}
}

func TestMaxActiveSessionsRejectsAndAllowsCredentialRevoke(t *testing.T) {
	ctx := context.Background()
	env := openAuthEnv(t)
	env.svc.maxActiveSessions = 2

	registered, err := env.svc.Register(ctx, input.Register{
		Username: "ali", Email: "ali@example.com", Password: "password1",
		DisplayName: "Ali", InstallationKey: "device-0",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.svc.Login(ctx, input.Login{
		Login: "ali", Password: "password1", InstallationKey: "device-1",
	}); err != nil {
		t.Fatal(err)
	}

	if _, err := env.svc.Login(ctx, input.Login{
		Login: "ali", Password: "password1", InstallationKey: "device-extra",
	}); !errors.Is(err, errcore.New(ctx, errs.AuthSessionLimitKey)) {
		t.Fatalf("cap login = %v", err)
	}

	listed, err := env.svc.ListLoginSessions(ctx, input.ListLoginSessions{Login: "ali", Password: "password1"})
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 2 {
		t.Fatalf("credential sessions = %d", len(listed))
	}
	if err := env.svc.LogoutLoginSession(ctx, input.LogoutLoginSession{
		Login: "ali", Password: "password1", TargetID: registered.SessionID,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := env.svc.Login(ctx, input.Login{
		Login: "ali", Password: "password1", InstallationKey: "device-extra",
	}); err != nil {
		t.Fatal(err)
	}
}

func TestMaxActiveSessionsZeroIsUnlimited(t *testing.T) {
	ctx := context.Background()
	env := openAuthEnv(t)
	env.svc.maxActiveSessions = 0

	if _, err := env.svc.Register(ctx, input.Register{
		Username: "ali", Email: "ali@example.com", Password: "password1",
		DisplayName: "Ali", InstallationKey: "device-0",
	}); err != nil {
		t.Fatal(err)
	}
	for i := 1; i < 12; i++ {
		if _, err := env.svc.Login(ctx, input.Login{
			Login: "ali", Password: "password1", InstallationKey: "device-" + strconv.Itoa(i),
		}); err != nil {
			t.Fatal(err)
		}
	}
}

func TestConcurrentRefreshLetsOneRotateWin(t *testing.T) {
	ctx := context.Background()
	env := openAuthEnv(t)
	registered, err := env.svc.Register(ctx, input.Register{
		Username: "ali", Email: "ali@example.com", Password: "password1",
		DisplayName: "Ali", InstallationKey: "phone-1",
	})
	if err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	results := make([]error, 2)
	tokens := make([]string, 2)
	access := make([]string, 2)
	wg.Add(2)
	for i := 0; i < 2; i++ {
		go func(i int) {
			defer wg.Done()
			out, err := env.svc.Refresh(ctx, input.Refresh{RefreshToken: registered.RefreshToken})
			results[i] = err
			tokens[i] = out.RefreshToken
			access[i] = out.AccessToken
		}(i)
	}
	wg.Wait()

	for i, err := range results {
		if err != nil {
			t.Fatalf("concurrent refresh %d = %v", i, err)
		}
		if tokens[i] == "" || tokens[i] == registered.RefreshToken {
			t.Fatalf("concurrent refresh %d token = %q", i, tokens[i])
		}
		if _, err := env.svc.Authenticate(ctx, input.Authenticate{AccessToken: access[i]}); err != nil {
			t.Fatalf("concurrent refresh %d session = %v", i, err)
		}
	}
	if tokens[0] == tokens[1] {
		t.Fatal("concurrent refreshes returned the same token")
	}

	live, err := repository.NewUserRefreshToken(env.db).ListActiveBySession(ctx, registered.SessionID, env.svc.clock.Now())
	if err != nil {
		t.Fatal(err)
	}
	if len(live) != 1 {
		t.Fatalf("unrotated tokens after concurrent refresh = %d", len(live))
	}
}

func TestSessionRevokePublishesAndKicksThatSession(t *testing.T) {
	ctx := context.Background()
	env := openAuthEnv(t)

	phone, err := env.svc.Register(ctx, input.Register{
		Username: "ali", Email: "ali@example.com", Password: "password1",
		DisplayName: "Ali", InstallationKey: "phone-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	laptop, err := env.svc.Login(ctx, input.Login{
		Login: "ali", Password: "password1", InstallationKey: "laptop-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	tablet, err := env.svc.Login(ctx, input.Login{
		Login: "ali", Password: "password1", InstallationKey: "tablet-1",
	})
	if err != nil {
		t.Fatal(err)
	}

	env.pub.sessions = nil
	env.sessions.sessionKicks = nil
	if err := env.svc.LogoutSession(ctx, input.LogoutSession{
		UserID: phone.User.ID, SessionID: phone.SessionID, TargetID: laptop.SessionID,
	}); err != nil {
		t.Fatal(err)
	}
	assertSessionRevoked(t, env, phone.User.ID, laptop.SessionID)
	if _, err := env.svc.Authenticate(ctx, input.Authenticate{AccessToken: laptop.AccessToken}); !errors.Is(err, errcore.New(ctx, errs.AuthInvalidTokenKey)) {
		t.Fatalf("laptop after session logout = %v", err)
	}
	if _, err := env.svc.Authenticate(ctx, input.Authenticate{AccessToken: phone.AccessToken}); err != nil {
		t.Fatal(err)
	}

	env.pub.sessions = nil
	env.sessions.sessionKicks = nil
	if err := env.svc.LogoutOtherSessions(ctx, input.LogoutOtherSessions{
		UserID: phone.User.ID, SessionID: phone.SessionID,
	}); err != nil {
		t.Fatal(err)
	}
	assertSessionRevoked(t, env, phone.User.ID, tablet.SessionID)
	if _, err := env.svc.Authenticate(ctx, input.Authenticate{AccessToken: tablet.AccessToken}); !errors.Is(err, errcore.New(ctx, errs.AuthInvalidTokenKey)) {
		t.Fatalf("tablet after logout others = %v", err)
	}

	other, err := env.svc.Login(ctx, input.Login{
		Login: "ali", Password: "password1", InstallationKey: "watch-1",
	})
	if err != nil {
		t.Fatal(err)
	}

	env.pub.sessions = nil
	env.sessions.sessionKicks = nil
	env.sessions.userKicks = nil
	if err := env.svc.ChangePassword(ctx, input.ChangePassword{
		UserID: phone.User.ID, SessionID: phone.SessionID,
		CurrentPassword: "password1", NewPassword: "password2",
	}); err != nil {
		t.Fatal(err)
	}
	assertSessionRevoked(t, env, phone.User.ID, other.SessionID)
	for _, kick := range env.sessions.kickedSessions() {
		if kick.session == phone.SessionID {
			t.Fatal("password change disconnected the current session")
		}
	}
	if len(env.sessions.kickedUsers()) != 0 {
		t.Fatalf("password change kicked the whole user: %+v", env.sessions.kickedUsers())
	}
	if _, err := env.svc.Authenticate(ctx, input.Authenticate{AccessToken: phone.AccessToken}); err != nil {
		t.Fatalf("current session after password change = %v", err)
	}

	env.pub.sessions = nil
	env.sessions.sessionKicks = nil
	if err := env.svc.Logout(ctx, input.Logout{UserID: phone.User.ID, SessionID: phone.SessionID}); err != nil {
		t.Fatal(err)
	}
	assertSessionRevoked(t, env, phone.User.ID, phone.SessionID)
}

func TestAuthenticateDeniedSessionSkipsDB(t *testing.T) {
	ctx := context.Background()
	env := openAuthEnv(t)
	registered, err := env.svc.Register(ctx, input.Register{
		Username: "ali", Email: "ali@example.com", Password: "password1",
		DisplayName: "Ali", InstallationKey: "phone-1",
	})
	if err != nil {
		t.Fatal(err)
	}

	env.svc.repo.User.Session = failSessionReads{UserSessionRepository: env.svc.repo.User.Session, t: t}
	env.svc.repo.User.UserRepository = failUserReads{UserRepository: env.svc.repo.User.UserRepository, t: t}

	if _, err := env.svc.Authenticate(ctx, input.Authenticate{AccessToken: registered.AccessToken}); err != nil {
		t.Fatal(err)
	}

	env.revoked.Add([]id.Session{registered.SessionID}, env.svc.clock.Now())
	if _, err := env.svc.Authenticate(ctx, input.Authenticate{AccessToken: registered.AccessToken}); !errors.Is(err, errcore.New(ctx, errs.AuthInvalidTokenKey)) {
		t.Fatalf("denied sid = %v", err)
	}
}

func TestRevokePathsDenyAndPublish(t *testing.T) {
	ctx := context.Background()
	env := openAuthEnvGrace(t, 0)

	phone, err := env.svc.Register(ctx, input.Register{
		Username: "ali", Email: "ali@example.com", Password: "password1",
		DisplayName: "Ali", InstallationKey: "phone-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	laptop, err := env.svc.Login(ctx, input.Login{
		Login: "ali", Password: "password1", InstallationKey: "laptop-1",
	})
	if err != nil {
		t.Fatal(err)
	}

	env.pub.sessions = nil
	env.sessions.sessionKicks = nil
	relogin, err := env.svc.Login(ctx, input.Login{
		Login: "ali", Password: "password1", InstallationKey: "phone-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	assertRevokedPath(t, env, phone.User.ID, phone.SessionID, phone.AccessToken)

	tablet, err := env.svc.Login(ctx, input.Login{
		Login: "ali", Password: "password1", InstallationKey: "tablet-1",
	})
	if err != nil {
		t.Fatal(err)
	}

	env.pub.sessions = nil
	env.sessions.sessionKicks = nil
	if err := env.svc.LogoutSession(ctx, input.LogoutSession{
		UserID: relogin.User.ID, SessionID: relogin.SessionID, TargetID: laptop.SessionID,
	}); err != nil {
		t.Fatal(err)
	}
	assertRevokedPath(t, env, phone.User.ID, laptop.SessionID, laptop.AccessToken)

	watch, err := env.svc.Login(ctx, input.Login{
		Login: "ali", Password: "password1", InstallationKey: "watch-1",
	})
	if err != nil {
		t.Fatal(err)
	}

	env.pub.sessions = nil
	env.sessions.sessionKicks = nil
	if err := env.svc.LogoutOtherSessions(ctx, input.LogoutOtherSessions{
		UserID: relogin.User.ID, SessionID: relogin.SessionID,
	}); err != nil {
		t.Fatal(err)
	}
	assertRevokedPath(t, env, phone.User.ID, tablet.SessionID, tablet.AccessToken)
	assertRevokedPath(t, env, phone.User.ID, watch.SessionID, watch.AccessToken)

	other, err := env.svc.Login(ctx, input.Login{
		Login: "ali", Password: "password1", InstallationKey: "tv-1",
	})
	if err != nil {
		t.Fatal(err)
	}

	env.pub.sessions = nil
	env.sessions.sessionKicks = nil
	if err := env.svc.ChangePassword(ctx, input.ChangePassword{
		UserID: relogin.User.ID, SessionID: relogin.SessionID,
		CurrentPassword: "password1", NewPassword: "password2",
	}); err != nil {
		t.Fatal(err)
	}
	assertRevokedPath(t, env, phone.User.ID, other.SessionID, other.AccessToken)
	if env.revoked.Has(relogin.SessionID) {
		t.Fatal("password change denied the current session")
	}

	env.pub.sessions = nil
	env.sessions.sessionKicks = nil
	if err := env.svc.Logout(ctx, input.Logout{UserID: relogin.User.ID, SessionID: relogin.SessionID}); err != nil {
		t.Fatal(err)
	}
	assertRevokedPath(t, env, phone.User.ID, relogin.SessionID, relogin.AccessToken)

	again, err := env.svc.Login(ctx, input.Login{
		Login: "ali", Password: "password2", InstallationKey: "phone-2",
	})
	if err != nil {
		t.Fatal(err)
	}
	env.pub.sessions = nil
	env.sessions.sessionKicks = nil
	if err := env.svc.LogoutAll(ctx, input.LogoutAll{UserID: again.User.ID}); err != nil {
		t.Fatal(err)
	}
	assertRevokedPath(t, env, again.User.ID, again.SessionID, again.AccessToken)

	reuseEnv := openAuthEnvGrace(t, 0)
	reuse, err := reuseEnv.svc.Register(ctx, input.Register{
		Username: "bob", Email: "bob@example.com", Password: "password1",
		DisplayName: "Bob", InstallationKey: "phone-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	refreshed, err := reuseEnv.svc.Refresh(ctx, input.Refresh{RefreshToken: reuse.RefreshToken})
	if err != nil {
		t.Fatal(err)
	}
	reuseEnv.pub.sessions = nil
	reuseEnv.sessions.sessionKicks = nil
	if _, err := reuseEnv.svc.Refresh(ctx, input.Refresh{RefreshToken: reuse.RefreshToken}); !errors.Is(err, errcore.New(ctx, errs.AuthInvalidTokenKey)) {
		t.Fatalf("reuse = %v", err)
	}
	assertRevokedPath(t, reuseEnv, reuse.User.ID, reuse.SessionID, refreshed.AccessToken)
}

func TestLogoutSessionMissingTargetIsNotFound(t *testing.T) {
	ctx := context.Background()
	env := openAuthEnv(t)
	phone, err := env.svc.Register(ctx, input.Register{
		Username: "ali", Email: "ali@example.com", Password: "password1",
		DisplayName: "Ali", InstallationKey: "phone-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	other, err := env.svc.Register(ctx, input.Register{
		Username: "bob", Email: "bob@example.com", Password: "password1",
		DisplayName: "Bob", InstallationKey: "phone-1",
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := env.svc.LogoutSession(ctx, input.LogoutSession{
		UserID: phone.User.ID, SessionID: phone.SessionID, TargetID: 999999,
	}); !errors.Is(err, errcore.New(ctx, errs.SessionNotFoundKey)) {
		t.Fatalf("missing target = %v", err)
	}
	if err := env.svc.LogoutSession(ctx, input.LogoutSession{
		UserID: phone.User.ID, SessionID: phone.SessionID, TargetID: other.SessionID,
	}); !errors.Is(err, errcore.New(ctx, errs.SessionNotFoundKey)) {
		t.Fatalf("other user target = %v", err)
	}
	if err := env.svc.LogoutSession(ctx, input.LogoutSession{
		UserID: phone.User.ID, SessionID: phone.SessionID, TargetID: phone.SessionID,
	}); err != nil {
		t.Fatal(err)
	}
	if err := env.svc.LogoutSession(ctx, input.LogoutSession{
		UserID: phone.User.ID, SessionID: phone.SessionID, TargetID: phone.SessionID,
	}); !errors.Is(err, errcore.New(ctx, errs.SessionNotFoundKey)) {
		t.Fatalf("already revoked target = %v", err)
	}
}

func TestRefreshEmptyUserAgentKeepsSessionFields(t *testing.T) {
	ctx := context.Background()
	env := openAuthEnv(t)
	registered, err := env.svc.Register(ctx, input.Register{
		Username: "ali", Email: "ali@example.com", Password: "password1",
		DisplayName: "Ali", InstallationKey: "phone-1", Name: "Pixel", UserAgent: "original-agent",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.svc.Refresh(ctx, input.Refresh{RefreshToken: registered.RefreshToken}); err != nil {
		t.Fatal(err)
	}
	session, err := repository.NewUserSession(env.db).GetByID(ctx, registered.SessionID)
	if err != nil {
		t.Fatal(err)
	}
	if session.Name == nil || *session.Name != "Pixel" {
		t.Fatalf("name = %v", session.Name)
	}
	if session.UserAgent == nil || *session.UserAgent != "original-agent" {
		t.Fatalf("user agent = %v", session.UserAgent)
	}
}

func TestVerifyCredentialsUnknownUserMatchesWrongPassword(t *testing.T) {
	ctx := context.Background()
	env := openAuthEnv(t)
	if _, err := env.svc.Register(ctx, input.Register{
		Username: "ali", Email: "ali@example.com", Password: "password1",
		DisplayName: "Ali", InstallationKey: "phone-1",
	}); err != nil {
		t.Fatal(err)
	}

	_, unknown := env.svc.verifyCredentials(ctx, "nobody", "password1")
	_, wrong := env.svc.verifyCredentials(ctx, "ali", "wrong-password")
	if !errors.Is(unknown, errcore.New(ctx, errs.UserInvalidCredentialsKey)) {
		t.Fatalf("unknown user = %v", unknown)
	}
	if !errors.Is(wrong, errcore.New(ctx, errs.UserInvalidCredentialsKey)) {
		t.Fatalf("wrong password = %v", wrong)
	}
}

func assertRevokedPath(t *testing.T, env authEnv, user id.User, session id.Session, access string) {
	t.Helper()
	if !env.revoked.Has(session) {
		t.Fatalf("deny set missing session %d", session)
	}
	assertSessionRevoked(t, env, user, session)
	if _, err := env.svc.Authenticate(context.Background(), input.Authenticate{AccessToken: access}); !errors.Is(err, errcore.New(context.Background(), errs.AuthInvalidTokenKey)) {
		t.Fatalf("revoked access still live = %v", err)
	}
}

type failSessionReads struct {
	UserSessionRepository
	t *testing.T
}

func (f failSessionReads) GetByID(context.Context, id.Session) (model.UserSession, error) {
	f.t.Fatal("Authenticate read a session")
	return model.UserSession{}, nil
}

type failUserReads struct {
	UserRepository
	t *testing.T
}

func (f failUserReads) GetByID(context.Context, id.User) (model.User, error) {
	f.t.Fatal("Authenticate read a user")
	return model.User{}, nil
}

func assertSessionRevoked(t *testing.T, env authEnv, user id.User, session id.Session) {
	t.Helper()
	kicks := env.sessions.kickedSessions()
	found := false
	for _, kick := range kicks {
		if kick.user == user && kick.session == session {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("missing session kick for %d: %+v", session, kicks)
	}
	for _, event := range env.pub.snapshot() {
		if event.user == user && event.session == session && event.event.Name == constant.EventSessionRevoked {
			return
		}
	}
	t.Fatalf("missing session.revoked for session %d: %+v", session, env.pub.snapshot())
}

type authEnv struct {
	svc      *Service
	db       *database.DB
	pub      *recordingAuthPub
	sessions *recordingSessions
	revoked  *cache.Revoked
}

func tableColumns(t *testing.T, env authEnv, table string) map[string]struct{} {
	t.Helper()
	rows, err := env.db.GORM(context.Background()).Raw("PRAGMA table_info(" + table + ")").Rows()
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	cols := make(map[string]struct{})
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt any
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			t.Fatal(err)
		}
		cols[name] = struct{}{}
	}
	return cols
}

func openAuthEnv(t *testing.T) authEnv {
	t.Helper()
	return openAuthEnvGrace(t, 10*time.Second)
}

func openAuthEnvGrace(t *testing.T, grace time.Duration) authEnv {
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
	signer, err := token.New(token.Config{
		Keys:      "test:" + base64.StdEncoding.EncodeToString([]byte(strings.Repeat("k", 32))),
		ActiveKID: "test", Issuer: "love",
		AccessTTL: time.Minute, RefreshTTL: time.Hour, RefreshReuseGrace: grace,
	})
	if err != nil {
		t.Fatal(err)
	}
	repo := Repository{
		User: UserRepos{
			UserRepository: repository.NewUser(db),
			Session:        repository.NewUserSession(db),
			RefreshToken:   repository.NewUserRefreshToken(db),
			Settings:       repository.NewUserSettings(db),
			Presence:       repository.NewUserPresence(db),
		},
		Conversation: ConversationRepos{ConversationRepository: repository.NewConversation(db)},
		Member:       MemberRepos{MemberRepository: repository.NewMember(db)},
	}
	pub := &recordingAuthPub{}
	sessions := &recordingSessions{stubSessions: stubSessions{counts: map[id.User]int{}}}
	revoked := cache.NewRevoked()
	return authEnv{svc: NewService(Dependencies{
		Transactor:        transactor,
		Repo:              repo,
		Clock:             timer.New(),
		Token:             signer,
		MaxActiveSessions: 10,
		Pub:               pub,
		Events:            event.NewFactory(response.NewBuilder()),
		Sessions:          sessions,
		Cache:             Caches{Revoked: revoked},
		Log:               logger.Nop(),
	}), db: db, pub: pub, sessions: sessions, revoked: revoked}
}

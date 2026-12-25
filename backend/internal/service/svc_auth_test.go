//nolint:all // test file
package service

import (
	"context"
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
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/transport/response"
)

type nopPublisher struct{}

func (nopPublisher) PublishEvent([]id.User, event.Event)                  {}
func (nopPublisher) PublishEventToDevice(id.User, id.Device, event.Event) {}

type recordingAuthPub struct {
	mu      sync.Mutex
	devices []publishedDevice
}

type publishedDevice struct {
	user   id.User
	device id.Device
	event  event.Event
}

func (p *recordingAuthPub) PublishEvent([]id.User, event.Event) {}

func (p *recordingAuthPub) PublishEventToDevice(user id.User, device id.Device, e event.Event) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.devices = append(p.devices, publishedDevice{user: user, device: device, event: e})
}

func (p *recordingAuthPub) snapshot() []publishedDevice {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]publishedDevice(nil), p.devices...)
}

type recordingSessions struct {
	stubSessions
	mu          sync.Mutex
	userKicks   []id.User
	deviceKicks []deviceKick
}

type deviceKick struct {
	user   id.User
	device id.Device
}

func (s *recordingSessions) Disconnect(user id.User) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.userKicks = append(s.userKicks, user)
}

func (s *recordingSessions) DisconnectDevice(user id.User, device id.Device) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.deviceKicks = append(s.deviceKicks, deviceKick{user: user, device: device})
}

func (s *recordingSessions) kickedDevices() []deviceKick {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]deviceKick(nil), s.deviceKicks...)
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
		DisplayName: "Ali", DeviceKey: "phone-1", DeviceName: "Pixel",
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
		DisplayName: "Ali", DeviceKey: "phone-2",
	}); !errors.Is(err, errcore.New(ctx, errs.UserAlreadyExistsKey)) {
		t.Fatalf("duplicate = %v", err)
	}

	if _, err := env.svc.Login(ctx, input.Login{
		Login: "ali", Password: "wrong-password", DeviceKey: "phone-1",
	}); !errors.Is(err, errcore.New(ctx, errs.UserInvalidCredentialsKey)) {
		t.Fatalf("bad password = %v", err)
	}

	loggedIn, err := env.svc.Login(ctx, input.Login{
		Login: "ali@example.com", Password: "password1", DeviceKey: "phone-1", DeviceName: "Pixel",
	})
	if err != nil {
		t.Fatal(err)
	}
	if loggedIn.SessionID != registered.SessionID {
		t.Fatalf("same device login session = %d, want %d", loggedIn.SessionID, registered.SessionID)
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
		Where("user_id = ?", loggedIn.User.ID).
		Count(&tokenCount).Error; err != nil {
		t.Fatal(err)
	}
	if tokenCount != 1 {
		t.Fatalf("token rows after refresh = %d", tokenCount)
	}

	again, err := env.svc.Login(ctx, input.Login{
		Login: "ali", Password: "password1", DeviceKey: "laptop-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	identity, err = env.svc.Authenticate(ctx, input.Authenticate{AccessToken: again.AccessToken})
	if err != nil {
		t.Fatal(err)
	}
	sessions, err := env.svc.ListSessions(ctx, input.ListSessions{UserID: again.User.ID, DeviceID: identity.DeviceID})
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
		Login: "ali", Password: "password1", DeviceKey: "laptop-1",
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

func TestAuthDeviceUpsertAndSessionName(t *testing.T) {
	ctx := context.Background()
	env := openAuthEnv(t)

	registered, err := env.svc.Register(ctx, input.Register{
		Username: "ali", Email: "ali@example.com", Password: "password1",
		DisplayName: "Ali", DeviceKey: "phone-1", DeviceName: "Pixel",
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := env.svc.Login(ctx, input.Login{
		Login: "ali", Password: "password1", DeviceKey: "phone-1", DeviceName: "Pixel 8",
	}); err != nil {
		t.Fatal(err)
	}

	var deviceCount int64
	if err := env.db.GORM(ctx).Model(&model.UserDevice{}).
		Where("user_id = ? AND device_key = ?", registered.User.ID, "phone-1").
		Count(&deviceCount).Error; err != nil {
		t.Fatal(err)
	}
	if deviceCount != 1 {
		t.Fatalf("device rows = %d", deviceCount)
	}
	device, err := repository.NewUserDevice(env.db).GetByDeviceKey(ctx, registered.User.ID, "phone-1")
	if err != nil {
		t.Fatal(err)
	}
	if device.Name == nil || *device.Name != "Pixel 8" {
		t.Fatalf("device name = %v", device.Name)
	}

	if _, err := env.svc.Login(ctx, input.Login{
		Login: "ali", Password: "password1", DeviceKey: "phone-1",
	}); err != nil {
		t.Fatal(err)
	}
	device, err = repository.NewUserDevice(env.db).GetByDeviceKey(ctx, registered.User.ID, "phone-1")
	if err != nil {
		t.Fatal(err)
	}
	if device.Name == nil || *device.Name != "Pixel 8" {
		t.Fatalf("empty device name overwrote stored name: %v", device.Name)
	}

	identity, err := env.svc.Authenticate(ctx, input.Authenticate{AccessToken: registered.AccessToken})
	if err != nil {
		t.Fatal(err)
	}
	sessions, err := env.svc.ListSessions(ctx, input.ListSessions{UserID: registered.User.ID, DeviceID: identity.DeviceID})
	if err != nil {
		t.Fatal(err)
	}
	if len(sessions) == 0 {
		t.Fatal("expected sessions")
	}
	for _, session := range sessions {
		if session.Device.Name == nil || *session.Device.Name != "Pixel 8" {
			t.Fatalf("session device = %+v", session.Device)
		}
	}

	other, err := env.svc.Register(ctx, input.Register{
		Username: "bob", Email: "bob@example.com", Password: "password1",
		DisplayName: "Bob", DeviceKey: "phone-1", DeviceName: "Bob Phone",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := env.db.GORM(ctx).Model(&model.UserDevice{}).
		Where("device_key = ?", "phone-1").
		Count(&deviceCount).Error; err != nil {
		t.Fatal(err)
	}
	if deviceCount != 2 {
		t.Fatalf("shared device_key rows = %d", deviceCount)
	}
	if _, err := repository.NewUserDevice(env.db).GetByDeviceKey(ctx, other.User.ID, "phone-1"); err != nil {
		t.Fatal(err)
	}

	cols := tableColumns(t, env, "user_refresh_tokens")
	if _, ok := cols["last_used_at"]; ok {
		t.Fatal("last_used_at should be dropped")
	}
	if _, ok := cols["device_name"]; ok {
		t.Fatal("device_name should be dropped")
	}
	if _, ok := cols["previous_token_hash"]; !ok {
		t.Fatal("previous_token_hash is missing")
	}

	loggedIn, err := env.svc.Login(ctx, input.Login{
		Login: "ali", Password: "password1", DeviceKey: "phone-1", DeviceName: "Pixel 8",
	})
	if err != nil {
		t.Fatal(err)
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
		DisplayName: "Ali", DeviceKey: "phone-1",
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

func TestRefreshPreviousTokenRevokesOnlyThatDevice(t *testing.T) {
	ctx := context.Background()
	env := openAuthEnv(t)

	phone, err := env.svc.Register(ctx, input.Register{
		Username: "ali", Email: "ali@example.com", Password: "password1",
		DisplayName: "Ali", DeviceKey: "phone-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	laptop, err := env.svc.Login(ctx, input.Login{
		Login: "ali", Password: "password1", DeviceKey: "laptop-1",
	})
	if err != nil {
		t.Fatal(err)
	}

	refreshed, err := env.svc.Refresh(ctx, input.Refresh{RefreshToken: phone.RefreshToken})
	if err != nil {
		t.Fatal(err)
	}

	env.pub.devices = nil
	env.sessions.deviceKicks = nil
	if _, err := env.svc.Refresh(ctx, input.Refresh{RefreshToken: phone.RefreshToken}); !errors.Is(err, errcore.New(ctx, errs.AuthInvalidTokenKey)) {
		t.Fatalf("replay = %v", err)
	}

	if _, err := env.svc.Authenticate(ctx, input.Authenticate{AccessToken: refreshed.AccessToken}); !errors.Is(err, errcore.New(ctx, errs.AuthInvalidTokenKey)) {
		t.Fatalf("replayed device still live = %v", err)
	}
	if _, err := env.svc.Authenticate(ctx, input.Authenticate{AccessToken: laptop.AccessToken}); err != nil {
		t.Fatalf("other device revoked by replay: %v", err)
	}

	phoneIdentity, err := env.svc.Authenticate(ctx, input.Authenticate{AccessToken: phone.AccessToken})
	if err == nil {
		t.Fatalf("phone access still live after reuse: %+v", phoneIdentity)
	}

	kicks := env.sessions.kickedDevices()
	if len(kicks) != 1 {
		t.Fatalf("device kicks = %+v", kicks)
	}
	events := env.pub.snapshot()
	if len(events) != 1 || events[0].event.Name != constant.EventSessionRevoked || events[0].device != kicks[0].device {
		t.Fatalf("reuse events = %+v", events)
	}
}

func TestLoginSameDeviceKeepsOneLiveToken(t *testing.T) {
	ctx := context.Background()
	env := openAuthEnv(t)

	registered, err := env.svc.Register(ctx, input.Register{
		Username: "ali", Email: "ali@example.com", Password: "password1",
		DisplayName: "Ali", DeviceKey: "phone-1", DeviceName: "Pixel",
	})
	if err != nil {
		t.Fatal(err)
	}

	loggedIn, err := env.svc.Login(ctx, input.Login{
		Login: "ali", Password: "password1", DeviceKey: "phone-1", DeviceName: "Pixel",
	})
	if err != nil {
		t.Fatal(err)
	}
	if loggedIn.SessionID != registered.SessionID {
		t.Fatalf("session id changed: %d -> %d", registered.SessionID, loggedIn.SessionID)
	}

	device, err := repository.NewUserDevice(env.db).GetByDeviceKey(ctx, registered.User.ID, "phone-1")
	if err != nil {
		t.Fatal(err)
	}
	live, err := repository.NewUserRefreshToken(env.db).ListActiveByDevice(ctx, device.ID, env.svc.clock.Now())
	if err != nil {
		t.Fatal(err)
	}
	if len(live) != 1 || live[0].ID != registered.SessionID {
		t.Fatalf("live tokens = %+v", live)
	}
	if _, err := env.svc.Authenticate(ctx, input.Authenticate{AccessToken: registered.AccessToken}); err != nil {
		t.Fatalf("register access after same-device login = %v", err)
	}
}

func TestMaxActiveSessionsCountsDevices(t *testing.T) {
	ctx := context.Background()
	env := openAuthEnv(t)

	registered, err := env.svc.Register(ctx, input.Register{
		Username: "ali", Email: "ali@example.com", Password: "password1",
		DisplayName: "Ali", DeviceKey: "device-0",
	})
	if err != nil {
		t.Fatal(err)
	}

	for i := 1; i < constant.MaxActiveSessions; i++ {
		if _, err := env.svc.Login(ctx, input.Login{
			Login: "ali", Password: "password1", DeviceKey: "device-" + strconv.Itoa(i),
		}); err != nil {
			t.Fatal(err)
		}
	}

	device, err := repository.NewUserDevice(env.db).GetByDeviceKey(ctx, registered.User.ID, "device-0")
	if err != nil {
		t.Fatal(err)
	}
	now := env.svc.clock.Now()
	if _, err := repository.NewUserRefreshToken(env.db).Create(ctx, &model.UserRefreshToken{
		UserID: registered.User.ID, DeviceID: device.ID, TokenHash: "extra-live-row",
		CreatedAt: now, ExpiresAt: now.Add(time.Hour),
	}); err != nil {
		t.Fatal(err)
	}

	rows, err := repository.NewUserRefreshToken(env.db).CountActiveByUser(ctx, registered.User.ID, now)
	if err != nil || rows != int64(constant.MaxActiveSessions+1) {
		t.Fatalf("token rows = %d, %v", rows, err)
	}
	devices, err := repository.NewUserRefreshToken(env.db).CountActiveDevicesByUser(ctx, registered.User.ID, now)
	if err != nil || devices != int64(constant.MaxActiveSessions) {
		t.Fatalf("device count = %d, %v", devices, err)
	}

	if _, err := env.svc.Login(ctx, input.Login{
		Login: "ali", Password: "password1", DeviceKey: "device-extra",
	}); err != nil {
		t.Fatal(err)
	}

	listed, err := env.svc.ListSessions(ctx, input.ListSessions{UserID: registered.User.ID})
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != constant.MaxActiveSessions {
		t.Fatalf("sessions after cap login = %d", len(listed))
	}
}

func TestConcurrentRefreshLetsOneRotateWin(t *testing.T) {
	ctx := context.Background()
	env := openAuthEnv(t)
	registered, err := env.svc.Register(ctx, input.Register{
		Username: "ali", Email: "ali@example.com", Password: "password1",
		DisplayName: "Ali", DeviceKey: "phone-1",
	})
	if err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	results := make([]error, 2)
	wg.Add(2)
	for i := 0; i < 2; i++ {
		go func(i int) {
			defer wg.Done()
			_, results[i] = env.svc.Refresh(ctx, input.Refresh{RefreshToken: registered.RefreshToken})
		}(i)
	}
	wg.Wait()

	successes := 0
	for _, err := range results {
		if err == nil {
			successes++
			continue
		}
		if !errors.Is(err, errcore.New(ctx, errs.AuthInvalidTokenKey)) {
			t.Fatalf("refresh error = %v", err)
		}
	}
	if successes != 1 {
		t.Fatalf("successful rotates = %d, results = %v", successes, results)
	}
}

func TestDeviceRevokePublishesAndKicksThatDevice(t *testing.T) {
	ctx := context.Background()
	env := openAuthEnv(t)

	phone, err := env.svc.Register(ctx, input.Register{
		Username: "ali", Email: "ali@example.com", Password: "password1",
		DisplayName: "Ali", DeviceKey: "phone-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	laptop, err := env.svc.Login(ctx, input.Login{
		Login: "ali", Password: "password1", DeviceKey: "laptop-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	tablet, err := env.svc.Login(ctx, input.Login{
		Login: "ali", Password: "password1", DeviceKey: "tablet-1",
	})
	if err != nil {
		t.Fatal(err)
	}

	phoneID := mustDeviceID(t, env, phone.AccessToken)
	laptopID := mustDeviceID(t, env, laptop.AccessToken)
	tabletID := mustDeviceID(t, env, tablet.AccessToken)

	env.pub.devices = nil
	env.sessions.deviceKicks = nil
	if err := env.svc.LogoutSession(ctx, input.LogoutSession{
		UserID: phone.User.ID, DeviceID: phoneID, TargetID: laptopID,
	}); err != nil {
		t.Fatal(err)
	}
	assertDeviceRevoked(t, env, phone.User.ID, laptopID)
	if _, err := env.svc.Authenticate(ctx, input.Authenticate{AccessToken: laptop.AccessToken}); !errors.Is(err, errcore.New(ctx, errs.AuthInvalidTokenKey)) {
		t.Fatalf("laptop after session logout = %v", err)
	}
	if _, err := env.svc.Authenticate(ctx, input.Authenticate{AccessToken: phone.AccessToken}); err != nil {
		t.Fatal(err)
	}

	env.pub.devices = nil
	env.sessions.deviceKicks = nil
	if err := env.svc.LogoutOtherSessions(ctx, input.LogoutOtherSessions{
		UserID: phone.User.ID, SessionID: phone.SessionID,
	}); err != nil {
		t.Fatal(err)
	}
	assertDeviceRevoked(t, env, phone.User.ID, tabletID)
	if _, err := env.svc.Authenticate(ctx, input.Authenticate{AccessToken: tablet.AccessToken}); !errors.Is(err, errcore.New(ctx, errs.AuthInvalidTokenKey)) {
		t.Fatalf("tablet after logout others = %v", err)
	}

	other, err := env.svc.Login(ctx, input.Login{
		Login: "ali", Password: "password1", DeviceKey: "watch-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	otherID := mustDeviceID(t, env, other.AccessToken)

	env.pub.devices = nil
	env.sessions.deviceKicks = nil
	env.sessions.userKicks = nil
	if err := env.svc.ChangePassword(ctx, input.ChangePassword{
		UserID: phone.User.ID, SessionID: phone.SessionID,
		CurrentPassword: "password1", NewPassword: "password2",
	}); err != nil {
		t.Fatal(err)
	}
	assertDeviceRevoked(t, env, phone.User.ID, otherID)
	for _, kick := range env.sessions.kickedDevices() {
		if kick.device == phoneID {
			t.Fatal("password change disconnected the current device")
		}
	}
	if len(env.sessions.kickedUsers()) != 0 {
		t.Fatalf("password change kicked the whole user: %+v", env.sessions.kickedUsers())
	}
	if _, err := env.svc.Authenticate(ctx, input.Authenticate{AccessToken: phone.AccessToken}); err != nil {
		t.Fatalf("current device after password change = %v", err)
	}

	env.pub.devices = nil
	env.sessions.deviceKicks = nil
	if err := env.svc.Logout(ctx, input.Logout{UserID: phone.User.ID, SessionID: phone.SessionID}); err != nil {
		t.Fatal(err)
	}
	assertDeviceRevoked(t, env, phone.User.ID, phoneID)
}

func mustDeviceID(t *testing.T, env authEnv, access string) id.Device {
	t.Helper()
	identity, err := env.svc.Authenticate(context.Background(), input.Authenticate{AccessToken: access})
	if err != nil {
		t.Fatal(err)
	}
	return identity.DeviceID
}

func assertDeviceRevoked(t *testing.T, env authEnv, user id.User, device id.Device) {
	t.Helper()
	kicks := env.sessions.kickedDevices()
	found := false
	for _, kick := range kicks {
		if kick.user == user && kick.device == device {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("missing device kick for %d: %+v", device, kicks)
	}
	for _, event := range env.pub.snapshot() {
		if event.user == user && event.device == device && event.event.Name == constant.EventSessionRevoked {
			return
		}
	}
	t.Fatalf("missing session.revoked for device %d: %+v", device, env.pub.snapshot())
}

type authEnv struct {
	svc      *Service
	db       *database.DB
	pub      *recordingAuthPub
	sessions *recordingSessions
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
		Secret: strings.Repeat("k", 32), Issuer: "love",
		AccessTTL: time.Minute, RefreshTTL: time.Hour,
	})
	if err != nil {
		t.Fatal(err)
	}
	repo := Repository{
		User: UserRepos{
			UserRepository: repository.NewUser(db),
			Device:         repository.NewUserDevice(db),
			RefreshToken:   repository.NewUserRefreshToken(db),
			Settings:       repository.NewUserSettings(db),
			Presence:       repository.NewUserPresence(db),
		},
		Conversation: ConversationRepos{ConversationRepository: repository.NewConversation(db)},
		Member:       MemberRepos{MemberRepository: repository.NewMember(db)},
	}
	pub := &recordingAuthPub{}
	sessions := &recordingSessions{stubSessions: stubSessions{counts: map[id.User]int{}}}
	return authEnv{svc: NewService(Dependencies{
		Transactor: transactor,
		Repo:       repo,
		Clock:      timer.New(),
		Token:      signer,
		Pub:        pub,
		Events:     event.NewFactory(response.NewBuilder()),
		Sessions:   sessions,
		Log:        logger.Nop(),
	}), db: db, pub: pub, sessions: sessions}
}

//nolint:all // test file
package service

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/input"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/geoip"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/hashid"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/token"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/repository"
)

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
		DisplayName: "Ali", DeviceID: "phone-1", DeviceName: "Pixel",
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
		DisplayName: "Ali", DeviceID: "phone-2",
	}); !errors.Is(err, errcore.New(ctx, errs.UserAlreadyExistsKey)) {
		t.Fatalf("duplicate = %v", err)
	}

	if _, err := env.svc.Login(ctx, input.Login{
		Login: "ali", Password: "wrong-password", DeviceID: "phone-1",
	}); !errors.Is(err, errcore.New(ctx, errs.UserInvalidCredentialsKey)) {
		t.Fatalf("bad password = %v", err)
	}

	loggedIn, err := env.svc.Login(ctx, input.Login{
		Login: "ali@example.com", Password: "password1", DeviceID: "phone-1", DeviceName: "Pixel",
	})
	if err != nil {
		t.Fatal(err)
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
	if _, err := env.svc.Authenticate(ctx, input.Authenticate{AccessToken: loggedIn.AccessToken}); !errors.Is(err, errcore.New(ctx, errs.AuthInvalidTokenKey)) {
		t.Fatalf("old access after refresh = %v", err)
	}

	if _, err := env.svc.Refresh(ctx, input.Refresh{
		RefreshToken: loggedIn.RefreshToken,
	}); !errors.Is(err, errcore.New(ctx, errs.AuthInvalidTokenKey)) {
		t.Fatalf("reuse = %v", err)
	}
	if _, err := env.svc.Authenticate(ctx, input.Authenticate{AccessToken: refreshed.AccessToken}); !errors.Is(err, errcore.New(ctx, errs.AuthInvalidTokenKey)) {
		t.Fatalf("reuse should revoke sessions, got %v", err)
	}

	again, err := env.svc.Login(ctx, input.Login{
		Login: "ali", Password: "password1", DeviceID: "laptop-1",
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
		Login: "ali", Password: "password1", DeviceID: "laptop-1",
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
		DisplayName: "Ali", DeviceID: "phone-1", DeviceName: "Pixel",
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := env.svc.Login(ctx, input.Login{
		Login: "ali", Password: "password1", DeviceID: "phone-1", DeviceName: "Pixel 8",
	}); err != nil {
		t.Fatal(err)
	}

	var deviceCount int64
	if err := env.db.GORM(ctx).Model(&model.UserDevice{}).
		Where("user_id = ? AND client_id = ?", registered.User.ID, "phone-1").
		Count(&deviceCount).Error; err != nil {
		t.Fatal(err)
	}
	if deviceCount != 1 {
		t.Fatalf("device rows = %d", deviceCount)
	}
	device, err := repository.NewUserDevice(env.db).GetByClient(ctx, registered.User.ID, "phone-1")
	if err != nil {
		t.Fatal(err)
	}
	if device.Name == nil || *device.Name != "Pixel 8" {
		t.Fatalf("device name = %v", device.Name)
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
		DisplayName: "Bob", DeviceID: "phone-1", DeviceName: "Bob Phone",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := env.db.GORM(ctx).Model(&model.UserDevice{}).
		Where("client_id = ?", "phone-1").
		Count(&deviceCount).Error; err != nil {
		t.Fatal(err)
	}
	if deviceCount != 2 {
		t.Fatalf("shared client_id rows = %d", deviceCount)
	}
	if _, err := repository.NewUserDevice(env.db).GetByClient(ctx, other.User.ID, "phone-1"); err != nil {
		t.Fatal(err)
	}

	cols := tableColumns(t, env, "user_refresh_tokens")
	if _, ok := cols["last_used_at"]; ok {
		t.Fatal("last_used_at should be dropped")
	}
	if _, ok := cols["device_name"]; ok {
		t.Fatal("device_name should be dropped")
	}

	loggedIn, err := env.svc.Login(ctx, input.Login{
		Login: "ali", Password: "password1", DeviceID: "phone-1", DeviceName: "Pixel 8",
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

func TestAuthDeviceLocation(t *testing.T) {
	ctx := context.Background()
	env := openAuthEnv(t)
	env.locator.byIP["203.0.113.10"] = "Berlin, Germany"
	env.locator.byIP["203.0.113.20"] = "Paris, France"

	registered, err := env.svc.Register(ctx, input.Register{
		Username: "ali", Email: "ali@example.com", Password: "password1",
		DisplayName: "Ali", DeviceID: "phone-1", DeviceName: "Pixel",
		IP: "203.0.113.10",
	})
	if err != nil {
		t.Fatal(err)
	}
	device, err := repository.NewUserDevice(env.db).GetByClient(ctx, registered.User.ID, "phone-1")
	if err != nil {
		t.Fatal(err)
	}
	if device.LastIP == nil || *device.LastIP != "203.0.113.10" {
		t.Fatalf("last_ip = %v", device.LastIP)
	}
	if device.LastLocation == nil || *device.LastLocation != "Berlin, Germany" {
		t.Fatalf("last_location = %v", device.LastLocation)
	}

	if _, err := env.svc.Login(ctx, input.Login{
		Login: "ali", Password: "password1", DeviceID: "phone-1", DeviceName: "Pixel",
		IP: "203.0.113.20",
	}); err != nil {
		t.Fatal(err)
	}
	device, err = repository.NewUserDevice(env.db).GetByClient(ctx, registered.User.ID, "phone-1")
	if err != nil {
		t.Fatal(err)
	}
	if device.LastIP == nil || *device.LastIP != "203.0.113.20" {
		t.Fatalf("overwritten last_ip = %v", device.LastIP)
	}
	if device.LastLocation == nil || *device.LastLocation != "Paris, France" {
		t.Fatalf("overwritten last_location = %v", device.LastLocation)
	}

	if _, err := env.svc.Login(ctx, input.Login{
		Login: "ali", Password: "password1", DeviceID: "phone-1", DeviceName: "Pixel",
		IP: "127.0.0.1",
	}); err != nil {
		t.Fatal(err)
	}
	device, err = repository.NewUserDevice(env.db).GetByClient(ctx, registered.User.ID, "phone-1")
	if err != nil {
		t.Fatal(err)
	}
	if device.LastLocation != nil {
		t.Fatalf("private last_location = %v", device.LastLocation)
	}

	nop := openAuthEnvWith(t, geoip.Nop())
	registeredNop, err := nop.svc.Register(ctx, input.Register{
		Username: "nop", Email: "nop@example.com", Password: "password1",
		DisplayName: "Nop", DeviceID: "phone-1", IP: "203.0.113.10",
	})
	if err != nil {
		t.Fatal(err)
	}
	nopDevice, err := repository.NewUserDevice(nop.db).GetByClient(ctx, registeredNop.User.ID, "phone-1")
	if err != nil {
		t.Fatal(err)
	}
	if nopDevice.LastIP == nil || *nopDevice.LastIP != "203.0.113.10" {
		t.Fatalf("nop last_ip = %v", nopDevice.LastIP)
	}
	if nopDevice.LastLocation != nil {
		t.Fatalf("nop last_location = %v", nopDevice.LastLocation)
	}
}

type fakeLocator struct {
	byIP map[string]string
}

func (f fakeLocator) Locate(ip net.IP) (string, bool) {
	if ip == nil || ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
		return "", false
	}
	location, ok := f.byIP[ip.String()]
	return location, ok
}

type authEnv struct {
	svc     *Service
	db      *database.DB
	locator fakeLocator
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
	return openAuthEnvWith(t, fakeLocator{byIP: map[string]string{}})
}

func openAuthEnvWith(t *testing.T, locator geoip.Locator) authEnv {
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
		},
		Conversation: ConversationRepos{ConversationRepository: repository.NewConversation(db)},
		Member:       MemberRepos{MemberRepository: repository.NewMember(db)},
	}
	env := authEnv{svc: NewService(Dependencies{
		Transactor: transactor,
		Repo:       repo,
		Clock:      timer.New(),
		Token:      signer,
		RefreshTTL: time.Hour,
		Locator:    locator,
	}), db: db}
	if fake, ok := locator.(fakeLocator); ok {
		env.locator = fake
	}
	return env
}

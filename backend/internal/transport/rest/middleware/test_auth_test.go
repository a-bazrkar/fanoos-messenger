//nolint:all // test file
package middleware

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain/input"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/event"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/database"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/subscription"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/token"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/repository"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/service"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/service/cache"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/transport/response"
	"github.com/gin-gonic/gin"
)

type nopPublisher struct{}

func (nopPublisher) PublishEvent([]id.User, event.Event)                    {}
func (nopPublisher) PublishEventToSession(id.User, id.Session, event.Event) {}
func (nopPublisher) PublishEventToConns([]string, event.Event)              {}

type stubSessions struct{}

func (stubSessions) Disconnect(id.User)                    {}
func (stubSessions) DisconnectSession(id.User, id.Session) {}
func (stubSessions) IsOnline(id.User) bool                 { return false }
func (stubSessions) ConnCount(id.User) int                 { return 0 }
func (stubSessions) HasConn(id.User, string) bool          { return false }
func (stubSessions) CheckOnlineStatus(users []id.User) map[id.User]bool {
	out := make(map[id.User]bool, len(users))
	for _, user := range users {
		out[user] = false
	}
	return out
}

func TestAuthRejectsMissingAndRevokedTokens(t *testing.T) {
	svc, access := authFixture(t)
	r := gin.New()
	r.Use(Errors(logger.Nop()))
	r.GET("/me", Auth(svc), func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	missing := httptest.NewRecorder()
	r.ServeHTTP(missing, httptest.NewRequest(http.MethodGet, "/me", nil))
	if missing.Code != http.StatusUnauthorized {
		t.Fatalf("missing status = %d body = %s", missing.Code, missing.Body.String())
	}

	okReq := httptest.NewRequest(http.MethodGet, "/me", nil)
	okReq.Header.Set("Authorization", "Bearer "+access)
	ok := httptest.NewRecorder()
	r.ServeHTTP(ok, okReq)
	if ok.Code != http.StatusNoContent {
		t.Fatalf("ok status = %d body = %s", ok.Code, ok.Body.String())
	}

	identity, err := svc.Authenticate(context.Background(), input.Authenticate{AccessToken: access})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Logout(context.Background(), identity.UserID, identity.SessionID); err != nil {
		t.Fatal(err)
	}

	revokedReq := httptest.NewRequest(http.MethodGet, "/me", nil)
	revokedReq.Header.Set("Authorization", "Bearer "+access)
	revoked := httptest.NewRecorder()
	r.ServeHTTP(revoked, revokedReq)
	if revoked.Code != http.StatusUnauthorized {
		t.Fatalf("revoked status = %d body = %s", revoked.Code, revoked.Body.String())
	}
}

func authFixture(t *testing.T) (*service.Service, string) {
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
	mig, err := database.NewMigrator(db, filepath.Join("..", "..", "..", "..", "migration"))
	if err != nil {
		t.Fatal(err)
	}
	if err := mig.Up(ctx, 0); err != nil {
		t.Fatal(err)
	}
	signer, err := token.New(token.Config{
		Keys:      "test:" + base64.StdEncoding.EncodeToString([]byte(strings.Repeat("k", 32))),
		ActiveKID: "test", Issuer: "love",
		AccessTTL: time.Minute, RefreshTTL: time.Hour, RefreshReuseGrace: 10 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	svc := service.NewService(service.Dependencies{
		Transactor: transactor,
		Repo: service.Repository{
			User: service.UserRepos{
				UserRepository: repository.NewUser(db),
				Session: service.SessionRepos{
					UserSessionRepository: repository.NewUserSession(db),
					Token:                 repository.NewUserSessionToken(db),
					Log:                   repository.NewUserSessionLog(db),
				},
				Settings: repository.NewUserSettings(db),
				Presence: repository.NewUserPresence(db),
			},
			Conversation: service.ConversationRepos{ConversationRepository: repository.NewConversation(db)},
			Member:       service.MemberRepos{MemberRepository: repository.NewMember(db)},
		},
		Clock: timer.New(),
		Token: signer,
		Policy: service.Policy{
			MaxActive: 10, StoreIP: true, StoreCountry: true, StoreCity: true, ReuseDetection: true,
			SessionLogging: true, SessionLogEvents: constant.DefaultSessionLogEvents(),
		},
		Pub:      nopPublisher{},
		Events:   event.NewFactory(response.NewBuilder()),
		Sessions: stubSessions{},
		Watchers: subscription.New[id.User, domain.WatchAccess](200),
		Cache:    service.Caches{Revoked: cache.NewRevoked(time.Minute, timer.New().Now)},
		Log:      logger.Nop(),
	})
	registered, err := svc.Register(ctx, input.Register{
		Username: "ali", Email: "ali@example.com", Password: "password1",
		DisplayName: "Ali", SessionKey: "phone-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	return svc, registered.AccessToken
}

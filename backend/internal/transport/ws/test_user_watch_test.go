//nolint:all // test file
package ws_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/domain"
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
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/subscription"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/token"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/validation"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/websocket"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/repository"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/rules"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/service"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/service/cache"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/transport/response"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/transport/ws"
	wshandler "github.com/a-bazrkar/fanoos-messenger/backend/internal/transport/ws/handler"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/transport/ws/publisher"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/transport/ws/session"
	gorillaws "github.com/gorilla/websocket"
)

func TestMain(m *testing.M) {
	if err := hashid.Init(hashid.Config{
		Salt:      "ws-watch-test-salt",
		MinLength: 10,
		Alphabet:  "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890",
	}); err != nil {
		panic(err)
	}
	errcore.MustRegisterCategories(errs.Categories()...)
	errcore.MustLoad(errs.Catalogs()...)
	os.Exit(m.Run())
}

type wsWatchEnv struct {
	httpSrv  *httptest.Server
	hub      *websocket.Hub
	socket   *websocket.Server
	svc      *service.Service
	handler  *wshandler.Handler
	watchers *subscription.Registry[id.User, domain.WatchAccess]
}

func startWSWatchEnv(t *testing.T, maxPerConn int, onDisconnectHook func(connID string)) *wsWatchEnv {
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

	mig, err := database.NewMigrator(db, filepath.Join("..", "..", "..", "migration"))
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

	hub, err := websocket.NewHub(websocket.DefaultConfig(), logger.Nop(), websocket.Keys{
		InvalidMessage:  errs.WebsocketInvalidMessageKey,
		MethodNotFound:  errs.WebsocketMethodNotFoundKey,
		ConnectionLimit: errs.WebsocketConnectionLimitKey,
		Unauthorized:    errs.AuthUnauthorizedKey,
		Forbidden:       errs.AuthForbiddenKey,
		TokenExpired:    errs.AuthTokenExpiredKey,
		InvalidInput:    errs.ValidationInvalidInputKey,
		MissingField:    errs.ValidationMissingFieldKey,
		RateLimited:     errs.RateLimitExceededKey,
		Unavailable:     errs.ExternalServiceUnavailableKey,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = hub.Close(shutdownCtx)
	})

	clock := timer.New()
	watchers := subscription.New[id.User, domain.WatchAccess](maxPerConn)
	builder := response.NewBuilder()
	repo := service.Repository{
		User: service.UserRepos{
			UserRepository: repository.NewUser(db),
			Session: service.SessionRepos{
				UserSessionRepository: repository.NewUserSession(db),
				Token:                 repository.NewUserSessionToken(db),
				Log:                   repository.NewUserSessionLog(db),
			},
			Friendship: repository.NewUserFriendship(db),
			Block:      repository.NewUserBlock(db),
			Settings:   repository.NewUserSettings(db),
			Presence:   repository.NewUserPresence(db),
		},
		Conversation: service.ConversationRepos{ConversationRepository: repository.NewConversation(db)},
		Member:       service.MemberRepos{MemberRepository: repository.NewMember(db)},
	}

	svc := service.NewService(service.Dependencies{
		Transactor: transactor,
		Repo:       repo,
		Clock:      clock,
		Token:      signer,
		Policy: service.Policy{
			MaxActive: 10, StoreIP: true, StoreCountry: true, StoreCity: true, ReuseDetection: true,
			SessionLogging: true, SessionLogEvents: constant.DefaultSessionLogEvents(), LogRetention: 720 * time.Hour,
		},
		Pub:      publisher.New(hub),
		Events:   event.NewFactory(builder),
		Sessions: session.NewManager(hub),
		Watchers: watchers,
		Cache: service.Caches{
			Revoked: cache.NewRevoked(time.Minute, clock.Now),
		},
		Log: logger.Nop(),
	})

	validator := validation.New(errs.ValidationInvalidInputKey)
	if err := rules.RegisterRules(validator); err != nil {
		t.Fatal(err)
	}
	h := wshandler.NewHandler(validator, svc, builder)

	auth := func(r *http.Request) (websocket.Identity, error) {
		uid, err := strconv.ParseInt(r.URL.Query().Get("uid"), 10, 64)
		if err != nil || uid <= 0 {
			return websocket.Identity{}, errcore.New(r.Context(), errs.AuthUnauthorizedKey)
		}
		return websocket.Identity{UserID: websocket.UserID(uid)}, nil
	}

	socket, err := websocket.NewServer(hub, logger.Nop(), auth,
		websocket.WithOnConnect(func(ctx context.Context, conn *websocket.Conn) error {
			return svc.HandleConnect(ctx, id.User(conn.UserID().Int64()))
		}),
		websocket.WithOnDisconnect(func(ctx context.Context, conn *websocket.Conn) {
			_ = svc.HandleDisconnect(ctx, id.User(conn.UserID().Int64()), conn.ID())
			if onDisconnectHook != nil {
				onDisconnectHook(conn.ID())
			}
		}),
	)
	if err != nil {
		t.Fatal(err)
	}
	ws.SetupRoutes(socket, h, logger.Nop())

	httpSrv := httptest.NewServer(socket)
	t.Cleanup(httpSrv.Close)

	return &wsWatchEnv{
		httpSrv:  httpSrv,
		hub:      hub,
		socket:   socket,
		svc:      svc,
		handler:  h,
		watchers: watchers,
	}
}

func (e *wsWatchEnv) register(t *testing.T, username string) model.User {
	t.Helper()
	res, err := e.svc.Register(context.Background(), input.Register{
		Username: username, Email: username + "@example.com", Password: "password1",
		DisplayName: username,
		Client:      input.Client{SessionKey: username + "-sess"},
	})
	if err != nil {
		t.Fatal(err)
	}
	return res.User
}

func (e *wsWatchEnv) dial(t *testing.T, userID id.User) *gorillaws.Conn {
	t.Helper()
	url := "ws" + strings.TrimPrefix(e.httpSrv.URL, "http") + fmt.Sprintf("?uid=%d", userID.Int64())
	conn, _, err := gorillaws.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func encodeUserID(t *testing.T, userID id.User) string {
	t.Helper()
	raw, err := userID.MarshalText()
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func writeJSON(t *testing.T, conn *gorillaws.Conn, payload string) {
	t.Helper()
	if err := conn.SetWriteDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if err := conn.WriteMessage(gorillaws.TextMessage, []byte(payload)); err != nil {
		t.Fatal(err)
	}
}

func readJSON(t *testing.T, conn *gorillaws.Conn) map[string]any {
	t.Helper()
	if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatal(err)
	}
	_, data, err := conn.ReadMessage()
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func expectQuiet(t *testing.T, conn *gorillaws.Conn) {
	t.Helper()
	writeJSON(t, conn, `{"type":"ping","id":"quiet"}`)
	got := readJSON(t, conn)
	if got["type"] != "ping" || got["id"] != "quiet" {
		t.Fatalf("unexpected frame %#v", got)
	}
}

func waitUntil(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("timed out waiting for condition")
}

func TestWSUserWatchEndpointsPerConnDeliveryAndPrivacyDowngrade(t *testing.T) {
	env := startWSWatchEnv(t, 1, nil)
	viewer := env.register(t, "viewer")
	target := env.register(t, "target")
	extra := env.register(t, "extra")
	targetHash := encodeUserID(t, target.ID)
	extraHash := encodeUserID(t, extra.ID)

	// Open two tabs for the same viewer; only tab1 subscribes to target.
	tab1 := env.dial(t, viewer.ID)
	tab2 := env.dial(t, viewer.ID)
	waitUntil(t, func() bool { return env.hub.UserConnCount(websocket.UserID(viewer.ID)) == 2 })

	// Invalid hashid -> validation.invalid_input.
	writeJSON(t, tab1, `{"type":"user.watch.add","id":"bad-1","data":{"user_ids":["not-a-hash"]}}`)
	got := readJSON(t, tab1)
	errObj, _ := got["error"].(map[string]any)
	if got["type"] != "error" || errObj["key"] != "validation.invalid_input" {
		t.Fatalf("bad hashid reply = %#v", got)
	}

	// Add tab1 to target -> receives count, limit, and initial offline snapshot.
	writeJSON(t, tab1, fmt.Sprintf(`{"type":"user.watch.add","id":"sub-1","data":{"user_ids":[%q]}}`, targetHash))
	got = readJSON(t, tab1)
	dataObj, _ := got["data"].(map[string]any)
	items, _ := dataObj["items"].([]any)
	if got["type"] != "user.watch.add" || dataObj["count"] != float64(1) || dataObj["limit"] != float64(1) || len(items) != 1 {
		t.Fatalf("add reply = %#v", got)
	}
	firstItem, _ := items[0].(map[string]any)
	if firstItem["user_id"] != targetHash || firstItem["status"] != "offline" {
		t.Fatalf("snapshot item = %#v", firstItem)
	}

	// Re-adding an already watched user returns no new items.
	writeJSON(t, tab1, fmt.Sprintf(`{"type":"user.watch.add","id":"readd-1","data":{"user_ids":[%q]}}`, targetHash))
	got = readJSON(t, tab1)
	dataObj, _ = got["data"].(map[string]any)
	items, _ = dataObj["items"].([]any)
	if got["type"] != "user.watch.add" || dataObj["count"] != float64(1) || len(items) != 0 {
		t.Fatalf("re-add reply = %#v", got)
	}

	// Exceeding cap -> user.watch_limit_exceeded.
	writeJSON(t, tab1, fmt.Sprintf(`{"type":"user.watch.add","id":"lim-1","data":{"user_ids":[%q]}}`, extraHash))
	got = readJSON(t, tab1)
	errObj, _ = got["error"].(map[string]any)
	if got["type"] != "error" || errObj["key"] != "user.watch_limit_exceeded" {
		t.Fatalf("limit reply = %#v", got)
	}

	// Set at cap can swap the watched user.
	writeJSON(t, tab1, fmt.Sprintf(`{"type":"user.watch.set","id":"set-1","data":{"user_ids":[%q]}}`, extraHash))
	got = readJSON(t, tab1)
	dataObj, _ = got["data"].(map[string]any)
	items, _ = dataObj["items"].([]any)
	if got["type"] != "user.watch.set" || dataObj["count"] != float64(1) || len(items) != 1 {
		t.Fatalf("set swap reply = %#v", got)
	}
	writeJSON(t, tab1, fmt.Sprintf(`{"type":"user.watch.set","id":"set-2","data":{"user_ids":[%q]}}`, targetHash))
	got = readJSON(t, tab1)
	dataObj, _ = got["data"].(map[string]any)
	if got["type"] != "user.watch.set" || dataObj["count"] != float64(1) {
		t.Fatalf("set restore reply = %#v", got)
	}

	// user.watch.get returns exact watched user_ids for tab1 and empty for tab2.
	writeJSON(t, tab1, `{"type":"user.watch.get","id":"list-1"}`)
	got = readJSON(t, tab1)
	dataObj, _ = got["data"].(map[string]any)
	userIDs, _ := dataObj["user_ids"].([]any)
	if dataObj["count"] != float64(1) || len(userIDs) != 1 || userIDs[0] != targetHash {
		t.Fatalf("tab1 list = %#v", got)
	}
	writeJSON(t, tab2, `{"type":"user.watch.get","id":"list-2"}`)
	got = readJSON(t, tab2)
	dataObj, _ = got["data"].(map[string]any)
	userIDs, _ = dataObj["user_ids"].([]any)
	if dataObj["count"] != float64(0) || len(userIDs) != 0 {
		t.Fatalf("tab2 list = %#v", got)
	}

	// Target connects -> tab1 gets online, tab2 stays quiet (per-connection delivery).
	targetConn := env.dial(t, target.ID)
	got = readJSON(t, tab1)
	dataObj, _ = got["data"].(map[string]any)
	if got["type"] != "user.presence_changed" || dataObj["user_id"] != targetHash || dataObj["status"] != "online" {
		t.Fatalf("tab1 online event = %#v", got)
	}
	expectQuiet(t, tab2)

	// Target switches presence_visibility to nobody -> tab1 immediately receives status: null.
	nobody := constant.VisibilityNobody
	if _, err := env.svc.UpdateSettings(context.Background(), input.UpdateSettings{
		UserID: target.ID, PresenceVisibility: &nobody,
	}); err != nil {
		t.Fatal(err)
	}
	got = readJSON(t, tab1)
	dataObj, _ = got["data"].(map[string]any)
	if got["type"] != "user.presence_changed" || dataObj["user_id"] != targetHash || dataObj["status"] != nil {
		t.Fatalf("tab1 downgrade event = %#v", got)
	}

	// Empty user.watch.set clears tab1's subscriptions.
	writeJSON(t, tab1, `{"type":"user.watch.set","id":"clr-1","data":{"user_ids":[]}}`)
	got = readJSON(t, tab1)
	dataObj, _ = got["data"].(map[string]any)
	items, _ = dataObj["items"].([]any)
	if got["type"] != "user.watch.set" || dataObj["count"] != float64(0) || dataObj["limit"] != float64(1) || len(items) != 0 {
		t.Fatalf("clear reply = %#v", got)
	}
	if len(env.watchers.MatchingConns(target.ID, nil)) != 0 {
		t.Fatalf("watchers remained after clear")
	}
	_ = targetConn.Close()
}

func TestWSUserSubscribeLateHandlerRacingClosingConnection(t *testing.T) {
	entered := make(chan struct{})
	release := make(chan struct{})
	disconnected := make(chan struct{}, 1)

	env := startWSWatchEnv(t, 10, func(string) {
		select {
		case disconnected <- struct{}{}:
		default:
		}
	})
	viewer := env.register(t, "viewer")
	target := env.register(t, "target")
	targetHash := encodeUserID(t, target.ID)

	env.socket.Router().Handle("user.watch.add", func(c *websocket.Context) (any, error) {
		close(entered)
		<-release
		return env.handler.AddWatchedUsers(c)
	})

	viewerConn := env.dial(t, viewer.ID)
	writeJSON(t, viewerConn, fmt.Sprintf(`{"type":"user.watch.add","id":"late-1","data":{"user_ids":[%q]}}`, targetHash))

	select {
	case <-entered:
	case <-time.After(2 * time.Second):
		t.Fatal("late subscribe handler did not start")
	}

	_ = viewerConn.Close()
	select {
	case <-disconnected:
	case <-time.After(2 * time.Second):
		t.Fatal("onDisconnect did not run while handler was paused")
	}

	close(release)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := env.hub.Close(ctx); err != nil {
		t.Fatal(err)
	}

	if conns := env.watchers.MatchingConns(target.ID, nil); len(conns) != 0 {
		t.Fatalf("late handler leaked conn after disconnect: %v", conns)
	}
}

func TestWSUserSubscribeCloseRaceStress(t *testing.T) {
	env := startWSWatchEnv(t, 50, nil)
	target := env.register(t, "target")
	targetHash := encodeUserID(t, target.ID)

	const clients = 24
	viewers := make([]model.User, clients)
	for i := range clients {
		viewers[i] = env.register(t, fmt.Sprintf("viewer%d", i))
	}

	var wg sync.WaitGroup
	for i := range clients {
		wg.Add(1)
		go func(u model.User) {
			defer wg.Done()
			url := "ws" + strings.TrimPrefix(env.httpSrv.URL, "http") + fmt.Sprintf("?uid=%d", u.ID.Int64())
			conn, _, err := gorillaws.DefaultDialer.Dial(url, nil)
			if err != nil {
				return
			}
			done := make(chan struct{})
			go func() {
				defer close(done)
				payload := []byte(fmt.Sprintf(`{"type":"user.watch.add","data":{"user_ids":[%q]}}`, targetHash))
				for range 5 {
					if err := conn.WriteMessage(gorillaws.TextMessage, payload); err != nil {
						return
					}
				}
			}()
			time.Sleep(time.Millisecond)
			_ = conn.Close()
			<-done
		}(viewers[i])
	}
	wg.Wait()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := env.hub.Close(ctx); err != nil {
		t.Fatal(err)
	}

	if conns := env.watchers.MatchingConns(target.ID, nil); len(conns) != 0 {
		t.Fatalf("stress race leaked conns: %v", conns)
	}
}

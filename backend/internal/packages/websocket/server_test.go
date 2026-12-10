//nolint:all // test file
package websocket_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	mwws "github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/middleware/ws"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/websocket"
	gorillaws "github.com/gorilla/websocket"
)

func TestServerFramesRoomsAndShutdown(t *testing.T) {
	var hub *websocket.Hub
	httpSrv, hub, srv := startServer(t, websocket.DefaultConfig(), nil, websocket.WithOnConnect(func(_ context.Context, conn *websocket.Conn) error {
		if conn.UserID() == 7 {
			return hub.Join(conn.ID(), websocket.RoomOf("conversation", 5))
		}
		return nil
	}), websocket.WithAuthorizer(func(_ context.Context, userID int64, room websocket.Room) error {
		if userID == 8 && room == websocket.RoomOf("conversation", 5) {
			return nil
		}
		return errcore.New(nil, errs.AuthForbiddenKey)
	}))
	srv.Router().Handle("echo", func(c *websocket.Context) (any, error) {
		var body map[string]any
		if err := c.Bind(&body); err != nil {
			return nil, err
		}
		return body, nil
	})
	srv.Router().Handle("fail", func(c *websocket.Context) (any, error) {
		return nil, errcore.New(c, errs.MessageSendFailedKey)
	})
	srv.Router().Handle("boom", func(*websocket.Context) (any, error) {
		panic("secret-boom")
	})
	srv.Router().Handle("kick", func(c *websocket.Context) (any, error) {
		return nil, errcore.New(c, errs.AuthUnauthorizedKey)
	})
	srv.Router().Handle("tick", func(*websocket.Context) (any, error) {
		return map[string]bool{"ok": true}, nil
	}, mwws.RateLimit(websocket.Limit{Rate: 0.01, Burst: 1}))

	owner := dial(t, httpSrv.URL, "uid=7")
	ready(t, owner)
	member := dial(t, httpSrv.URL, "uid=8")
	ready(t, member)

	writeFrame(t, owner, `{"type":"echo","data":{"n":1}}`)
	writeFrame(t, owner, `{"type":"echo","id":"e1","data":{"n":1}}`)
	got := readFrame(t, owner)
	if got["type"] != "echo" || got["id"] != "e1" {
		t.Fatalf("echo = %#v", got)
	}

	writeFrame(t, owner, `{"type":"fail","id":"f1"}`)
	got = readFrame(t, owner)
	if got["type"] != "error" || got["id"] != "f1" {
		t.Fatalf("fail = %#v", got)
	}
	errObj, _ := got["error"].(map[string]any)
	if errObj["key"] != "internal.unexpected_error" || errObj["message"] != "An unexpected error occurred" {
		t.Fatalf("error = %#v", got["error"])
	}

	writeFrame(t, owner, `{"type":"not-a-real-method","id":"u1"}`)
	got = readFrame(t, owner)
	errObj, _ = got["error"].(map[string]any)
	if got["type"] != "error" || errObj["key"] != "websocket.method_not_found" {
		t.Fatalf("unknown = %#v", got)
	}

	writeFrame(t, owner, `{"type":"boom","id":"b1"}`)
	got = readFrame(t, owner)
	raw, _ := json.Marshal(got)
	if strings.Contains(string(raw), "secret-boom") {
		t.Fatalf("panic leaked: %s", raw)
	}
	errObj, _ = got["error"].(map[string]any)
	if errObj["key"] != "internal.unexpected_error" {
		t.Fatalf("panic = %#v", got)
	}
	writeFrame(t, owner, `{"type":"ping","id":"p1"}`)
	got = readFrame(t, owner)
	if got["type"] != "ping" || got["id"] != "p1" {
		t.Fatalf("ping after panic = %#v", got)
	}

	writeFrame(t, owner, `{"type":"tick","id":"t1"}`)
	if readFrame(t, owner)["type"] != "tick" {
		t.Fatal("first tick failed")
	}
	writeFrame(t, owner, `{"type":"tick","id":"t2"}`)
	got = readFrame(t, owner)
	errObj, _ = got["error"].(map[string]any)
	wait, _ := errObj["retry_after_ms"].(float64)
	if errObj["key"] != "rate_limit.exceeded" || errObj["retryable"] != true || wait < 1000 {
		t.Fatalf("rate limit = %#v", got)
	}

	hub.PublishRoom(websocket.RoomOf("conversation", 5), websocket.Event{Type: "message.created", Data: map[string]int{"n": 9}})
	got = readFrame(t, owner)
	if got["type"] != "message.created" {
		t.Fatalf("owner push = %#v", got)
	}
	expectQuiet(t, member)

	writeFrame(t, member, `{"type":"room.join","id":"j1","data":{"room":"conversation:5"}}`)
	got = readFrame(t, member)
	if got["type"] != "room.join" || got["id"] != "j1" {
		t.Fatalf("join = %#v", got)
	}
	hub.PublishRoom(websocket.RoomOf("conversation", 5), websocket.Event{Type: "message.created", Data: map[string]int{"n": 2}})
	if readFrame(t, member)["type"] != "message.created" {
		t.Fatal("joined member missed the room")
	}
	if readFrame(t, owner)["type"] != "message.created" {
		t.Fatal("owner missed the room")
	}

	writeFrame(t, owner, `{"type":"room.join","id":"j2","data":{"room":"conversation:5"}}`)
	got = readFrame(t, owner)
	errObj, _ = got["error"].(map[string]any)
	if errObj["key"] != "auth.forbidden" {
		t.Fatalf("join denied = %#v", got)
	}

	hub.PublishUser(7, websocket.Event{Type: "typing.start"})
	if readFrame(t, owner)["type"] != "typing.start" {
		t.Fatal("typing missed the user")
	}
	expectQuiet(t, member)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := hub.Close(ctx); err != nil {
		t.Fatal(err)
	}
	got = readFrame(t, owner)
	if got["type"] != "connection.closing" {
		t.Fatalf("shutdown = %#v", got)
	}
	code := readClose(t, owner)
	if code != gorillaws.CloseNormalClosure {
		t.Fatalf("close code = %d", code)
	}
}

func TestAuthCloseAndHTTPRejections(t *testing.T) {
	httpSrv, _, srv := startServer(t, websocket.DefaultConfig(), func(r *http.Request) (websocket.Identity, error) {
		if r.URL.Query().Get("fail") == "1" {
			return websocket.Identity{}, errcore.New(r.Context(), errs.AuthUnauthorizedKey)
		}
		return websocket.Identity{UserID: 3}, nil
	})
	srv.Router().Handle("kick", func(c *websocket.Context) (any, error) {
		return nil, errcore.New(c, errs.AuthUnauthorizedKey)
	})

	resp := getOrigin(t, httpSrv.URL+"?fail=1", "")
	if resp.StatusCode != http.StatusUnauthorized || !strings.Contains(resp.Body, `"key":"auth.unauthorized"`) {
		t.Fatalf("auth = %d %s", resp.StatusCode, resp.Body)
	}
	resp = getOrigin(t, httpSrv.URL, "https://evil.example")
	if resp.StatusCode != http.StatusForbidden || !strings.Contains(resp.Body, `"key":"auth.forbidden"`) {
		t.Fatalf("origin = %d %s", resp.StatusCode, resp.Body)
	}

	conn := dial(t, httpSrv.URL, "")
	writeFrame(t, conn, `{"type":"kick","id":"k1"}`)
	if code := readClose(t, conn); code != 4401 {
		t.Fatalf("close code = %d", code)
	}
}

func TestConnectionLimitAndTokenExpiry(t *testing.T) {
	cfg := websocket.DefaultConfig()
	cfg.MaxConnsPerUser = 1
	cfg.PingPeriod = 20 * time.Millisecond
	cfg.PongWait = time.Second
	cfg.WriteWait = 100 * time.Millisecond
	httpSrv, hub, _ := startServer(t, cfg, func(r *http.Request) (websocket.Identity, error) {
		id, _ := strconv.ParseInt(r.URL.Query().Get("uid"), 10, 64)
		if id == 0 {
			id = 4
		}
		identity := websocket.Identity{UserID: id}
		if r.URL.Query().Get("exp") == "1" {
			identity.ExpiresAt = time.Now().Add(30 * time.Millisecond)
		}
		return identity, nil
	})

	hold := dial(t, httpSrv.URL, "uid=4")
	waitCount(t, hub, 1)
	resp := getOrigin(t, httpSrv.URL+"?uid=4", "")
	if resp.StatusCode != http.StatusServiceUnavailable || !strings.Contains(resp.Body, `"key":"websocket.connection_limit"`) {
		t.Fatalf("limit = %d %s", resp.StatusCode, resp.Body)
	}
	_ = hold.Close()

	expiring := dial(t, httpSrv.URL, "uid=5&exp=1")
	if code := readClose(t, expiring); code != 4401 {
		t.Fatalf("expiry close = %d", code)
	}
}

func TestAllowedOrigin(t *testing.T) {
	cfg := websocket.DefaultConfig()
	cfg.AllowedOrigins = []string{"https://app.example"}
	httpSrv, _, _ := startServer(t, cfg, nil)

	conn, _, err := gorillaws.DefaultDialer.Dial(wsURL(httpSrv.URL), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	header := http.Header{"Origin": []string{"https://app.example"}}
	allowed, _, err := gorillaws.DefaultDialer.Dial(wsURL(httpSrv.URL), header)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = allowed.Close() })

	_, resp, err := gorillaws.DefaultDialer.Dial(wsURL(httpSrv.URL), http.Header{"Origin": []string{"https://evil.example"}})
	if err == nil {
		t.Fatal("evil origin was accepted")
	}
	if resp == nil || resp.StatusCode != http.StatusForbidden {
		t.Fatalf("evil status = %v err = %v", resp, err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(body), "auth.forbidden") {
		t.Fatalf("body = %s", body)
	}
}

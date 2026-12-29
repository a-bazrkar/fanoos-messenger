//nolint:all // test file
package websocket_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/hashid"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/websocket"
	gorillaws "github.com/gorilla/websocket"
)

func TestFrameRateClosesConnection(t *testing.T) {
	cfg := websocket.DefaultConfig()
	cfg.FrameRate = 0.01
	cfg.FrameBurst = 1
	httpSrv, _, _ := startServer(t, cfg, nil)
	conn := dial(t, httpSrv.URL, "")
	writeFrame(t, conn, `{"type":"ping","id":"1"}`)
	if readFrame(t, conn)["type"] != "ping" {
		t.Fatal("first frame was limited")
	}
	writeFrame(t, conn, `{"type":"ping","id":"2"}`)
	_ = conn.SetReadDeadline(time.Now().Add(time.Second))
	_, data, err := conn.ReadMessage()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "rate_limit.exceeded") {
		t.Fatalf("limited frame = %s", data)
	}
	if code := readClose(t, conn); code == 0 {
		t.Fatal("frame limit left the socket open")
	}
}

func TestBadFramesStayOpen(t *testing.T) {
	httpSrv, _, _ := startServer(t, websocket.DefaultConfig(), nil)
	conn := dial(t, httpSrv.URL, "")
	ready(t, conn)

	long := strings.Repeat("a", 128+1)
	frames := [][]byte{
		nil,
		[]byte("{"),
		[]byte(`{"type":"bad name","id":"1"}`),
		[]byte("{\"type\":\"bad\nname\",\"id\":\"1\"}"),
		[]byte(`{"type":"` + long + `","id":"1"}`),
		[]byte(`{"type":"ping","id":"` + long + `"}`),
	}
	for _, frame := range frames {
		writeRaw(t, conn, gorillaws.TextMessage, frame)
		assertCode(t, conn, "websocket.invalid_message")
		ready(t, conn)
	}
	writeRaw(t, conn, gorillaws.BinaryMessage, []byte("x"))
	assertCode(t, conn, "websocket.invalid_message")
	ready(t, conn)
}

func TestSuccessWithoutIDWritesNothing(t *testing.T) {
	httpSrv, _, srv := startServer(t, websocket.DefaultConfig(), nil)
	srv.Router().Handle("echo", func(*websocket.Context) (any, error) {
		return map[string]int{"n": 1}, nil
	})
	conn := dial(t, httpSrv.URL, "")
	writeFrame(t, conn, `{"type":"echo","data":{"n":1}}`)
	writeFrame(t, conn, `{"type":"ping","id":"p"}`)
	got := readFrame(t, conn)
	if got["type"] != "ping" || got["id"] != "p" {
		t.Fatalf("silent success wrote %#v", got)
	}
}

func TestBindHidesInvalidJSON(t *testing.T) {
	httpSrv, _, srv := startServer(t, websocket.DefaultConfig(), nil)
	srv.Router().Handle("echo", func(c *websocket.Context) (any, error) {
		var body struct {
			Secret string `json:"secret"`
		}
		if err := c.Bind(&body); err != nil {
			return nil, err
		}
		return body, nil
	})
	conn := dial(t, httpSrv.URL, "")
	const secret = "nope-secret-value"
	writeFrame(t, conn, `{"type":"echo","id":"b","data":"`+secret+`"}`)
	got := readFrame(t, conn)
	raw := mustJSON(t, got)
	if codeOf(got) != "websocket.invalid_message" || strings.Contains(raw, secret) {
		t.Fatalf("bind = %s", raw)
	}
}

func TestOnConnectErrorRemovesSocket(t *testing.T) {
	httpSrv, hub, _ := startServer(t, websocket.DefaultConfig(), nil, websocket.WithOnConnect(func(ctx context.Context, conn *websocket.Conn) error {
		return errcore.New(ctx, errs.AuthForbiddenKey)
	}))
	conn := dial(t, httpSrv.URL, "")
	sawForbidden := false
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		_ = conn.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
		_, data, err := conn.ReadMessage()
		if err != nil {
			break
		}
		if strings.Contains(string(data), `"key":"auth.forbidden"`) {
			sawForbidden = true
		}
	}
	waitUntil(t, func() bool { return hub.Len() == 0 })
	_ = conn.SetWriteDeadline(time.Now().Add(200 * time.Millisecond))
	_ = conn.WriteMessage(gorillaws.TextMessage, []byte(`{"type":"ping","id":"still-open"}`))
	_ = conn.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
	_, data, err := conn.ReadMessage()
	if err == nil && strings.Contains(string(data), `"id":"still-open"`) {
		t.Fatalf("socket stayed usable after OnConnect failed: %s", data)
	}
	if !sawForbidden && err == nil {
		t.Fatalf("OnConnect error was not reported: %s", data)
	}
}

func TestUpgradeRejections(t *testing.T) {
	httpSrv, _, _ := startServer(t, websocket.DefaultConfig(), func(r *http.Request) (websocket.Identity, error) {
		switch r.URL.Query().Get("mode") {
		case "zero":
			return websocket.Identity{}, nil
		case "platform":
			return websocket.Identity{UserID: 3, Platform: "bad platform"}, nil
		case "expired":
			return websocket.Identity{UserID: 3, ExpiresAt: time.Now().Add(-time.Second)}, nil
		default:
			return websocket.Identity{UserID: 3}, nil
		}
	})

	resp := getOrigin(t, httpSrv.URL+"?mode=zero", "")
	if resp.StatusCode != 401 || !strings.Contains(resp.Body, `"key":"auth.unauthorized"`) {
		t.Fatalf("zero user = %d %s", resp.StatusCode, resp.Body)
	}
	resp = getOrigin(t, httpSrv.URL+"?mode=platform", "")
	if resp.StatusCode != 400 || !strings.Contains(resp.Body, `"key":"validation.invalid_input"`) {
		t.Fatalf("platform = %d %s", resp.StatusCode, resp.Body)
	}
	resp = getOrigin(t, httpSrv.URL+"?mode=expired", "")
	if resp.StatusCode != 401 || !strings.Contains(resp.Body, `"key":"auth.token_expired"`) {
		t.Fatalf("expired = %d %s", resp.StatusCode, resp.Body)
	}
}

func TestKickClosesTargetedSockets(t *testing.T) {
	httpSrv, hub, _ := startServer(t, websocket.DefaultConfig(), nil)
	first := dial(t, httpSrv.URL, "uid=7")
	second := dial(t, httpSrv.URL, "uid=7")
	other := dial(t, httpSrv.URL, "uid=8")
	waitCount(t, hub, 3)

	if n := hub.KickUser(7); n != 2 {
		t.Fatalf("kick user = %d", n)
	}
	if code := readClose(t, first); code != gorillaws.CloseNormalClosure {
		t.Fatalf("first close = %d", code)
	}
	if code := readClose(t, second); code != gorillaws.CloseNormalClosure {
		t.Fatalf("second close = %d", code)
	}
	waitUntil(t, func() bool { return hub.Len() == 1 })
	ready(t, other)
	id := loneID(t, hub, 8)
	if !hub.KickConn(8, id) {
		t.Fatal("kick missed the remaining socket")
	}
	if code := readClose(t, other); code != gorillaws.CloseNormalClosure {
		t.Fatalf("kick close = %d", code)
	}
	waitUntil(t, func() bool { return hub.Len() == 0 })
}

func TestInboundBufferRateLimits(t *testing.T) {
	cfg := websocket.DefaultConfig()
	cfg.InboundBuffer = 1
	httpSrv, _, srv := startServer(t, cfg, nil)
	releaseCh := make(chan struct{})
	var once sync.Once
	release := func() { once.Do(func() { close(releaseCh) }) }
	t.Cleanup(release)
	entered := make(chan struct{})
	var enteredOnce sync.Once
	srv.Router().Handle("block", func(*websocket.Context) (any, error) {
		enteredOnce.Do(func() { close(entered) })
		<-releaseCh
		return map[string]bool{"ok": true}, nil
	})

	conn := dial(t, httpSrv.URL, "")
	writeFrame(t, conn, `{"type":"block","id":"b"}`)
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("handler did not start")
	}
	writeFrame(t, conn, `{"type":"ping","id":"queued"}`)
	writeFrame(t, conn, `{"type":"ping","id":"overflow"}`)
	got := readFrame(t, conn)
	if codeOf(got) != "rate_limit.exceeded" || got["id"] != "overflow" {
		t.Fatalf("overflow = %#v", got)
	}
	release()
	pending := map[string]bool{"b": true, "queued": true}
	deadline := time.Now().Add(2 * time.Second)
	for len(pending) > 0 && time.Now().Before(deadline) {
		got = readFrame(t, conn)
		id, _ := got["id"].(string)
		if !pending[id] {
			t.Fatalf("unexpected frame %#v", got)
		}
		delete(pending, id)
	}
	if len(pending) > 0 {
		t.Fatalf("missing replies %v", pending)
	}
	writeFrame(t, conn, `{"type":"ping","id":"after"}`)
	got = readFrame(t, conn)
	if got["type"] != "ping" || got["id"] != "after" {
		t.Fatalf("socket was not usable after the inbound buffer filled: %#v", got)
	}
}

func TestEventCloseWritesThenCloses(t *testing.T) {
	const code errcore.Key = "test.event_close"
	defs := append(errcore.Definitions(), errcore.Definition{
		Code:       19999,
		Key:        code,
		Category:   errcore.NewCategory("AUTHORIZATION", 403, 4403, errcore.LogWarn),
		Message:    "Session ended",
		HTTPStatus: 403,
		LogLevel:   errcore.LogWarn,
		RetrySend:  errcore.SendNone,
		Socket:     errcore.CloseWithEvent,
		CloseCode:  4002,
	})
	reg, err := errcore.NewRegistry(defs)
	if err != nil {
		t.Fatal(err)
	}
	errcore.SetDefault(reg)
	t.Cleanup(func() {
		errcore.MustRegisterCategories(errs.Categories()...)
		errcore.MustLoad(errs.Catalogs()...)
	})

	httpSrv, _, srv := startServer(t, websocket.DefaultConfig(), nil)
	srv.Router().Handle("end", func(c *websocket.Context) (any, error) {
		return nil, errcore.New(c, code)
	})
	conn := dial(t, httpSrv.URL, "")
	writeFrame(t, conn, `{"type":"end","id":"e"}`)
	got := readFrame(t, conn)
	if got["type"] != "error" || got["id"] != "e" || codeOf(got) != string(code) {
		t.Fatalf("event = %#v", got)
	}
	if closeCode := readClose(t, conn); closeCode != 4002 {
		t.Fatalf("close = %d", closeCode)
	}
}

func TestDebugStackStaysOutOfTheCause(t *testing.T) {
	httpSrv, _, srv := startServer(t, websocket.DefaultConfig(), nil)
	const secret = "driver-password-secret"
	srv.Router().Handle("fail", func(c *websocket.Context) (any, error) {
		return nil, errcore.Wrap(c, errs.MessageSendFailedKey, errors.New(secret))
	})
	conn := dial(t, httpSrv.URL, "")

	errcore.SetDebug(false)
	t.Cleanup(func() { errcore.SetDebug(false) })
	writeFrame(t, conn, `{"type":"fail","id":"off"}`)
	got := readFrame(t, conn)
	raw := mustJSON(t, got)
	if codeOf(got) != "internal.unexpected_error" || strings.Contains(raw, secret) || strings.Contains(raw, "stack") {
		t.Fatalf("debug off = %s", raw)
	}

	errcore.SetDebug(true)
	writeFrame(t, conn, `{"type":"fail","id":"on"}`)
	got = readFrame(t, conn)
	raw = mustJSON(t, got)
	errObj, _ := got["error"].(map[string]any)
	stack, _ := errObj["stack"].([]any)
	if codeOf(got) != "internal.unexpected_error" || len(stack) == 0 || strings.Contains(raw, secret) {
		t.Fatalf("debug on = %s", raw)
	}
}

func TestPublishDuringDisconnect(t *testing.T) {
	httpSrv, hub, _ := startServer(t, websocket.DefaultConfig(), nil)
	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-stop:
				return
			default:
				hub.SendToUser(7, websocket.Event{Type: "message.created", Data: map[string]int{"n": 1}})
				hub.SendToUsers([]websocket.UserID{7, 8}, websocket.Event{Type: "typing.start"})
			}
		}
	}()
	for i := 0; i < 8; i++ {
		conn := dial(t, httpSrv.URL, "uid=7")
		_ = conn.Close()
	}
	close(stop)
	wg.Wait()
	waitUntil(t, func() bool { return hub.Len() == 0 })
	if hub.IsOnline(7) {
		t.Fatal("user still online after disconnect race")
	}
}

func TestBindInvalidIDKeepsSocketOpen(t *testing.T) {
	if err := hashid.Init(hashid.Config{
		Salt:      "websocket-test-salt",
		MinLength: 10,
		Alphabet:  "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890",
	}); err != nil && !strings.Contains(err.Error(), "already initialized") {
		t.Fatal(err)
	}
	type bindKind struct{}
	hash, err := hashid.ID[bindKind](7).MarshalText()
	if err != nil {
		t.Fatal(err)
	}
	httpSrv, _, srv := startServer(t, websocket.DefaultConfig(), nil)
	srv.Router().Handle("who", func(c *websocket.Context) (any, error) {
		var in struct {
			UserID hashid.ID[bindKind] `json:"user_id"`
		}
		if err := c.Bind(&in); err != nil {
			return nil, err
		}
		return in, nil
	})
	conn := dial(t, httpSrv.URL, "")
	writeFrame(t, conn, `{"type":"who","id":"ok","data":{"user_id":"`+string(hash)+`"}}`)
	got := readFrame(t, conn)
	raw := mustJSON(t, got)
	if got["type"] != "who" || !strings.Contains(raw, string(hash)) || strings.Contains(raw, `"user_id":7`) {
		t.Fatalf("event = %s", raw)
	}
	writeFrame(t, conn, `{"type":"who","id":"bad","data":{"user_id":"nope"}}`)
	assertCode(t, conn, "validation.invalid_input")
	writeFrame(t, conn, `{"type":"ping","id":"still-open"}`)
	ping := readFrame(t, conn)
	if ping["type"] != "ping" || ping["id"] != "still-open" {
		t.Fatalf("ping after invalid id = %#v", ping)
	}
	data, _ := ping["data"].(map[string]any)
	serverTime, _ := data["server_time"].(float64)
	if serverTime < 1_000_000_000_000 {
		t.Fatalf("server_time = %v", data["server_time"])
	}
}

func writeRaw(t *testing.T, conn *gorillaws.Conn, kind int, payload []byte) {
	t.Helper()
	if err := conn.SetWriteDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if err := conn.WriteMessage(kind, payload); err != nil {
		t.Fatal(err)
	}
}

func assertCode(t *testing.T, conn *gorillaws.Conn, code string) {
	t.Helper()
	got := readFrame(t, conn)
	if got["type"] != "error" || codeOf(got) != code {
		t.Fatalf("code = %#v, want %s", got, code)
	}
}

func codeOf(frame map[string]any) string {
	errObj, _ := frame["error"].(map[string]any)
	key, _ := errObj["key"].(string)
	return key
}

func mustJSON(t *testing.T, frame map[string]any) string {
	t.Helper()
	raw, err := json.Marshal(frame)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func loneID(t *testing.T, hub *websocket.Hub, userID websocket.UserID) string {
	t.Helper()
	ids := hub.UserConnIDs(userID)
	if len(ids) != 1 {
		t.Fatalf("connections = %d", len(ids))
	}
	return ids[0]
}

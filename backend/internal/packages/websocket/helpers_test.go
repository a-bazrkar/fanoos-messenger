//nolint:all // test file
package websocket_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/ids"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/websocket"
	mwws "github.com/a-bazrkar/fanoos-messenger/backend/internal/transport/ws/middleware"
	gorillaws "github.com/gorilla/websocket"
)

var loadCatalogsOnce sync.Once

type httpResult struct {
	StatusCode int
	Body       string
}

func testKeys() websocket.Keys {
	return websocket.Keys{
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
	}
}

func startServer(t *testing.T, cfg websocket.Config, auth websocket.Authenticator, opts ...websocket.Option) (*httptest.Server, *websocket.Hub, *websocket.Server) {
	t.Helper()
	loadCatalogsOnce.Do(func() {
		errcore.MustRegisterCategories(errs.Categories()...)
		errcore.MustLoad(errs.Catalogs()...)
	})
	if auth == nil {
		auth = func(r *http.Request) (websocket.Identity, error) {
			id := int64(1)
			if raw := r.URL.Query().Get("uid"); raw != "" {
				n, err := strconv.ParseInt(raw, 10, 64)
				if err != nil || n == 0 {
					return websocket.Identity{}, errcore.New(r.Context(), errs.ValidationInvalidInputKey)
				}
				id = n
			}
			return websocket.Identity{UserID: ids.User(id)}, nil
		}
	}
	hub, err := websocket.NewHub(cfg, logger.Nop(), testKeys())
	if err != nil {
		t.Fatal(err)
	}
	log := logger.Nop()
	srv, err := websocket.NewServer(hub, log, auth, opts...)
	if err != nil {
		t.Fatal(err)
	}
	srv.Router().Use(mwws.Access(log), mwws.Recovery(log))
	httpSrv := httptest.NewServer(srv)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = hub.Close(ctx)
		httpSrv.Close()
	})
	return httpSrv, hub, srv
}

func dial(t *testing.T, httpURL, query string) *gorillaws.Conn {
	t.Helper()
	url := wsURL(httpURL)
	if query != "" {
		url += "?" + query
	}
	conn, _, err := gorillaws.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func wsURL(httpURL string) string {
	return "ws" + strings.TrimPrefix(httpURL, "http")
}

func ready(t *testing.T, conn *gorillaws.Conn) {
	t.Helper()
	writeFrame(t, conn, `{"type":"ping","id":"ready"}`)
	got := readFrame(t, conn)
	if got["type"] != "ping" || got["id"] != "ready" {
		t.Fatalf("ready = %#v", got)
	}
}

func writeFrame(t *testing.T, conn *gorillaws.Conn, payload string) {
	t.Helper()
	if err := conn.SetWriteDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if err := conn.WriteMessage(gorillaws.TextMessage, []byte(payload)); err != nil {
		t.Fatal(err)
	}
}

func readFrame(t *testing.T, conn *gorillaws.Conn) map[string]any {
	t.Helper()
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, data, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	var body map[string]any
	if err := json.Unmarshal(data, &body); err != nil {
		t.Fatalf("json %s: %v", data, err)
	}
	return body
}

func expectQuiet(t *testing.T, conn *gorillaws.Conn) {
	t.Helper()
	writeFrame(t, conn, `{"type":"ping","id":"quiet"}`)
	got := readFrame(t, conn)
	if got["type"] != "ping" || got["id"] != "quiet" {
		t.Fatalf("unexpected frame %#v", got)
	}
}

func readClose(t *testing.T, conn *gorillaws.Conn) int {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		_ = conn.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
		_, _, err := conn.ReadMessage()
		if err == nil {
			continue
		}
		var closed *gorillaws.CloseError
		if errors.As(err, &closed) {
			return closed.Code
		}
	}
	t.Fatal("connection did not close")
	return 0
}

func getOrigin(t *testing.T, url, origin string) httpResult {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return httpResult{StatusCode: resp.StatusCode, Body: string(body)}
}

func waitCount(t *testing.T, hub *websocket.Hub, n int) {
	t.Helper()
	waitUntil(t, func() bool { return hub.Len() >= n })
}

func waitUntil(t *testing.T, done func() bool) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if done() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("condition not met")
}

//nolint:all // test file
package websocket

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	gorillaws "github.com/gorilla/websocket"
)

func TestFailedAddAfterTrackDoesNotReleaseLive(t *testing.T) {
	cfg := DefaultConfig()
	cfg.MaxConnections = 1
	hub, err := NewHub(cfg, logger.Nop(), testKeys())
	if err != nil {
		t.Fatal(err)
	}
	live := newConn(nil, hub, "live", Identity{UserID: 1}, context.Background(), nil)
	if !hub.track() {
		t.Fatal("track live")
	}
	if err := hub.Add(live); err != nil {
		t.Fatal(err)
	}
	extra := newConn(nil, hub, "extra", Identity{UserID: 2}, context.Background(), nil)
	if !hub.track() {
		t.Fatal("track extra")
	}
	if err := hub.Add(extra); err == nil {
		t.Fatal("add succeeded after the cap was full")
	}
	extra.exit()
	hub.live.Done()

	done := make(chan error, 1)
	go func() {
		done <- hub.Close(context.Background())
	}()
	select {
	case err := <-done:
		t.Fatalf("close returned while the live connection was still tracked: %v", err)
	case <-time.After(80 * time.Millisecond):
	}
	hub.live.Done()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("close did not return after the live connection was released")
	}
}

func TestFailRawUsesRequestContext(t *testing.T) {
	var buf bytes.Buffer
	log := logger.Writer(&buf)
	cfg := DefaultConfig()
	cfg.WriteWait = 20 * time.Millisecond
	hub, err := NewHub(cfg, log, testKeys())
	if err != nil {
		t.Fatal(err)
	}
	srv := &Server{hub: hub, log: log}
	done := make(chan struct{})
	upgrader := gorillaws.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
	httpSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Errorf("upgrade: %v", err)
			close(done)
			return
		}
		ctx := errcore.WithConnectionID(r.Context(), "conn-raw")
		srv.failRaw(ctx, raw, errcore.New(ctx, errs.AuthUnauthorizedKey))
		close(done)
	}))
	defer httpSrv.Close()

	url := "ws" + strings.TrimPrefix(httpSrv.URL, "http")
	client, _, err := gorillaws.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("failRaw did not return")
	}
	if !strings.Contains(buf.String(), "conn-raw") {
		t.Fatalf("log = %s", buf.String())
	}
}

func TestFailConnExpiredDeadlineReturns(t *testing.T) {
	hub, err := NewHub(DefaultConfig(), logger.Nop(), testKeys())
	if err != nil {
		t.Fatal(err)
	}
	srv := &Server{hub: hub, log: logger.Nop()}
	done := make(chan time.Duration, 1)
	upgrader := gorillaws.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
	httpSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Errorf("upgrade: %v", err)
			return
		}
		_ = raw.SetWriteDeadline(time.Now().Add(-time.Second))
		conn := newConn(raw, hub, "a", Identity{UserID: 1}, r.Context(), nil)
		if err := hub.Add(conn); err != nil {
			t.Errorf("add: %v", err)
			return
		}
		start := time.Now()
		srv.failConn(conn, errcore.New(r.Context(), errs.AuthUnauthorizedKey))
		done <- time.Since(start)
	}))
	defer httpSrv.Close()

	url := "ws" + strings.TrimPrefix(httpSrv.URL, "http")
	client, _, err := gorillaws.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	select {
	case elapsed := <-done:
		if elapsed > time.Second {
			t.Fatalf("failConn took %s", elapsed)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("failConn hung on an expired write deadline")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := hub.Close(ctx); err != nil {
		t.Fatal(err)
	}
}

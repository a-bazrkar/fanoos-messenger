//nolint:all // test file
package websocket

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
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

func TestOnDisconnectLifecycle(t *testing.T) {
	t.Run("no onDisconnect on track failure", func(t *testing.T) {
		hub, err := NewHub(DefaultConfig(), logger.Nop(), testKeys())
		if err != nil {
			t.Fatal(err)
		}
		var disconnects atomic.Int32
		hub.onDisconnect = func(context.Context, *Conn) { disconnects.Add(1) }

		if err := hub.Close(context.Background()); err != nil {
			t.Fatal(err)
		}
		conn := newConn(nil, hub, "untracked", Identity{UserID: 1}, context.Background(), nil)
		if hub.track() {
			t.Fatal("track succeeded on closed hub")
		}
		conn.exit()
		if disconnects.Load() != 0 {
			t.Fatalf("disconnects = %d, want 0", disconnects.Load())
		}
	})

	t.Run("no onDisconnect on hub Add failure", func(t *testing.T) {
		cfg := DefaultConfig()
		cfg.MaxConnections = 1
		hub, err := NewHub(cfg, logger.Nop(), testKeys())
		if err != nil {
			t.Fatal(err)
		}
		var disconnects atomic.Int32
		hub.onDisconnect = func(context.Context, *Conn) { disconnects.Add(1) }

		first := newConn(nil, hub, "first", Identity{UserID: 1}, context.Background(), nil)
		if err := hub.Add(first); err != nil {
			t.Fatal(err)
		}
		second := newConn(nil, hub, "second", Identity{UserID: 2}, context.Background(), nil)
		if err := hub.Add(second); err == nil {
			t.Fatal("second add succeeded past cap")
		}
		second.exit()
		if disconnects.Load() != 0 {
			t.Fatalf("disconnects after failed Add = %d, want 0", disconnects.Load())
		}
		first.exit()
		if disconnects.Load() != 1 {
			t.Fatalf("disconnects after first exit = %d, want 1", disconnects.Load())
		}
	})

	t.Run("no onDisconnect on onConnect error", func(t *testing.T) {
		hub, err := NewHub(DefaultConfig(), logger.Nop(), testKeys())
		if err != nil {
			t.Fatal(err)
		}
		var disconnects atomic.Int32
		srv, err := NewServer(hub, logger.Nop(), func(*http.Request) (Identity, error) {
			return Identity{UserID: 1}, nil
		},
			WithOnConnect(func(ctx context.Context, _ *Conn) error {
				return errcore.New(ctx, errs.AuthForbiddenKey)
			}),
			WithOnDisconnect(func(context.Context, *Conn) {
				disconnects.Add(1)
			}),
		)
		if err != nil {
			t.Fatal(err)
		}
		httpSrv := httptest.NewServer(srv)
		defer httpSrv.Close()

		conn, _, err := gorillaws.DefaultDialer.Dial("ws"+strings.TrimPrefix(httpSrv.URL, "http"), nil)
		if err == nil {
			for {
				if _, _, rerr := conn.ReadMessage(); rerr != nil {
					break
				}
			}
			_ = conn.Close()
		}
		if err := hub.Close(context.Background()); err != nil {
			t.Fatal(err)
		}
		if disconnects.Load() != 0 {
			t.Fatalf("disconnects after failed onConnect = %d, want 0", disconnects.Load())
		}
	})

	t.Run("exactly one onDisconnect after connect then close", func(t *testing.T) {
		hub, err := NewHub(DefaultConfig(), logger.Nop(), testKeys())
		if err != nil {
			t.Fatal(err)
		}
		var disconnects atomic.Int32
		disconnected := make(chan struct{}, 1)
		srv, err := NewServer(hub, logger.Nop(), func(*http.Request) (Identity, error) {
			return Identity{UserID: 7}, nil
		},
			WithOnConnect(func(context.Context, *Conn) error { return nil }),
			WithOnDisconnect(func(context.Context, *Conn) {
				disconnects.Add(1)
				select {
				case disconnected <- struct{}{}:
				default:
				}
			}),
		)
		if err != nil {
			t.Fatal(err)
		}
		httpSrv := httptest.NewServer(srv)
		defer httpSrv.Close()

		conn, _, err := gorillaws.DefaultDialer.Dial("ws"+strings.TrimPrefix(httpSrv.URL, "http"), nil)
		if err != nil {
			t.Fatal(err)
		}
		_ = conn.Close()
		select {
		case <-disconnected:
		case <-time.After(2 * time.Second):
			t.Fatal("onDisconnect did not fire")
		}
		if err := hub.Close(context.Background()); err != nil {
			t.Fatal(err)
		}
		if disconnects.Load() != 1 {
			t.Fatalf("disconnects = %d, want 1", disconnects.Load())
		}
	})

	t.Run("exactly one onDisconnect when closed during onConnect before start", func(t *testing.T) {
		hub, err := NewHub(DefaultConfig(), logger.Nop(), testKeys())
		if err != nil {
			t.Fatal(err)
		}
		var disconnects atomic.Int32
		var liveCtxErr error
		entered := make(chan struct{})
		release := make(chan struct{})
		srv, err := NewServer(hub, logger.Nop(), func(*http.Request) (Identity, error) {
			return Identity{UserID: 9}, nil
		},
			WithOnConnect(func(context.Context, *Conn) error {
				close(entered)
				<-release
				return nil
			}),
			WithOnDisconnect(func(ctx context.Context, _ *Conn) {
				liveCtxErr = ctx.Err()
				disconnects.Add(1)
			}),
		)
		if err != nil {
			t.Fatal(err)
		}
		httpSrv := httptest.NewServer(srv)
		defer httpSrv.Close()

		conn, _, err := gorillaws.DefaultDialer.Dial("ws"+strings.TrimPrefix(httpSrv.URL, "http"), nil)
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()

		select {
		case <-entered:
		case <-time.After(2 * time.Second):
			t.Fatal("onConnect did not start")
		}
		// Force-close while onConnect is still running (before conn.start()).
		ids := hub.UserConnIDs(9)
		if len(ids) != 1 || !hub.KickConn(9, ids[0]) {
			t.Fatalf("kick failed ids=%v", ids)
		}
		if c := hub.lookup(9, ids[0]); c != nil {
			c.force()
		}
		close(release)

		if err := hub.Close(context.Background()); err != nil {
			t.Fatal(err)
		}
		if disconnects.Load() != 1 {
			t.Fatalf("disconnects = %d, want 1", disconnects.Load())
		}
		if liveCtxErr != nil {
			t.Fatalf("onDisconnect received canceled ctx: %v", liveCtxErr)
		}
	})

	t.Run("exactly one onDisconnect when closed between onConnect and start", func(t *testing.T) {
		hub, err := NewHub(DefaultConfig(), logger.Nop(), testKeys())
		if err != nil {
			t.Fatal(err)
		}
		var disconnects atomic.Int32
		srv, err := NewServer(hub, logger.Nop(), func(*http.Request) (Identity, error) {
			return Identity{UserID: 11}, nil
		},
			WithOnConnect(func(_ context.Context, c *Conn) error {
				// Mark connection closed before returning nil so ServeHTTP hits the post-onConnect isClosed branch.
				c.force()
				return nil
			}),
			WithOnDisconnect(func(context.Context, *Conn) {
				disconnects.Add(1)
			}),
		)
		if err != nil {
			t.Fatal(err)
		}
		httpSrv := httptest.NewServer(srv)
		defer httpSrv.Close()

		conn, _, err := gorillaws.DefaultDialer.Dial("ws"+strings.TrimPrefix(httpSrv.URL, "http"), nil)
		if err == nil {
			_ = conn.Close()
		}
		if err := hub.Close(context.Background()); err != nil {
			t.Fatal(err)
		}
		if disconnects.Load() != 1 {
			t.Fatalf("disconnects = %d, want 1", disconnects.Load())
		}
	})
}

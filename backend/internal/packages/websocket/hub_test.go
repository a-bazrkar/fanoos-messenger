//nolint:all // test file
package websocket

import (
	"context"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore/classify"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/metrics"
)

func TestHubPublishUserAndDrop(t *testing.T) {
	cfg := DefaultConfig()
	cfg.SendBuffer = 1
	hub, err := NewHub(cfg, logger.Nop(), testKeys())
	if err != nil {
		t.Fatal(err)
	}
	first := newConn(nil, hub, "a", Identity{UserID: 7, Platform: "web"}, context.Background(), nil)
	second := newConn(nil, hub, "b", Identity{UserID: 7, Platform: "ios"}, context.Background(), nil)
	other := newConn(nil, hub, "c", Identity{UserID: 8}, context.Background(), nil)
	for _, conn := range []*Conn{first, second, other} {
		if err := hub.Add(conn); err != nil {
			t.Fatal(err)
		}
	}

	hub.PublishUser(7, Event{Type: "typing.start"})
	if takePayload(t, first) == nil || takePayload(t, second) == nil {
		t.Fatal("user fanout missed a connection")
	}
	if got := takePayload(t, other); got != nil {
		t.Fatalf("other user received %s", got)
	}

	if !first.trySend(outbound{payload: []byte("full")}) {
		t.Fatal("buffer did not accept one frame")
	}
	before := metrics.DroppedSends()
	done := make(chan struct{})
	go func() {
		hub.PublishUser(7, Event{Type: "typing.start"})
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("publish blocked on a full send buffer")
	}
	if metrics.DroppedSends() <= before {
		t.Fatal("full buffer was not counted as a drop")
	}
	if hub.conn(first.id) == nil {
		t.Fatal("a dropped publish removed the connection")
	}
	if takePayload(t, first) == nil {
		t.Fatal("the queued frame was lost")
	}
	hub.PublishUser(7, Event{Type: "typing.start", Data: map[string]int{"n": 2}})
	if got := takePayload(t, first); !strings.Contains(string(got), "typing.start") {
		t.Fatalf("connection was not usable after the drop: %s", got)
	}
	if takePayload(t, second) == nil {
		t.Fatal("second connection missed the post-drop publish")
	}
}

func TestHubConnectionCapAndClosedCode(t *testing.T) {
	cfg := DefaultConfig()
	cfg.MaxConnections = 1
	hub, err := NewHub(cfg, logger.Nop(), testKeys())
	if err != nil {
		t.Fatal(err)
	}
	if err := hub.Add(newConn(nil, hub, "a", Identity{UserID: 1}, context.Background(), nil)); err != nil {
		t.Fatal(err)
	}
	err = hub.Add(newConn(nil, hub, "b", Identity{UserID: 2}, context.Background(), nil))
	if classify.Classify(err).Key != errs.WebsocketConnectionLimitKey {
		t.Fatalf("cap = %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	_ = hub.Close(ctx)
	err = hub.Add(newConn(nil, hub, "c", Identity{UserID: 3}, context.Background(), nil))
	if classify.Classify(err).Key != errs.ExternalServiceUnavailableKey {
		t.Fatalf("closed = %v", err)
	}
}

func TestHubMaxConnsPerUser(t *testing.T) {
	cfg := DefaultConfig()
	cfg.MaxConnsPerUser = 2
	hub, err := NewHub(cfg, logger.Nop(), testKeys())
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"a", "b"} {
		if err := hub.Add(newConn(nil, hub, id, Identity{UserID: 7}, context.Background(), nil)); err != nil {
			t.Fatal(err)
		}
	}
	err = hub.Add(newConn(nil, hub, "c", Identity{UserID: 7}, context.Background(), nil))
	if classify.Classify(err).Key != errs.WebsocketConnectionLimitKey {
		t.Fatalf("per-user cap = %v", err)
	}
	if err := hub.Add(newConn(nil, hub, "d", Identity{UserID: 8}, context.Background(), nil)); err != nil {
		t.Fatalf("other user blocked: %v", err)
	}
	if hub.UserConnCount(7) != 2 || hub.UserConnCount(8) != 1 || hub.Len() != 3 {
		t.Fatalf("counts user7=%d user8=%d len=%d", hub.UserConnCount(7), hub.UserConnCount(8), hub.Len())
	}
}

func TestHubAddRejectsInvalid(t *testing.T) {
	hub, err := NewHub(DefaultConfig(), logger.Nop(), testKeys())
	if err != nil {
		t.Fatal(err)
	}
	if err := hub.Add(nil); classify.Classify(err).Key != errs.WebsocketInvalidMessageKey {
		t.Fatalf("nil conn = %v", err)
	}
	if err := hub.Add(newConn(nil, hub, "", Identity{UserID: 1}, context.Background(), nil)); classify.Classify(err).Key != errs.WebsocketInvalidMessageKey {
		t.Fatalf("empty id = %v", err)
	}
	first := newConn(nil, hub, "dup", Identity{UserID: 1}, context.Background(), nil)
	if err := hub.Add(first); err != nil {
		t.Fatal(err)
	}
	err = hub.Add(newConn(nil, hub, "dup", Identity{UserID: 2}, context.Background(), nil))
	if classify.Classify(err).Key != errs.ExternalServiceUnavailableKey {
		t.Fatalf("duplicate id = %v", err)
	}
	if hub.Len() != 1 || hub.UserConnCount(1) != 1 || hub.IsOnline(2) {
		t.Fatalf("duplicate mutated hub len=%d user1=%d online2=%v", hub.Len(), hub.UserConnCount(1), hub.IsOnline(2))
	}
}

func TestHubUsersDedup(t *testing.T) {
	hub, err := NewHub(DefaultConfig(), logger.Nop(), testKeys())
	if err != nil {
		t.Fatal(err)
	}
	conn := newConn(nil, hub, "a", Identity{UserID: 7}, context.Background(), nil)
	if err := hub.Add(conn); err != nil {
		t.Fatal(err)
	}
	hub.PublishUsers([]int64{7, 7}, Event{Type: "typing.start"})
	if takePayload(t, conn) == nil {
		t.Fatal("duplicate user id was not delivered")
	}
	if got := takePayload(t, conn); got != nil {
		t.Fatalf("duplicate user id delivered twice: %s", got)
	}
	hub.PublishUsers(nil, Event{Type: "typing.start"})
	hub.PublishUsers([]int64{}, Event{Type: "typing.start"})
	hub.PublishUser(99, Event{Type: "typing.start"})
	if got := takePayload(t, conn); got != nil {
		t.Fatalf("offline publish delivered %s", got)
	}
}

func TestHubIsOnlineAndUserConnCount(t *testing.T) {
	hub, err := NewHub(DefaultConfig(), logger.Nop(), testKeys())
	if err != nil {
		t.Fatal(err)
	}
	if hub.IsOnline(7) || hub.UserConnCount(7) != 0 {
		t.Fatal("empty hub reported a user online")
	}
	if hub.IsOnline(0) || hub.UserConnCount(0) != 0 {
		t.Fatal("zero user id must stay offline")
	}

	first := newConn(nil, hub, "a", Identity{UserID: 7, Platform: "web"}, context.Background(), nil)
	second := newConn(nil, hub, "b", Identity{UserID: 7, Platform: "ios"}, context.Background(), nil)
	other := newConn(nil, hub, "c", Identity{UserID: 8}, context.Background(), nil)
	for _, conn := range []*Conn{first, second, other} {
		if err := hub.Add(conn); err != nil {
			t.Fatal(err)
		}
	}
	if !hub.IsOnline(7) || hub.UserConnCount(7) != 2 {
		t.Fatalf("user 7 online=%v count=%d", hub.IsOnline(7), hub.UserConnCount(7))
	}
	if !hub.IsOnline(8) || hub.UserConnCount(8) != 1 {
		t.Fatalf("user 8 online=%v count=%d", hub.IsOnline(8), hub.UserConnCount(8))
	}

	hub.remove(first)
	if !hub.IsOnline(7) || hub.UserConnCount(7) != 1 {
		t.Fatalf("after one leave online=%v count=%d", hub.IsOnline(7), hub.UserConnCount(7))
	}
	hub.remove(second)
	if hub.IsOnline(7) || hub.UserConnCount(7) != 0 {
		t.Fatalf("after last leave online=%v count=%d", hub.IsOnline(7), hub.UserConnCount(7))
	}
	if !hub.IsOnline(8) {
		t.Fatal("other user went offline")
	}
}

func TestHubZeroUserIDNotIndexed(t *testing.T) {
	hub, err := NewHub(DefaultConfig(), logger.Nop(), testKeys())
	if err != nil {
		t.Fatal(err)
	}
	anon := newConn(nil, hub, "anon", Identity{UserID: 0}, context.Background(), nil)
	if err := hub.Add(anon); err != nil {
		t.Fatal(err)
	}
	if hub.Len() != 1 {
		t.Fatalf("len = %d", hub.Len())
	}
	if hub.IsOnline(0) || hub.UserConnCount(0) != 0 {
		t.Fatal("zero user id was indexed")
	}
	hub.PublishUser(0, Event{Type: "typing.start"})
	if got := takePayload(t, anon); got != nil {
		t.Fatalf("zero user publish delivered %s", got)
	}
	if hub.KickUser(0) != 0 {
		t.Fatal("KickUser(0) found sockets")
	}
	if hub.conn("anon") != anon {
		t.Fatal("anonymous connection missing from conns")
	}
}

func TestHubRemoveIdempotentAndStale(t *testing.T) {
	hub, err := NewHub(DefaultConfig(), logger.Nop(), testKeys())
	if err != nil {
		t.Fatal(err)
	}
	live := newConn(nil, hub, "a", Identity{UserID: 7}, context.Background(), nil)
	if err := hub.Add(live); err != nil {
		t.Fatal(err)
	}
	stale := newConn(nil, hub, "a", Identity{UserID: 7}, context.Background(), nil)
	hub.remove(stale)
	if hub.Len() != 1 || !hub.IsOnline(7) || hub.conn("a") != live {
		t.Fatal("stale remove deleted the live connection")
	}
	hub.remove(live)
	hub.remove(live)
	if hub.Len() != 0 || hub.IsOnline(7) {
		t.Fatalf("idempotent remove failed len=%d online=%v", hub.Len(), hub.IsOnline(7))
	}
}

func TestHubKickPresence(t *testing.T) {
	cfg := DefaultConfig()
	cfg.SendBuffer = 1
	hub, err := NewHub(cfg, logger.Nop(), testKeys())
	if err != nil {
		t.Fatal(err)
	}
	if hub.Kick("missing") {
		t.Fatal("kick of missing id succeeded")
	}
	if hub.KickUser(99) != 0 {
		t.Fatal("kick of offline user found sockets")
	}

	first := newConn(nil, hub, "a", Identity{UserID: 7}, context.Background(), nil)
	second := newConn(nil, hub, "b", Identity{UserID: 7}, context.Background(), nil)
	other := newConn(nil, hub, "c", Identity{UserID: 8}, context.Background(), nil)
	for _, conn := range []*Conn{first, second, other} {
		if err := hub.Add(conn); err != nil {
			t.Fatal(err)
		}
	}

	// Soft kick queues a close; without a write pump the socket stays registered.
	if !hub.Kick("a") {
		t.Fatal("kick missed connection a")
	}
	if !hub.IsOnline(7) || hub.UserConnCount(7) != 2 {
		t.Fatal("soft kick removed presence before exit")
	}
	first.force()
	if !hub.IsOnline(7) || hub.UserConnCount(7) != 1 {
		t.Fatalf("after force exit online=%v count=%d", hub.IsOnline(7), hub.UserConnCount(7))
	}

	// Full buffer forces immediate exit.
	if !second.trySend(outbound{payload: []byte("full")}) {
		t.Fatal("fill failed")
	}
	if n := hub.KickUser(7); n != 1 {
		t.Fatalf("KickUser = %d", n)
	}
	if hub.IsOnline(7) || hub.UserConnCount(7) != 0 {
		t.Fatal("forced KickUser left user online")
	}
	if !hub.IsOnline(8) {
		t.Fatal("other user went offline")
	}
}

func TestHubIsOnlineAfterClose(t *testing.T) {
	hub, err := NewHub(DefaultConfig(), logger.Nop(), testKeys())
	if err != nil {
		t.Fatal(err)
	}
	first := newConn(nil, hub, "a", Identity{UserID: 7}, context.Background(), nil)
	second := newConn(nil, hub, "b", Identity{UserID: 8}, context.Background(), nil)
	for _, conn := range []*Conn{first, second} {
		if err := hub.Add(conn); err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	_ = hub.Close(ctx)
	if hub.IsOnline(7) || hub.IsOnline(8) || hub.Len() != 0 {
		t.Fatalf("after close online7=%v online8=%v len=%d", hub.IsOnline(7), hub.IsOnline(8), hub.Len())
	}
}

func TestHubPublishRacesDisconnect(t *testing.T) {
	hub, err := NewHub(DefaultConfig(), logger.Nop(), testKeys())
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			conn := newConn(nil, hub, strconv.Itoa(i), Identity{UserID: int64(i%4 + 1)}, context.Background(), nil)
			if err := hub.Add(conn); err != nil {
				return
			}
			hub.PublishUsers([]int64{conn.userID, conn.userID}, Event{Type: "typing.start", Data: map[string]int{"n": i}})
			hub.PublishUser(conn.userID, Event{Type: "typing.start"})
			if i%2 == 0 {
				hub.Kick(conn.id)
			}
			hub.remove(conn)
		}(i)
	}
	wg.Wait()
	if hub.count() != 0 {
		t.Fatalf("connections = %d", hub.count())
	}
	if hub.IsOnline(1) || hub.IsOnline(2) || hub.IsOnline(3) || hub.IsOnline(4) {
		t.Fatal("users still online after race cleanup")
	}
}

func TestHubConnectionIDsConsistentUnderChurn(t *testing.T) {
	hub, err := NewHub(DefaultConfig(), logger.Nop(), testKeys())
	if err != nil {
		t.Fatal(err)
	}
	var (
		wg       sync.WaitGroup
		mismatch atomic.Bool
	)
	for i := 0; i < 64; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			id := "c" + strconv.Itoa(i)
			conn := newConn(nil, hub, id, Identity{UserID: int64(i%8 + 1)}, context.Background(), nil)
			if err := hub.Add(conn); err != nil {
				return
			}
			hub.mu.RLock()
			n := len(hub.conns)
			ids := make([]string, 0, n)
			for connID := range hub.conns {
				ids = append(ids, connID)
			}
			hub.mu.RUnlock()
			if n != len(ids) {
				mismatch.Store(true)
			}
			if i%3 == 0 {
				hub.Kick(id)
			}
			hub.remove(conn)
		}(i)
	}
	wg.Wait()
	if mismatch.Load() {
		t.Fatal("conn map snapshot was inconsistent under churn")
	}
	hub.mu.RLock()
	left := len(hub.conns)
	hub.mu.RUnlock()
	if left != 0 || hub.Len() != 0 || len(hub.ConnectionIDs()) != 0 {
		t.Fatalf("leftover len=%d ids=%v", hub.Len(), hub.ConnectionIDs())
	}
}

func TestHubCloseDrains(t *testing.T) {
	hub, err := NewHub(DefaultConfig(), logger.Nop(), testKeys())
	if err != nil {
		t.Fatal(err)
	}
	conn := newConn(nil, hub, "a", Identity{UserID: 1}, context.Background(), nil)
	if err := hub.Add(conn); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if err := hub.Close(ctx); err == nil {
		t.Fatal("close returned before the idle connection was forced")
	}
	if hub.count() != 0 {
		t.Fatalf("connections = %d", hub.count())
	}
	if err := hub.Add(newConn(nil, hub, "b", Identity{UserID: 2}, context.Background(), nil)); err == nil {
		t.Fatal("closed hub accepted a connection")
	}
}

func TestConfigRejectsPingPeriod(t *testing.T) {
	cfg := DefaultConfig()
	cfg.PingPeriod = cfg.PongWait
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected invalid config")
	}
	if _, err := NewHub(cfg, logger.Nop(), testKeys()); err == nil {
		t.Fatal("expected hub to reject the config")
	}
}

func takePayload(t *testing.T, conn *Conn) []byte {
	t.Helper()
	select {
	case frame := <-conn.send:
		return frame.payload
	default:
		return nil
	}
}

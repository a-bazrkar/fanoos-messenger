//nolint:all // test file
package websocket

import (
	"context"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore/classify"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/metrics"
)

func TestHubSendToUserAndDrop(t *testing.T) {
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

	hub.SendToUser(7, Event{Type: "typing.start"})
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
		hub.SendToUser(7, Event{Type: "typing.start"})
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
	if hub.lookup(7, first.id) != nil || hub.IsOnline(7) && hub.UserConnCount(7) != 1 {
		t.Fatal("a dropped publish left the full connection registered")
	}
	if !hub.IsOnline(8) {
		t.Fatal("other user was removed")
	}
	if takePayload(t, second) == nil {
		t.Fatal("second connection missed the publish")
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
	if err := hub.Add(newConn(nil, hub, "", Identity{UserID: 1}, context.Background(), nil)); classify.Classify(err).Key != errs.WebsocketInvalidMessageKey {
		t.Fatalf("empty id = %v", err)
	}
	if err := hub.Add(newConn(nil, hub, "anon", Identity{UserID: 0}, context.Background(), nil)); classify.Classify(err).Key != errs.WebsocketInvalidMessageKey {
		t.Fatalf("zero user = %v", err)
	}
	first := newConn(nil, hub, "dup", Identity{UserID: 1}, context.Background(), nil)
	if err := hub.Add(first); err != nil {
		t.Fatal(err)
	}
	err = hub.Add(newConn(nil, hub, "dup", Identity{UserID: 1}, context.Background(), nil))
	if classify.Classify(err).Key != errs.ExternalServiceUnavailableKey {
		t.Fatalf("same-user duplicate id = %v", err)
	}
	if hub.Len() != 1 || hub.UserConnCount(1) != 1 {
		t.Fatalf("duplicate mutated hub len=%d count=%d", hub.Len(), hub.UserConnCount(1))
	}
}

func TestHubCrossUserSameConnID(t *testing.T) {
	hub, err := NewHub(DefaultConfig(), logger.Nop(), testKeys())
	if err != nil {
		t.Fatal(err)
	}
	first := newConn(nil, hub, "same", Identity{UserID: 1}, context.Background(), nil)
	second := newConn(nil, hub, "same", Identity{UserID: 2}, context.Background(), nil)
	if err := hub.Add(first); err != nil {
		t.Fatal(err)
	}
	if err := hub.Add(second); err != nil {
		t.Fatal(err)
	}
	if hub.Len() != 2 || !hub.IsOnline(1) || !hub.IsOnline(2) {
		t.Fatalf("cross-user same id len=%d online1=%v online2=%v", hub.Len(), hub.IsOnline(1), hub.IsOnline(2))
	}
	if !hub.KickConn(1, "same") {
		t.Fatal("kick user 1 failed")
	}
	first.force()
	if hub.IsOnline(1) {
		t.Fatal("user 1 still online")
	}
	if !hub.IsOnline(2) || hub.lookup(2, "same") != second {
		t.Fatal("kick of user 1 removed user 2")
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
	hub.SendToUsers([]UserID{7, 7}, Event{Type: "typing.start"})
	if takePayload(t, conn) == nil {
		t.Fatal("duplicate user id was not delivered")
	}
	if got := takePayload(t, conn); got != nil {
		t.Fatalf("duplicate user id delivered twice: %s", got)
	}
	hub.SendToUsers(nil, Event{Type: "typing.start"})
	hub.SendToUsers([]UserID{}, Event{Type: "typing.start"})
	hub.SendToUser(99, Event{Type: "typing.start"})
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
	if hub.Len() != 3 {
		t.Fatalf("len = %d", hub.Len())
	}

	hub.remove(first)
	if !hub.IsOnline(7) || hub.UserConnCount(7) != 1 || hub.Len() != 2 {
		t.Fatalf("after one leave online=%v count=%d len=%d", hub.IsOnline(7), hub.UserConnCount(7), hub.Len())
	}
	hub.remove(second)
	if hub.IsOnline(7) || hub.UserConnCount(7) != 0 || hub.Len() != 1 {
		t.Fatalf("after last leave online=%v count=%d len=%d", hub.IsOnline(7), hub.UserConnCount(7), hub.Len())
	}
	if !hub.IsOnline(8) {
		t.Fatal("other user went offline")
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
	if hub.Len() != 1 || !hub.IsOnline(7) || hub.lookup(7, "a") != live {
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
	if hub.KickConn(7, "missing") {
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

	if !hub.KickConn(7, "a") {
		t.Fatal("kick missed connection a")
	}
	if !hub.IsOnline(7) || hub.UserConnCount(7) != 2 {
		t.Fatal("soft kick removed presence before exit")
	}
	first.force()
	if !hub.IsOnline(7) || hub.UserConnCount(7) != 1 {
		t.Fatalf("after force exit online=%v count=%d", hub.IsOnline(7), hub.UserConnCount(7))
	}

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

func TestHubUserConnIDs(t *testing.T) {
	hub, err := NewHub(DefaultConfig(), logger.Nop(), testKeys())
	if err != nil {
		t.Fatal(err)
	}
	if hub.UserConnIDs(7) != nil {
		t.Fatal("empty hub returned ids")
	}
	first := newConn(nil, hub, "a", Identity{UserID: 7}, context.Background(), nil)
	second := newConn(nil, hub, "b", Identity{UserID: 7}, context.Background(), nil)
	other := newConn(nil, hub, "c", Identity{UserID: 8}, context.Background(), nil)
	for _, conn := range []*Conn{first, second, other} {
		if err := hub.Add(conn); err != nil {
			t.Fatal(err)
		}
	}
	ids := hub.UserConnIDs(7)
	if len(ids) != 2 {
		t.Fatalf("conn ids = %v", ids)
	}
	seen := map[string]bool{}
	for _, id := range ids {
		seen[id] = true
	}
	if !seen["a"] || !seen["b"] || seen["c"] {
		t.Fatalf("conn ids = %v", ids)
	}
	if got := hub.UserConnIDs(8); len(got) != 1 || got[0] != "c" {
		t.Fatalf("user 8 ids = %v", got)
	}
	if hub.Len() != hub.UserConnCount(7)+hub.UserConnCount(8) {
		t.Fatalf("len mismatch %d vs %d+%d", hub.Len(), hub.UserConnCount(7), hub.UserConnCount(8))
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
		if !hub.track() {
			t.Fatal("track")
		}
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
			userID := UserID(i%4 + 1)
			conn := newConn(nil, hub, strconv.Itoa(i), Identity{UserID: userID}, context.Background(), nil)
			if err := hub.Add(conn); err != nil {
				return
			}
			hub.SendToUsers([]UserID{userID, userID}, Event{Type: "typing.start", Data: map[string]int{"n": i}})
			hub.SendToUser(userID, Event{Type: "typing.start"})
			if i%2 == 0 {
				hub.KickConn(userID, conn.id)
			}
			hub.remove(conn)
		}(i)
	}
	wg.Wait()
	if hub.Len() != 0 {
		t.Fatalf("connections = %d", hub.Len())
	}
	for id := UserID(1); id <= 4; id++ {
		if hub.IsOnline(id) {
			t.Fatalf("user %d still online", id)
		}
	}
}

func TestHubConnCountConsistentUnderChurn(t *testing.T) {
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
			userID := UserID(i%8 + 1)
			id := "c" + strconv.Itoa(i)
			conn := newConn(nil, hub, id, Identity{UserID: userID}, context.Background(), nil)
			if err := hub.Add(conn); err != nil {
				return
			}
			hub.mu.RLock()
			sum := 0
			for _, set := range hub.conns {
				sum += len(set)
			}
			count := hub.connCount
			hub.mu.RUnlock()
			if sum != count {
				mismatch.Store(true)
			}
			if i%3 == 0 {
				hub.KickConn(userID, id)
			}
			hub.remove(conn)
		}(i)
	}
	wg.Wait()
	if mismatch.Load() {
		t.Fatal("connCount diverged from map sizes under churn")
	}
	if hub.Len() != 0 {
		t.Fatalf("leftover len=%d", hub.Len())
	}
}

func TestHubCloseDrains(t *testing.T) {
	hub, err := NewHub(DefaultConfig(), logger.Nop(), testKeys())
	if err != nil {
		t.Fatal(err)
	}
	conn := newConn(nil, hub, "a", Identity{UserID: 1}, context.Background(), nil)
	if !hub.track() {
		t.Fatal("track")
	}
	if err := hub.Add(conn); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if err := hub.Close(ctx); err == nil {
		t.Fatal("close returned before the idle connection was forced")
	}
	if hub.Len() != 0 {
		t.Fatalf("connections = %d", hub.Len())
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
	cfg = DefaultConfig()
	cfg.FrameRate = -1
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected negative frame rate to be rejected")
	}
	cfg = DefaultConfig()
	cfg.FrameBurst = -1
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected negative frame burst to be rejected")
	}
}

func TestAllowUnlimitedRate(t *testing.T) {
	hub, err := NewHub(DefaultConfig(), logger.Nop(), testKeys())
	if err != nil {
		t.Fatal(err)
	}
	conn := newConn(nil, hub, "a", Identity{UserID: 1}, context.Background(), nil)
	limit := Limit{Rate: 0, Burst: 1}
	if ok, wait := conn.Allow("k", limit); !ok || wait != 0 {
		t.Fatalf("first unlimited = %v %d", ok, wait)
	}
	if ok, wait := conn.Allow("k", limit); !ok || wait != 0 {
		t.Fatalf("second unlimited = %v %d", ok, wait)
	}
}

func TestSendToUsersDedupesByUserID(t *testing.T) {
	hub, err := NewHub(DefaultConfig(), logger.Nop(), testKeys())
	if err != nil {
		t.Fatal(err)
	}
	first := newConn(nil, hub, "same", Identity{UserID: 1}, context.Background(), nil)
	second := newConn(nil, hub, "same", Identity{UserID: 2}, context.Background(), nil)
	if err := hub.Add(first); err != nil {
		t.Fatal(err)
	}
	if err := hub.Add(second); err != nil {
		t.Fatal(err)
	}
	hub.SendToUsers([]UserID{1, 2}, Event{Type: "typing.start"})
	if takePayload(t, first) == nil || takePayload(t, second) == nil {
		t.Fatal("shared conn id skipped a user")
	}
	hub.SendToUsers([]UserID{1, 1}, Event{Type: "typing.start"})
	if takePayload(t, first) == nil {
		t.Fatal("deduped user was not delivered")
	}
	if got := takePayload(t, first); got != nil {
		t.Fatalf("duplicate user delivered twice: %s", got)
	}
}

func TestDefaultMaxConnsPerUser(t *testing.T) {
	if DefaultConfig().MaxConnsPerUser != 10 {
		t.Fatalf("default = %d", DefaultConfig().MaxConnsPerUser)
	}
	hub, err := NewHub(DefaultConfig(), logger.Nop(), testKeys())
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 10; i++ {
		if err := hub.Add(newConn(nil, hub, strconv.Itoa(i), Identity{UserID: 1}, context.Background(), nil)); err != nil {
			t.Fatal(err)
		}
	}
	err = hub.Add(newConn(nil, hub, "overflow", Identity{UserID: 1}, context.Background(), nil))
	if classify.Classify(err).Key != errs.WebsocketConnectionLimitKey {
		t.Fatalf("eleventh = %v", err)
	}
}

func TestKickReasonAndUnwrittenForce(t *testing.T) {
	cfg := DefaultConfig()
	cfg.WriteWait = 20 * time.Millisecond
	hub, err := NewHub(cfg, logger.Nop(), testKeys())
	if err != nil {
		t.Fatal(err)
	}
	conn := newConn(nil, hub, "a", Identity{UserID: 7}, context.Background(), nil)
	if err := hub.Add(conn); err != nil {
		t.Fatal(err)
	}
	if !hub.KickConn(7, "a") {
		t.Fatal("kick failed")
	}
	select {
	case frame := <-conn.send:
		if !frame.normalClose || frame.closeReason != closeKicked || frame.closeReason == closeShutdown {
			t.Fatalf("close = %+v", frame)
		}
	default:
		t.Fatal("kick did not queue a close")
	}
	time.Sleep(80 * time.Millisecond)
	if hub.Len() != 0 || hub.IsOnline(7) {
		t.Fatalf("unwritten kick left len=%d online=%v", hub.Len(), hub.IsOnline(7))
	}
}

func TestKickSkipsQueuedDispatch(t *testing.T) {
	hub, err := NewHub(DefaultConfig(), logger.Nop(), testKeys())
	if err != nil {
		t.Fatal(err)
	}
	conn := newConn(nil, hub, "a", Identity{UserID: 7}, context.Background(), nil)
	if err := hub.Add(conn); err != nil {
		t.Fatal(err)
	}
	handled := false
	conn.router = NewRouter(testKeys())
	conn.router.Handle("ping", func(*Context) (any, error) {
		handled = true
		return nil, nil
	})
	if !hub.KickConn(7, "a") {
		t.Fatal("kick failed")
	}
	conn.inbound <- inbound{Type: "ping", ID: "1"}
	close(conn.inbound)
	conn.dispatch()
	if handled {
		t.Fatal("kicked connection handled a frame")
	}
}

func TestReplyDropForcesConn(t *testing.T) {
	cfg := DefaultConfig()
	cfg.SendBuffer = 1
	cfg.WriteWait = 20 * time.Millisecond
	hub, err := NewHub(cfg, logger.Nop(), testKeys())
	if err != nil {
		t.Fatal(err)
	}
	conn := newConn(nil, hub, "a", Identity{UserID: 1}, context.Background(), nil)
	if err := hub.Add(conn); err != nil {
		t.Fatal(err)
	}
	if !conn.trySend(outbound{payload: []byte("full")}) {
		t.Fatal("fill failed")
	}
	before := metrics.DroppedSends()
	conn.reply(inbound{Type: "ping", ID: "1"}, map[string]bool{"ok": true}, nil)
	if metrics.DroppedSends() <= before {
		t.Fatal("reply drop was not counted")
	}
	if hub.lookup(1, "a") != nil {
		t.Fatal("failed reply left the connection registered")
	}
}

func TestNewConnForceDoesNotPanic(t *testing.T) {
	conn := NewConn(testKeys(), 4)
	conn.force()
	conn.force()
}

func TestExpiredOutboundForcesClose(t *testing.T) {
	keys := testKeys()
	keys.TokenExpired = errs.ValidationInvalidInputKey
	hub, err := NewHub(DefaultConfig(), logger.Nop(), keys)
	if err != nil {
		t.Fatal(err)
	}
	conn := newConn(nil, hub, "a", Identity{UserID: 1}, context.Background(), nil)
	frame := conn.expiredOutbound()
	if frame.closeCode != 0 || !frame.normalClose || frame.closeReason != closeTokenExpired {
		t.Fatalf("non-closing key = %+v", frame)
	}

	hub, err = NewHub(DefaultConfig(), logger.Nop(), testKeys())
	if err != nil {
		t.Fatal(err)
	}
	conn = newConn(nil, hub, "b", Identity{UserID: 1}, context.Background(), nil)
	frame = conn.expiredOutbound()
	if frame.closeCode == 0 || frame.normalClose {
		t.Fatalf("auth token expired = %+v", frame)
	}
}

func TestHubSendToSessionAndKickSession(t *testing.T) {
	hub, err := NewHub(DefaultConfig(), logger.Nop(), testKeys())
	if err != nil {
		t.Fatal(err)
	}
	phoneA := newConn(nil, hub, "a", Identity{UserID: 7, SessionID: 1, Platform: "ios"}, context.Background(), nil)
	phoneB := newConn(nil, hub, "b", Identity{UserID: 7, SessionID: 1, Platform: "ios"}, context.Background(), nil)
	laptop := newConn(nil, hub, "c", Identity{UserID: 7, SessionID: 2, Platform: "web"}, context.Background(), nil)
	other := newConn(nil, hub, "d", Identity{UserID: 8, SessionID: 1, Platform: "web"}, context.Background(), nil)
	for _, conn := range []*Conn{phoneA, phoneB, laptop, other} {
		if err := hub.Add(conn); err != nil {
			t.Fatal(err)
		}
	}
	if phoneA.SessionID() != 1 || laptop.SessionID() != 2 {
		t.Fatal("session id was not stored on the connection")
	}

	hub.SendToSession(7, 0, Event{Type: "session.revoked"})
	if takePayload(t, phoneA) != nil {
		t.Fatal("zero session id published")
	}

	hub.SendToSession(7, 1, Event{Type: "session.revoked", Data: map[string]int{"session_id": 1}})
	if takePayload(t, phoneA) == nil || takePayload(t, phoneB) == nil {
		t.Fatal("session fanout missed a tab")
	}
	if takePayload(t, laptop) != nil || takePayload(t, other) != nil {
		t.Fatal("session fanout leaked to another socket")
	}

	hub.SendToSession(7, 1, Event{Type: "session.revoked"})
	if n := hub.KickSession(7, 1); n != 2 {
		t.Fatalf("kick session = %d", n)
	}
	if takePayload(t, phoneA) == nil || takePayload(t, phoneB) == nil {
		t.Fatal("session.revoked was not queued before close")
	}
	if !phoneA.isKicked() || !phoneB.isKicked() {
		t.Fatal("session sockets were not kicked")
	}
	if laptop.isKicked() || other.isKicked() {
		t.Fatal("kick session closed another socket")
	}
	if hub.KickSession(7, 0) != 0 || hub.KickSession(7, 99) != 0 {
		t.Fatal("kick of missing session found sockets")
	}
}

func TestUserIDConverters(t *testing.T) {
	id := UserID(42)
	if id != 42 || id.Int64() != 42 {
		t.Fatalf("id = %v int64 = %d", id, id.Int64())
	}
	session := SessionID(9)
	if session != 9 || session.Int64() != 9 {
		t.Fatalf("session = %v int64 = %d", session, session.Int64())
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

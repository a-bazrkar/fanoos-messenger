//nolint:all // test file
package websocket

import (
	"context"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore/classify"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/metrics"
)

func TestHubRoomsUsersAndDrop(t *testing.T) {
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
	if err := hub.Join(first.id, RoomOf("conversation", 3)); err != nil {
		t.Fatal(err)
	}
	if err := hub.Join(other.id, RoomOf("conversation", 9)); err != nil {
		t.Fatal(err)
	}

	hub.PublishRoom(RoomOf("conversation", 3), Event{Type: "message.created", Data: map[string]int{"n": 1}})
	if got := takePayload(t, first); !strings.Contains(string(got), "message.created") {
		t.Fatalf("member payload = %s", got)
	}
	if got := takePayload(t, other); got != nil {
		t.Fatalf("other room received %s", got)
	}
	if got := takePayload(t, second); got != nil {
		t.Fatalf("unjoined connection received %s", got)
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
		hub.PublishRoom(RoomOf("conversation", 3), Event{Type: "message.created"})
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
	hub.PublishRoom(RoomOf("conversation", 3), Event{Type: "message.created", Data: map[string]int{"n": 2}})
	if got := takePayload(t, first); !strings.Contains(string(got), `"n":2`) {
		t.Fatalf("connection was not usable after the drop: %s", got)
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

func TestHubUsersDedupAndInvalidRooms(t *testing.T) {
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

	if RoomOf("", 4) != "" {
		t.Fatal("empty kind produced a room")
	}
	if err := hub.Join(conn.id, RoomOf("", 4)); classify.Classify(err).Key != errs.ValidationInvalidInputKey {
		t.Fatalf("empty room = %v", err)
	}
	if err := hub.Join(conn.id, Room("bad\nroom")); classify.Classify(err).Key != errs.ValidationInvalidInputKey {
		t.Fatalf("control room = %v", err)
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
			room := RoomOf("conversation", int64(i%3))
			_ = hub.Join(conn.id, room)
			hub.PublishRoom(room, Event{Type: "message.created", Data: map[string]int{"n": i}})
			hub.PublishUsers([]int64{conn.userID, conn.userID}, Event{Type: "typing.start"})
			hub.Leave(conn.id, room)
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

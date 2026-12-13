package websocket

import (
	"context"
	"sync"
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/metrics"
)

// Hub tracks open connections and users.
// Publish methods marshal once and do not wait for a slow socket.
type Hub struct {
	cfg    Config
	log    logger.Logger
	keys   Keys
	mu     sync.RWMutex
	conns  map[string]*Conn
	users  map[int64]map[string]*Conn
	closed bool
}

// NewHub validates cfg and keys and returns an empty hub.
func NewHub(cfg Config, log logger.Logger, keys Keys) (*Hub, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if err := keys.Validate(); err != nil {
		return nil, err
	}
	if log == nil {
		log = logger.Nop()
	}
	cfg.AllowedOrigins = append([]string(nil), cfg.AllowedOrigins...)
	return &Hub{
		cfg:   cfg,
		log:   log,
		keys:  keys,
		conns: map[string]*Conn{},
		users: map[int64]map[string]*Conn{},
	}, nil
}

// Add inserts c. It fails when the hub is closed or a connection cap is reached.
func (h *Hub) Add(c *Conn) error {
	if h == nil || c == nil || c.id == "" {
		return errcore.New(context.TODO(), h.keysOrEmpty().InvalidMessage)
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if err := h.rejectLocked(c.userID); err != nil {
		return err
	}
	if _, exists := h.conns[c.id]; exists {
		return errcore.New(c.context(), h.keys.Unavailable)
	}
	h.conns[c.id] = c
	if c.userID != 0 {
		set := h.users[c.userID]
		if set == nil {
			set = map[string]*Conn{}
			h.users[c.userID] = set
		}
		set[c.id] = c
	}
	metrics.WSConnectionOpened()
	h.log.WithLevel(logger.Info).
		Str("connection_id", c.id).
		Int64("user_id", c.userID).
		Str("platform", c.platform).
		Msg("websocket connected")
	return nil
}

func (h *Hub) admit(userID int64) error {
	if h == nil {
		return errcore.New(context.TODO(), h.keysOrEmpty().Unavailable)
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.rejectLocked(userID)
}

func (h *Hub) rejectLocked(userID int64) error {
	if h.closed {
		return errcore.New(context.TODO(), h.keys.Unavailable)
	}
	if h.cfg.MaxConnections > 0 && len(h.conns) >= h.cfg.MaxConnections {
		return errcore.New(context.TODO(), h.keys.ConnectionLimit)
	}
	if userID != 0 && h.cfg.MaxConnsPerUser > 0 && len(h.users[userID]) >= h.cfg.MaxConnsPerUser {
		return errcore.New(context.TODO(), h.keys.ConnectionLimit)
	}
	return nil
}

func (h *Hub) remove(c *Conn) {
	if h == nil || c == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	current, ok := h.conns[c.id]
	if !ok || current != c {
		return
	}
	delete(h.conns, c.id)
	if set := h.users[c.userID]; set != nil {
		delete(set, c.id)
		if len(set) == 0 {
			delete(h.users, c.userID)
		}
	}
	metrics.WSConnectionClosed()
	h.log.WithLevel(logger.Info).
		Str("connection_id", c.id).
		Int64("user_id", c.userID).
		Msg("websocket disconnected")
}

// PublishUser sends ev to every open socket for userID.
func (h *Hub) PublishUser(userID int64, ev Event) {
	if h == nil {
		return
	}
	h.PublishUsers([]int64{userID}, ev)
}

// PublishUsers sends ev once to each open socket owned by the given users.
func (h *Hub) PublishUsers(userIDs []int64, ev Event) {
	if h == nil {
		return
	}
	h.mu.RLock()
	seen := map[string]struct{}{}
	targets := make([]*Conn, 0)
	for _, userID := range userIDs {
		for id, c := range h.users[userID] {
			if _, ok := seen[id]; ok {
				continue
			}
			seen[id] = struct{}{}
			targets = append(targets, c)
		}
	}
	h.mu.RUnlock()
	h.publish(targets, ev)
}

func (h *Hub) publish(targets []*Conn, ev Event) {
	if h == nil || len(targets) == 0 {
		return
	}
	payload, err := marshalEvent(context.Background(), ev, h.keys)
	if err != nil {
		h.log.WithLevel(logger.Error).Err(err).Str("type", ev.Type).Msg("websocket publish failed")
		return
	}
	for _, c := range targets {
		if c.trySend(outbound{payload: payload}) {
			continue
		}
		if !c.isClosed() {
			metrics.WSSendDropped()
		}
	}
}

// Kick closes one connection. The close is immediate when the send buffer is full.
func (h *Hub) Kick(connID string) bool {
	c := h.conn(connID)
	if c == nil {
		return false
	}
	if !c.trySend(outbound{normalClose: true}) {
		c.force()
	}
	return true
}

// KickUser closes every connection for userID and returns how many it found.
func (h *Hub) KickUser(userID int64) int {
	if h == nil {
		return 0
	}
	h.mu.RLock()
	set := h.users[userID]
	conns := make([]*Conn, 0, len(set))
	for _, c := range set {
		conns = append(conns, c)
	}
	h.mu.RUnlock()
	for _, c := range conns {
		if !c.trySend(outbound{normalClose: true}) {
			c.force()
		}
	}
	return len(conns)
}

// IsOnline reports whether this hub has at least one open socket for userID.
// It is local to this process only.
func (h *Hub) IsOnline(userID int64) bool {
	return h.UserConnCount(userID) > 0
}

// UserConnCount returns how many open sockets this hub holds for userID.
// It is local to this process only.
func (h *Hub) UserConnCount(userID int64) int {
	if h == nil || userID == 0 {
		return 0
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.users[userID])
}

func (h *Hub) conn(id string) *Conn {
	if h == nil {
		return nil
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.conns[id]
}

// Close stops new connections, tells open sockets the server is shutting down, and waits.
// A canceled ctx forces the remaining sockets closed and returns ctx.Err().
func (h *Hub) Close(ctx context.Context) error {
	if h == nil {
		return nil
	}
	if ctx == nil {
		ctx = context.Background()
	}
	h.mu.Lock()
	h.closed = true
	conns := make([]*Conn, 0, len(h.conns))
	for _, c := range h.conns {
		conns = append(conns, c)
	}
	h.mu.Unlock()
	for _, c := range conns {
		c.shutdown()
	}
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		if h.count() == 0 {
			return nil
		}
		select {
		case <-ctx.Done():
			h.forceAll()
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func (h *Hub) count() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.conns)
}

// Len returns the number of open connections.
func (h *Hub) Len() int {
	return h.count()
}

// ConnectionIDs returns the ids of open connections.
func (h *Hub) ConnectionIDs() []string {
	if h == nil {
		return nil
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	ids := make([]string, 0, len(h.conns))
	for id := range h.conns {
		ids = append(ids, id)
	}
	return ids
}

func (h *Hub) forceAll() {
	h.mu.RLock()
	conns := make([]*Conn, 0, len(h.conns))
	for _, c := range h.conns {
		conns = append(conns, c)
	}
	h.mu.RUnlock()
	for _, c := range conns {
		c.force()
	}
}

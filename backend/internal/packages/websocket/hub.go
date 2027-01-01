package websocket

import (
	"context"
	"sync"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/metrics"
)

// Hub tracks open connections by user.
// SendToUser / SendToUsers marshal once and do not wait for a slow socket.
type Hub struct {
	cfg          Config
	log          logger.Logger
	keys         Keys
	mu           sync.RWMutex
	live         sync.WaitGroup
	conns        map[UserID]map[string]*Conn
	byID         map[string]*Conn
	connCount    int
	closed       bool
	onDisconnect OnDisconnect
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
		conns: map[UserID]map[string]*Conn{},
		byID:  map[string]*Conn{},
	}, nil
}

// Add inserts c. It fails when the hub is closed, the user is zero, or a connection cap is reached.
func (h *Hub) Add(c *Conn) error {
	if c.id == "" || c.userID == 0 {
		return errcore.New(context.TODO(), h.keys.InvalidMessage)
	}
	h.mu.Lock()
	if err := h.rejectLocked(c.userID); err != nil {
		h.mu.Unlock()
		return err
	}
	set := h.conns[c.userID]
	if _, exists := set[c.id]; exists {
		h.mu.Unlock()
		return errcore.New(c.context(), h.keys.Unavailable)
	}
	if set == nil {
		set = map[string]*Conn{}
		h.conns[c.userID] = set
	}
	set[c.id] = c
	h.byID[c.id] = c
	h.connCount++
	h.mu.Unlock()
	metrics.WSConnectionOpened()
	h.log.WithLevel(logger.Info).
		Str("connection_id", c.id).
		Int64("user_id", c.userID.Int64()).
		Str("platform", c.platform).
		Msg("websocket connected")
	return nil
}

// track counts one connection that the server will either start or release.
// A closed hub does not increment.
func (h *Hub) track() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return false
	}
	h.live.Add(1)
	return true
}

func (h *Hub) admit(userID UserID) error {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.rejectLocked(userID)
}

func (h *Hub) rejectLocked(userID UserID) error {
	if h.closed {
		return errcore.New(context.TODO(), h.keys.Unavailable)
	}
	if h.cfg.MaxConnections > 0 && h.connCount >= h.cfg.MaxConnections {
		return errcore.New(context.TODO(), h.keys.ConnectionLimit)
	}
	if h.cfg.MaxConnsPerUser > 0 && len(h.conns[userID]) >= h.cfg.MaxConnsPerUser {
		return errcore.New(context.TODO(), h.keys.ConnectionLimit)
	}
	return nil
}

func (h *Hub) remove(c *Conn) bool {
	h.mu.Lock()
	set := h.conns[c.userID]
	if set[c.id] != c {
		h.mu.Unlock()
		return false
	}
	delete(set, c.id)
	delete(h.byID, c.id)
	if len(set) == 0 {
		delete(h.conns, c.userID)
	}
	h.connCount--
	h.mu.Unlock()
	metrics.WSConnectionClosed()
	h.log.WithLevel(logger.Info).
		Str("connection_id", c.id).
		Int64("user_id", c.userID.Int64()).
		Msg("websocket disconnected")
	return true
}

// SendToUser sends ev to every open socket for userID.
func (h *Hub) SendToUser(userID UserID, ev Event) {
	h.SendToUsers([]UserID{userID}, ev)
}

// SendToUsers sends ev once to each open socket owned by the given users.
func (h *Hub) SendToUsers(userIDs []UserID, ev Event) {
	h.mu.RLock()
	seen := map[UserID]struct{}{}
	targets := make([]*Conn, 0)
	for _, userID := range userIDs {
		if _, ok := seen[userID]; ok {
			continue
		}
		seen[userID] = struct{}{}
		for _, c := range h.conns[userID] {
			targets = append(targets, c)
		}
	}
	h.mu.RUnlock()
	h.publish(targets, ev)
}

// SendToSession sends ev to every open socket for userID on sessionID.
// A zero session id sends nothing.
func (h *Hub) SendToSession(userID UserID, sessionID SessionID, ev Event) {
	h.publish(h.sessionConns(userID, sessionID), ev)
}

// SendToConns sends ev once to each open socket whose connection id is in connIDs.
func (h *Hub) SendToConns(connIDs []string, ev Event) {
	if len(connIDs) == 0 {
		return
	}
	h.mu.RLock()
	seen := make(map[string]struct{}, len(connIDs))
	targets := make([]*Conn, 0, len(connIDs))
	for _, connID := range connIDs {
		if _, ok := seen[connID]; ok {
			continue
		}
		seen[connID] = struct{}{}
		if c := h.byID[connID]; c != nil {
			targets = append(targets, c)
		}
	}
	h.mu.RUnlock()
	h.publish(targets, ev)
}

func (h *Hub) publish(targets []*Conn, ev Event) {
	if len(targets) == 0 {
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
			c.force()
		}
	}
}

// KickConn closes one connection for userID. The close is immediate when the send buffer is full.
func (h *Hub) KickConn(userID UserID, connID string) bool {
	c := h.lookup(userID, connID)
	if c == nil {
		return false
	}
	c.kick()
	return true
}

// KickSession closes every connection for userID on sessionID and returns how many it found.
func (h *Hub) KickSession(userID UserID, sessionID SessionID) int {
	conns := h.sessionConns(userID, sessionID)
	for _, c := range conns {
		c.kick()
	}
	return len(conns)
}

// KickUser closes every connection for userID and returns how many it found.
func (h *Hub) KickUser(userID UserID) int {
	h.mu.RLock()
	set := h.conns[userID]
	conns := make([]*Conn, 0, len(set))
	for _, c := range set {
		conns = append(conns, c)
	}
	h.mu.RUnlock()
	for _, c := range conns {
		c.kick()
	}
	return len(conns)
}

// IsOnline reports whether this hub has at least one open socket for userID.
// It is local to this process only.
func (h *Hub) IsOnline(userID UserID) bool {
	return h.UserConnCount(userID) > 0
}

// UserConnCount returns how many open sockets this hub holds for userID.
// It is local to this process only.
func (h *Hub) UserConnCount(userID UserID) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.conns[userID])
}

// UserConnIDs returns the connection ids currently held for userID.
func (h *Hub) UserConnIDs(userID UserID) []string {
	h.mu.RLock()
	defer h.mu.RUnlock()
	set := h.conns[userID]
	if len(set) == 0 {
		return nil
	}
	ids := make([]string, 0, len(set))
	for id := range set {
		ids = append(ids, id)
	}
	return ids
}

// HasConn reports whether connID is currently held for userID on this hub.
func (h *Hub) HasConn(userID UserID, connID string) bool {
	return h.lookup(userID, connID) != nil
}

func (h *Hub) lookup(userID UserID, connID string) *Conn {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.conns[userID][connID]
}

func (h *Hub) sessionConns(userID UserID, sessionID SessionID) []*Conn {
	h.mu.RLock()
	defer h.mu.RUnlock()
	set := h.conns[userID]
	conns := make([]*Conn, 0, len(set))
	for _, c := range set {
		if c.sessionID == sessionID {
			conns = append(conns, c)
		}
	}
	return conns
}

// Close stops new connections, tells open sockets the server is shutting down, and waits.
// A canceled ctx forces the remaining sockets closed and returns ctx.Err().
func (h *Hub) Close(ctx context.Context) error {
	h.mu.Lock()
	h.closed = true
	conns := h.allLocked()
	h.mu.Unlock()
	for _, c := range conns {
		c.shutdown()
	}
	done := make(chan struct{})
	go func() {
		h.live.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		h.forceAll()
		return ctx.Err()
	}
}

// Len returns the number of open connections.
func (h *Hub) Len() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.connCount
}

func (h *Hub) allLocked() []*Conn {
	conns := make([]*Conn, 0, h.connCount)
	for _, set := range h.conns {
		for _, c := range set {
			conns = append(conns, c)
		}
	}
	return conns
}

func (h *Hub) forceAll() {
	h.mu.RLock()
	conns := h.allLocked()
	h.mu.RUnlock()
	for _, c := range conns {
		c.force()
	}
}

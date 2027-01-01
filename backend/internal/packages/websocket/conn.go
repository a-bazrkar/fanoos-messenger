package websocket

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore/classify"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore/recovery"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore/transport"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/metrics"
	gorillaws "github.com/gorilla/websocket"
	"golang.org/x/time/rate"
)

// Identity is the user attached to a connection at upgrade time.
type Identity struct {
	UserID    UserID
	SessionID SessionID
	Platform  string
	ExpiresAt time.Time
}

type outbound struct {
	payload     []byte
	closeCode   int
	closeReason string
	normalClose bool
}

type connectState uint8

const (
	connectNone connectState = iota
	connectPending
	connectReady
	connectFailed
)

// Conn is one accepted socket. UserID, SessionID, and Platform do not change after creation.
type Conn struct {
	id             string
	userID         UserID
	sessionID      SessionID
	platform       string
	expiresAt      time.Time
	raw            *gorillaws.Conn
	hub            *Hub
	router         *Router
	log            logger.Logger
	cfg            Config
	base           context.Context
	cancel         context.CancelFunc
	send           chan outbound
	inbound        chan inbound
	done           chan struct{}
	mu             sync.Mutex
	closed         bool
	kicked         bool
	connState      connectState
	exited         bool
	limiters       map[string]*rate.Limiter
	startOnce      sync.Once
	exitOnce       sync.Once
	disconnectOnce sync.Once
	rawOnce        sync.Once
}

func newConn(raw *gorillaws.Conn, hub *Hub, id string, identity Identity, parent context.Context, router *Router) *Conn {
	parent = context.WithoutCancel(parent)
	parent = errcore.WithConnectionID(parent, id)
	parent = errcore.WithUserID(parent, identity.UserID.Int64())
	ctx, cancel := context.WithCancel(parent)
	return &Conn{
		id:        id,
		userID:    identity.UserID,
		sessionID: identity.SessionID,
		platform:  identity.Platform,
		expiresAt: identity.ExpiresAt,
		raw:       raw,
		hub:       hub,
		router:    router,
		log:       hub.log,
		cfg:       hub.cfg,
		base:      ctx,
		cancel:    cancel,
		send:      make(chan outbound, hub.cfg.SendBuffer),
		inbound:   make(chan inbound, hub.cfg.InboundBuffer),
		done:      make(chan struct{}),
	}
}

func newID() string {
	var buf [16]byte
	rand.Read(buf[:])
	return hex.EncodeToString(buf[:])
}

// ID returns the connection id.
func (c *Conn) ID() string {
	return c.id
}

// UserID returns the authenticated user. Zero means the connection has no user.
func (c *Conn) UserID() UserID {
	return c.userID
}

// SessionID returns the authenticated session captured at upgrade. Zero means none was set.
func (c *Conn) SessionID() SessionID {
	return c.sessionID
}

// Platform returns the optional client platform captured at upgrade.
func (c *Conn) Platform() string {
	return c.platform
}

// ExpiresAt returns the access-token expiry captured at upgrade.
// The zero time means the server was not given an expiry.
func (c *Conn) ExpiresAt() time.Time {
	return c.expiresAt
}

func (c *Conn) context() context.Context {
	return c.base
}

func (c *Conn) trySend(frame outbound) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return false
	}
	select {
	case c.send <- frame:
		return true
	default:
		return false
	}
}

func (c *Conn) sendWait(frame outbound) bool {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return false
	}
	select {
	case c.send <- frame:
		c.mu.Unlock()
		return true
	default:
		c.mu.Unlock()
	}
	timer := time.NewTimer(c.cfg.WriteWait)
	defer timer.Stop()
	select {
	case c.send <- frame:
		return true
	case <-timer.C:
		return false
	case <-c.done:
		return false
	}
}

func (c *Conn) isClosed() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.closed
}

func (c *Conn) isKicked() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.kicked
}

func (c *Conn) kick() {
	c.mu.Lock()
	c.kicked = true
	wait := c.cfg.WriteWait
	c.mu.Unlock()
	if !c.trySend(outbound{normalClose: true, closeReason: closeKicked}) {
		c.force()
		return
	}
	time.AfterFunc(wait, func() {
		if !c.isClosed() {
			c.force()
		}
	})
}

func (c *Conn) expired() bool {
	if c.expiresAt.IsZero() {
		return false
	}
	return !time.Now().Before(c.expiresAt)
}

func (c *Conn) stop() {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	c.closed = true
	close(c.done)
	c.mu.Unlock()
	c.cancel()
}

func (c *Conn) beginConnect() {
	c.mu.Lock()
	c.connState = connectPending
	c.mu.Unlock()
}

func (c *Conn) finishConnect(ok bool) {
	c.mu.Lock()
	if ok {
		c.connState = connectReady
	} else {
		c.connState = connectFailed
	}
	fire := ok && c.exited
	c.mu.Unlock()
	if fire && c.hub.onDisconnect != nil {
		c.disconnectOnce.Do(func() {
			c.hub.onDisconnect(context.WithoutCancel(c.context()), c)
		})
	}
}

func (c *Conn) exit() {
	c.exitOnce.Do(func() {
		removed := c.hub.remove(c)
		fire := false
		if removed {
			c.mu.Lock()
			c.exited = true
			fire = c.connState == connectNone || c.connState == connectReady
			c.mu.Unlock()
		}
		if fire && c.hub.onDisconnect != nil {
			c.disconnectOnce.Do(func() {
				c.hub.onDisconnect(c.context(), c)
			})
		}
		c.stop()
	})
}

func (c *Conn) closeRaw() {
	c.rawOnce.Do(func() {
		if c.raw != nil {
			_ = c.raw.Close()
		}
	})
}

func (c *Conn) force() {
	c.exit()
	c.closeRaw()
}

func (c *Conn) shutdown() {
	payload, err := marshalEvent(c.context(), Event{
		Type: eventClosing,
		Data: map[string]string{"reason": closeShutdown},
	}, c.keys())
	if err != nil || !c.trySend(outbound{payload: payload, normalClose: true, closeReason: closeShutdown}) {
		c.force()
	}
}

func (c *Conn) start() {
	c.startOnce.Do(func() {
		cc := recovery.ConnContext{
			ConnectionID: c.id,
			UserID:       c.userID.Int64(),
		}
		cc.RequestID, _ = errcore.RequestID(c.base)
		var pumps sync.WaitGroup
		pumps.Add(3)
		go func() {
			defer pumps.Done()
			defer c.closeRaw()
			defer c.exit()
			defer close(c.inbound)
			recovery.Do(c.log, c.raw, cc, c.readLoop)
		}()
		go func() {
			defer pumps.Done()
			c.run(cc, c.writeLoop)
		}()
		go func() {
			defer pumps.Done()
			c.run(cc, c.dispatch)
		}()
		go func() {
			pumps.Wait()
			c.hub.live.Done()
		}()
	})
}

func (c *Conn) run(cc recovery.ConnContext, fn func()) {
	defer c.closeRaw()
	defer c.exit()
	recovery.Do(c.log, c.raw, cc, fn)
}

func (c *Conn) enqueueError(msg inbound, err error, wait bool) {
	frame := c.errorOutbound(msg, err)
	sent := false
	if wait {
		sent = c.sendWait(frame)
	} else {
		sent = c.trySend(frame)
	}
	if sent {
		return
	}
	if !c.isClosed() {
		metrics.WSSendDropped()
		c.force()
	}
}

func (c *Conn) errorOutbound(msg inbound, err error) outbound {
	class := classify.Classify(err)
	if !isLogged(err) {
		classify.Log(c.log, class, c.context(), classify.Scope{
			Transport: "websocket",
			Component: "websocket",
			Method:    msg.Type,
		})
	}
	frame := outbound{}
	if decision, ok := transport.CloseDecision(class); ok {
		frame.closeCode = decision.Code
		frame.closeReason = decision.Reason
	}
	if class.Socket == errcore.CloseWithoutEvent {
		return frame
	}
	payload, merr := encodeError(msg.ID, class)
	if merr != nil {
		return frame
	}
	frame.payload = payload
	return frame
}

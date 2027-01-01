package websocket

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore/classify"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore/transport"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	gorillaws "github.com/gorilla/websocket"
)

// Authenticator resolves the caller before the protocol upgrade.
// A non-nil error becomes an HTTP response and the socket is not opened.
type Authenticator func(*http.Request) (Identity, error)

// OnConnect runs after the connection is registered and before it reads frames.
// A non-nil error closes that socket.
// The write pump has not started, so a publish only fills the send buffer.
// Do not call sendWait or push a large backlog from this hook.
type OnConnect func(context.Context, *Conn) error

// OnDisconnect runs after a registered connection is removed from the hub.
// The connection context is still live. Keep the hook short.
type OnDisconnect func(context.Context, *Conn)

// Server accepts WebSocket upgrades.
type Server struct {
	hub          *Hub
	router       *Router
	auth         Authenticator
	onConnect    OnConnect
	onDisconnect OnDisconnect
	log          logger.Logger
	upgrader     gorillaws.Upgrader
}

// Option changes a server before it starts.
type Option func(*Server)

// WithOnConnect sets the hook invoked after a connection is registered.
func WithOnConnect(fn OnConnect) Option {
	return func(s *Server) {
		s.onConnect = fn
	}
}

// WithOnDisconnect sets the hook invoked after a registered connection is removed.
func WithOnDisconnect(fn OnDisconnect) Option {
	return func(s *Server) {
		s.onDisconnect = fn
	}
}

// NewServer builds a server that requires auth and answers ping.
// The caller mounts transport/ws/middleware Access and Recovery on Router.
func NewServer(hub *Hub, log logger.Logger, auth Authenticator, opts ...Option) (*Server, error) {
	if hub == nil {
		return nil, errors.New("websocket: nil hub")
	}
	if auth == nil {
		return nil, errors.New("websocket: nil authenticator")
	}
	if log == nil {
		log = logger.Nop()
	}
	s := &Server{
		hub:    hub,
		router: NewRouter(hub.keys),
		auth:   auth,
		log:    log,
	}
	for _, opt := range opts {
		opt(s)
	}
	s.hub.onDisconnect = s.onDisconnect
	s.router.Handle("ping", ping)
	s.upgrader = gorillaws.Upgrader{
		HandshakeTimeout: hub.cfg.HandshakeTimeout,
		CheckOrigin: func(r *http.Request) bool {
			return allowOrigin(s.hub.cfg, r)
		},
	}
	return s, nil
}

// Router returns the method router. Handlers added later share the default middleware.
func (s *Server) Router() *Router {
	return s.router
}

// ServeHTTP authenticates the request and upgrades it.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx := errcore.WithMethod(r.Context(), r.Method)
	ctx = errcore.WithPath(ctx, r.URL.Path)
	if !allowOrigin(s.hub.cfg, r) {
		writeHTTPError(s.log, w, r, errcore.New(ctx, s.hub.keys.Forbidden))
		return
	}
	identity, err := s.auth(r)
	if err != nil {
		writeHTTPError(s.log, w, r, err)
		return
	}
	if identity.UserID == 0 {
		writeHTTPError(s.log, w, r, errcore.New(ctx, s.hub.keys.Unauthorized))
		return
	}
	if !validPlatform(identity.Platform) {
		writeHTTPError(s.log, w, r, errcore.New(ctx, s.hub.keys.InvalidInput))
		return
	}
	if !identity.ExpiresAt.IsZero() && !time.Now().Before(identity.ExpiresAt) {
		writeHTTPError(s.log, w, r, errcore.New(ctx, s.hub.keys.TokenExpired))
		return
	}
	if err := s.hub.admit(identity.UserID); err != nil {
		writeHTTPError(s.log, w, r, err)
		return
	}
	raw, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		s.log.WithLevel(logger.Warn).Err(err).Msg("websocket upgrade failed")
		return
	}
	conn := newConn(raw, s.hub, newID(), identity, ctx, s.router)
	if !s.hub.track() {
		s.failConn(conn, errcore.New(ctx, s.hub.keys.Unavailable))
		return
	}
	started := false
	defer func() {
		if !started {
			conn.closeRaw()
			conn.exit()
			s.hub.live.Done()
		}
	}()
	if err := s.hub.Add(conn); err != nil {
		s.failConn(conn, err)
		return
	}
	if s.onConnect != nil {
		conn.beginConnect()
		connectOK := false
		func() {
			defer func() {
				conn.finishConnect(connectOK)
			}()
			connectCtx, cancel := context.WithTimeout(conn.context(), s.hub.cfg.HandshakeTimeout)
			defer cancel()
			if err := s.onConnect(connectCtx, conn); err != nil {
				s.failConn(conn, err)
				return
			}
			connectOK = true
		}()
		if !connectOK {
			return
		}
	}
	if conn.isClosed() {
		return
	}
	started = true
	conn.start()
}

func (s *Server) failConn(conn *Conn, err error) {
	class := classify.Classify(err)
	ctx := conn.context()
	classify.Log(s.log, class, ctx, classify.Scope{Transport: "websocket", Component: "websocket"})
	_ = conn.raw.SetWriteDeadline(time.Now().Add(s.hub.cfg.WriteWait))
	_ = transport.Respond(conn.raw, class)
	conn.closeRaw()
	conn.exit()
}

func ping(c *Context) (any, error) {
	return map[string]int64{"server_time": time.Now().UnixMilli()}, nil
}

func allowOrigin(cfg Config, r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	for _, allowed := range cfg.AllowedOrigins {
		if origin == allowed {
			return true
		}
	}
	return false
}

func validPlatform(platform string) bool {
	if len(platform) > 32 {
		return false
	}
	for _, r := range platform {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_', r == '-':
		default:
			return false
		}
	}
	return true
}

func writeHTTPError(log logger.Logger, w http.ResponseWriter, r *http.Request, err error) {
	class := classify.Classify(err)
	scope := classify.Scope{
		Transport: "http",
		Component: "websocket",
		Method:    r.Method,
		Path:      r.URL.Path,
	}
	classify.Log(log, class, r.Context(), scope)
	w.Header().Set("Content-Type", "application/json")
	status := class.HTTPStatus
	if status < 400 || status > 599 {
		status = http.StatusInternalServerError
	}
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(transport.HTTPBody{Error: transport.Public(class)})
}

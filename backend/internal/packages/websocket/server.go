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

// Server accepts WebSocket upgrades.
type Server struct {
	hub       *Hub
	router    *Router
	auth      Authenticator
	onConnect OnConnect
	log       logger.Logger
	upgrader  gorillaws.Upgrader
}

// Option changes a server before it starts.
type Option func(*Server)

// WithOnConnect sets the hook invoked after a connection is registered.
func WithOnConnect(fn OnConnect) Option {
	return func(s *Server) {
		if s != nil {
			s.onConnect = fn
		}
	}
}

// NewServer builds a server that requires auth and answers ping.
// The caller mounts middleware/ws Recovery, Access, and RequireUser on Router.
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
		if opt != nil {
			opt(s)
		}
	}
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
	if s == nil {
		return nil
	}
	return s.router
}

// ServeHTTP authenticates the request and upgrades it.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if s == nil || s.hub == nil || s.auth == nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	ctx := requestContext(r)
	if r != nil {
		ctx = errcore.WithMethod(ctx, r.Method)
		if r.URL != nil {
			ctx = errcore.WithPath(ctx, r.URL.Path)
		}
	}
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
	id, err := newID()
	if err != nil {
		s.failRaw(ctx, raw, errcore.Wrap(ctx, errcore.InternalUnexpectedErrorKey, err))
		return
	}
	conn := newConn(raw, s.hub, id, identity, ctx, s.router)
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
		connectCtx, cancel := context.WithTimeout(conn.context(), s.hub.cfg.HandshakeTimeout)
		defer cancel()
		if err := s.onConnect(connectCtx, conn); err != nil {
			s.failConn(conn, err)
			return
		}
	}
	if conn.isClosed() {
		return
	}
	started = true
	conn.start()
}

func (s *Server) failRaw(ctx context.Context, raw *gorillaws.Conn, err error) {
	if ctx == nil {
		ctx = context.Background()
	}
	class := classify.Classify(err)
	classify.Log(s.log, class, ctx, classify.Scope{Transport: "websocket", Component: "websocket"})
	if raw != nil {
		_ = raw.SetWriteDeadline(time.Now().Add(s.hub.cfg.WriteWait))
		_ = transport.Respond(raw, class)
		_ = raw.Close()
	}
}

func (s *Server) failConn(conn *Conn, err error) {
	class := classify.Classify(err)
	ctx := context.Background()
	if conn != nil {
		ctx = conn.context()
	}
	classify.Log(s.log, class, ctx, classify.Scope{Transport: "websocket", Component: "websocket"})
	if conn != nil && conn.raw != nil {
		_ = conn.raw.SetWriteDeadline(time.Now().Add(s.hub.cfg.WriteWait))
		_ = transport.Respond(conn.raw, class)
	}
	if conn != nil {
		conn.closeRaw()
		conn.exit()
	}
}

func ping(c *Context) (any, error) {
	return map[string]int64{"server_time": time.Now().Unix()}, nil
}

func allowOrigin(cfg Config, r *http.Request) bool {
	if r == nil {
		return false
	}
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

func requestContext(r *http.Request) context.Context {
	if r == nil || r.Context() == nil {
		return context.Background()
	}
	return r.Context()
}

func writeHTTPError(log logger.Logger, w http.ResponseWriter, r *http.Request, err error) {
	if log == nil {
		log = logger.Nop()
	}
	class := classify.Classify(err)
	scope := classify.Scope{Transport: "http", Component: "websocket"}
	if r != nil {
		scope.Method = r.Method
		if r.URL != nil {
			scope.Path = r.URL.Path
		}
	}
	classify.Log(log, class, requestContext(r), scope)
	if w == nil {
		return
	}
	w.Header().Set("Content-Type", "application/json")
	status := class.HTTPStatus
	if status < 400 || status > 599 {
		status = http.StatusInternalServerError
	}
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(transport.HTTPBody{Error: transport.Public(class)})
}

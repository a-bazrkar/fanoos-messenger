# WebSocket public APIs

Exported surface of `internal/packages/websocket`. How to wire it: [websocket.md](websocket.md).

`Hub` and `Conn` have **no exported fields** — you talk to them only through methods. The server constructs real `Conn`s; app code usually holds a `*Hub` for `SendToUser` / kick / presence and uses `*Context` / `*Conn` inside handlers.

---

## Types

```go
type UserID int64
```
Typed user id on a socket. Cast with `UserID(n)`; use `.Int64()` for logs/SQL.

```go
type DeviceID int64
```
Typed device id on a socket. Cast with `DeviceID(n)`; use `.Int64()` for logs/SQL. Zero means the authenticator did not set a device.

```go
type Identity struct {
    UserID    UserID
    DeviceID  DeviceID
    Platform  string
    ExpiresAt time.Time
}
```
What your `Authenticator` returns at upgrade. `DeviceID` is the login device from the access token; needed for `SendToDevice` / `KickDevice`. `Platform` is an optional client label you set (e.g. query `?platform=ios`) — max 32 chars `[A-Za-z0-9_-]`; empty is fine. Zero `ExpiresAt` → socket never expires mid-session.

```go
type Event struct {
    Type string
    Data any
}
```
Server → client push. Wire: `{"type","data"}` (no `id`). Pass to `SendToUser` / `SendToUsers`.

```go
type Config struct {
    WriteWait, PongWait, PingPeriod, HandshakeTimeout time.Duration
    MaxMessageSize                                   int64
    SendBuffer, InboundBuffer                        int
    MaxConnections, MaxConnsPerUser                  int
    FrameRate                                        float64
    FrameBurst                                       int
    AllowedOrigins                                   []string
}
```
Hub/server limits. Zero `MaxConnections` / `MaxConnsPerUser` = unlimited. Prefer `DefaultConfig()` then tweak.

```go
type Keys struct {
    InvalidMessage, MethodNotFound, ConnectionLimit errcore.Key
    Unauthorized, Forbidden, TokenExpired           errcore.Key
    InvalidInput, MissingField, RateLimited         errcore.Key
    Unavailable                                     errcore.Key
}
```
Fill from your error catalog when calling `NewHub` (package does not import `internal/errs`).

```go
type Limit struct {
    Rate  float64 // events/sec; ≤0 = unlimited
    Burst int     // <1 treated as 1
}
```
Token bucket for `Conn.Allow` or rate-limit middleware.

```go
type Context struct {
    context.Context // request-scoped ctx for this frame
    Conn *Conn      // socket that sent the frame
}
```
What every inbound handler receives. Use `Bind` + `Conn.UserID()` here; return `(result, err)` for the reply path.

```go
type Conn struct { /* no exported fields */ }
```
One open socket. Identity is fixed at upgrade. In handlers: `c.Conn`. Do not invent your own for production traffic — use `NewConn` only in tests/middleware stubs.

```go
type Hub struct { /* no exported fields */ }
```
This process’s map of `UserID → open Conns`. Own one per process. Call `SendToUser` / kick / presence / `Close` on it. Invisible to other nodes.

```go
type Server struct { /* no exported fields */ }
```
HTTP upgrade + inbound router. Mount as `http.Handler`. Get the router with `Router()`.

```go
type Router struct { /* no exported fields */ }
```
Client → server only: inbound `type` → handler. Not used for pushes.

```go
type Group struct { /* no exported fields */ }
```
Handlers that share extra middleware (`Router.Group`).

```go
type Handler    func(*Context) (any, error)
type Middleware func(Handler) Handler
type Authenticator func(*http.Request) (Identity, error)
type OnConnect     func(context.Context, *Conn) error
type Option        func(*Server)
```
`Handler`: return value + client `id` → success frame to **this** socket; empty `id` + nil error → no success frame; non-nil error → error frame. `Authenticator` failure → HTTP JSON, no upgrade. `OnConnect` failure → that socket closes before pumps.

---

## Constants

```go
const EventClosing = "connection.closing"
```
`type` of the last push before a graceful hub shutdown close.

---

## Constructors

```go
func DefaultConfig() Config
```
Baseline timeouts/buffers/caps. Use when env left zeros (process env does not merge these).

```go
func (c Config) Validate() error
```
Called by `NewHub`; fails if pumps would break (e.g. `PingPeriod >= PongWait`).

```go
func (k Keys) Validate() error
```
Called by `NewHub`; fails if any key is empty.

```go
func NewHub(cfg Config, log logger.Logger, keys Keys) (*Hub, error)
```
Construct at process start; keep the `*Hub` for the publisher and for `NewServer`.

```go
func NewServer(hub *Hub, log logger.Logger, auth Authenticator, opts ...Option) (*Server, error)
```
Construct next to the hub; registers built-in `ping`. Mount on `/ws` (or similar).

```go
func WithOnConnect(fn OnConnect) Option
```
Optional post-register hook (before read pump). Keep it short; do not block on slow clients.

```go
func WithOnDisconnect(fn OnDisconnect) Option
```
Optional hook after a registered socket is removed from the hub. The connection context is still live. Keep it short.

```go
func NewRouter(keys Keys) *Router
```
Rarely needed — prefer `server.Router()`.

```go
func NewContext(ctx context.Context, conn *Conn, method, id string) *Context
```
Tests / middleware unit tests: fake one inbound frame.

```go
func NewConn(keys Keys, userID UserID) *Conn
```
Tests / middleware unit tests: stub socket with no websocket.Conn.

```go
func MarkLogged(err error) error
```
Wrap after you already logged so the connection path skips a second `classify.Log`.

```go
func Chain(middlewares ...Middleware) Middleware
```
Compose middleware; first arg runs outermost.

---

## Hub — when to call

Hold the hub in a publisher / service dependency. Handlers do **not** need it for request/response (just return). Use the hub after a write when other devices/users must be notified, or for admin/session control.

```go
func (h *Hub) Add(c *Conn) error
```
Internal to upgrade (`Server` calls it). App code almost never calls this.

```go
func (h *Hub) SendToUser(userID UserID, ev Event)
func (h *Hub) SendToUsers(userIDs []UserID, ev Event)
```
**Fan-out push** after something happened (`message.created`, typing, …). Hits every open device for those users on **this** process. Dedupes repeated user ids. Not for answering the requester — return from the handler instead.

```go
func (h *Hub) SendToDevice(userID UserID, deviceID DeviceID, ev Event)
```
Push to every open socket for that user on that device (tabs included). A zero `deviceID` sends nothing. Use this for `session.revoked` before closing the device.

```go
func (h *Hub) KickConn(userID UserID, connID string) bool
```
Close **one socket**. `connID` from `Conn.ID()` / `UserConnIDs`. `false` if not found. Reason: `connection closed`.

```go
func (h *Hub) KickDevice(userID UserID, deviceID DeviceID) int
```
Close every open socket for that user on that device. A zero `deviceID` closes nothing. Returns how many sockets it found.

```go
func (h *Hub) KickUser(userID UserID) int
```
Close **all** devices for that user (e.g. password change, ban). Returns how many sockets it found.

```go
func (h *Hub) IsOnline(userID UserID) bool
```
True if this process has ≥1 open socket for the user. Not cluster-wide.

```go
func (h *Hub) UserConnCount(userID UserID) int
```
How many devices this process holds for the user.

```go
func (h *Hub) UserConnIDs(userID UserID) []string
```
List connection ids (for `KickConn` or debugging). Order not guaranteed.

```go
func (h *Hub) Len() int
```
Total open sockets on this hub (all users). Metrics / health / ops — not per-user.

```go
func (h *Hub) Close(ctx context.Context) error
```
**Process shutdown only** (wire next to HTTP server shutdown). Stops new connections, pushes `connection.closing`, waits for pumps to exit. If `ctx` cancels first, force-closes remaining sockets and returns `ctx.Err()`. Do not call from a request handler.

---

## Server

```go
func (s *Server) Router() *Router
```
Where `ws.SetupRoutes(socket, h, log)` mounts methods and middleware (`transport/ws/router.go`).

```go
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request)
```
`http.Handler` entry: auth → checks → upgrade → `Add` → optional `OnConnect` → pumps. You do not call this yourself beyond mounting the server.

---

## Router / Group

```go
func (r *Router) Use(middlewares ...Middleware) *Router
```
Global middleware for every method (Access, Recovery, …).

```go
func (r *Router) Handle(method string, handler Handler, middlewares ...Middleware)
```
Register one inbound `type` (e.g. `"message.send"`). Later registration replaces earlier.

```go
func (r *Router) Group(middlewares ...Middleware) *Group
```
Start a middleware-scoped set of methods.

```go
func (r *Router) Dispatch(c *Context) (any, error)
```
Runs the chain; package calls this. Unknown type → `method_not_found`. App code rarely calls it.

```go
func (g *Group) Use(middlewares ...Middleware) *Group
func (g *Group) Handle(method string, handler Handler, middlewares ...Middleware)
```
Same as router, but keeps group middleware. `Use` returns a new group (receiver unchanged).

---

## Context — inside a handler

```go
func (c *Context) Method() string
```
Inbound `type` (`"user.get"`, …).

```go
func (c *Context) MessageID() string
```
Client correlation `id`. Empty → fire-and-forget (no success frame on nil error).

```go
func (c *Context) Data() json.RawMessage
```
Raw `data` field before bind. Prefer `Bind` unless you need custom decode.

```go
func (c *Context) Bind(dst any) error
```
JSON-unmarshal `data` into your request struct (+ public-id checks). Then run `validator.Validate`. Already returns `*errcore.Error` on failure.

```go
func (c *Context) ErrorKeys() Keys
```
Catalog keys for this connection if you need to wrap an error manually.

---

## Conn — identity and limits on the socket

```go
func (c *Conn) ID() string
```
Stable id for **this** socket (not the user). Use with `KickConn` / logging.

```go
func (c *Conn) UserID() UserID
```
Authenticated user — your **sender**. Never trust a `sender_id` inside `data`.

```go
func (c *Conn) DeviceID() DeviceID
```
Authenticated device from `Identity.DeviceID` at upgrade. Zero if the authenticator did not set one.

```go
func (c *Conn) Platform() string
```
Optional client label from `Identity.Platform` at upgrade (e.g. `"ios"`, `"web"`, `""`). For logging, metrics, or device-specific behavior — not auth.

```go
func (c *Conn) ExpiresAt() time.Time
```
Access-token expiry captured at upgrade. Zero → no mid-session expiry check. Package closes when past this time.

```go
func (c *Conn) Allow(key string, limit Limit) (ok bool, retryAfterMs int)
```
Per-connection rate bucket. `key` namespaces buckets (e.g. `"frame"`, `"message.send"`). Prefer the `RateLimit` middleware unless you need a custom check inside a handler. `ok == false` → reject; `retryAfterMs` is when to retry.

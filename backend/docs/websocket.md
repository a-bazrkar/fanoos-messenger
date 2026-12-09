# WebSocket

The connection, routing, and delivery core lives in `internal/packages/websocket`. A handler returns a value or a Go error. The package turns that error into the same public object the HTTP API uses. Public codes, messages, and close policies are defined in [error-handling.md](error-handling.md).

This package does not decide who may see a conversation, and it does not publish events after a database write. That belongs in a realtime layer that registers handlers and calls `PublishRoom` or `PublishUser` after the write commits.

`Server` implements `http.Handler`. It does not import Gin.

## Lifecycle

```text
HTTP request
    |
    |  Authenticator
    |  origin, user id, platform, expiry, connection cap
    v
Upgrade
    |
    |  Hub.Add
    v
OnConnect          optional; a returned error closes this socket
    |
    +--> readLoop       text frames in, one at a time
    +--> dispatch       one handler at a time
    +--> writeLoop      the only data-frame writer
```

`NewServer` requires a hub and an `Authenticator`. A nil hub or a nil authenticator returns an error and does not listen.

`Authenticator` runs before the protocol upgrade. A non-nil error becomes an HTTP JSON body from the error registry, and the socket is not opened. The same happens when:

- the `Origin` header is non-empty and not an exact match for `Config.AllowedOrigins` (`auth.forbidden`, 403); an empty `Origin` is allowed
- `Identity.UserID` is `0` (`auth.unauthorized`, 401)
- `Identity.Platform` is longer than 32 characters or contains a character other than a letter, a digit, `_`, or `-` (`validation.invalid_input`, 400); an empty platform is allowed
- `Identity.ExpiresAt` is set and not in the future (`auth.token_expired`, 401); the zero time means no expiry was given
- the hub is closed, or `MaxConnections` / `MaxConnsPerUser` is already reached (`websocket.connection_limit`, 503, or `external.service_unavailable` when the hub is closed)

`admit` checks the cap before the upgrade. `Hub.Add` checks it again, so two upgrades cannot both pass a cap of one.

`OnConnect` runs after the connection is registered and before it reads frames. Realtime uses it to join the user's rooms. A non-nil error is classified, written with `transport.Respond` on the raw connection, and the socket is then closed and removed from the hub. The pumps do not start.

Each accepted connection then starts three goroutines. Each one has its own `recovery.Do`:

- `readLoop` reads frames and pushes them on the inbound queue
- `dispatch` runs the router for one inbound frame at a time
- `writeLoop` writes text frames, pings, and close frames

## Frame protocol

Inbound text frames are JSON:

```json
{"type":"echo","id":"e1","data":{"n":1}}
```

`type` is required. It is the method name. It must be 1 to 128 characters, with no character below `0x20`, no `0x7f`, and no whitespace. `id` is optional and at most 128 characters, with no character below `0x20` and no `0x7f`. `data` is a raw JSON value.

A successful handler writes a reply only when `id` is non-empty:

```json
{"type":"echo","id":"e1","data":{"n":1}}
```

An empty `id` means the client does not want a result. The handler still runs. Nothing is written on success. Server pushes also have no `id`:

```json
{"type":"message.created","data":{"n":9}}
```

A handler error in `INTERNAL`, such as `message.send_failed`, is masked for the client. The log keeps the original key.

```json
{"type":"error","id":"e1","error":{"code":10161,"key":"internal.unexpected_error","message":"An unexpected error occurred"}}
```

`id` is omitted when the bad frame had none. Clients branch on `error.key`. They do not branch on `error.message`. The body never includes the Go error text, a driver string, or a panic value. `error.stack` is added when `errcore.Debug` is true, which is `APP_DEBUG`. Retry fields stay when that definition uses `SendClientAndServer`. The mask replaces the code, key, message, HTTP status, and close code. `KeepOriginalStatus` keeps the last two.

These inbound frames stay on the open socket and produce `websocket.invalid_message`:

- an empty payload
- JSON that does not decode
- a binary frame
- a `type` or `id` that fails the rules above

When the inbound queue is full, the read loop does not block. It queues `rate_limit.exceeded` and keeps reading.

Built-in methods:

| Method | When |
|---|---|
| `ping` | always; the result is `{"server_time": <unix seconds>}` |
| `room.join` | only when `WithAuthorizer` is set |
| `room.leave` | only when `WithAuthorizer` is set |

`room.join` and `room.leave` read `data.room`. A missing room is `validation.missing_field`. A room that is empty, longer than 128 characters, or contains a byte below `0x20` or `0x7f` is `validation.invalid_input`. The authorizer runs before the hub changes membership. `room.join` without an authorizer is `websocket.method_not_found`, because the method is not registered.

## Errors and close policy

Handlers return ordinary errors:

```go
return nil, errcore.New(c, errs.MessageSendFailed)
```

`c` is a `*websocket.Context`. It implements `context.Context`, so `errcore.New` copies the connection id and the user id onto the error.

The write loop applies the definition's socket policy:

| Policy | Frame |
|---|---|
| default, set by `Def` and not exported | error event, connection stays open |
| `CloseWithoutEvent` | close frame only, no error event |
| `CloseWithEvent` | error event, then the close frame |

`user.invalid_credentials`, `auth.unauthorized`, `auth.token_expired`, and `auth.invalid_token` use `CloseWithoutEvent` with private code `4001`. `auth.forbidden` stays open. The catalog has no `CloseWithEvent` code. The write loop still sends the event and then closes when a definition uses that policy.

A handler panic is not a pump panic. `websocket.Recovery` logs `internal.panic_recovered` once and returns that error. The client receives `internal.unexpected_error`, the socket stays open, and the next method still runs. The panic text is not in the frame.

A panic inside read, write, or dispatch is recovered by `recovery.Do`. That path logs and sends close code `4000` with `WriteControl`. It does not write a JSON error after the panic.

`websocket.Access` writes one `websocket request` line after every method. That is separate from the error log. `errorOutbound` skips `classify.Log` when recovery already logged the panic.

If the access token's `ExpiresAt` passes while the socket is open, the next inbound frame and the next ping are replaced with `auth.token_expired` and close `4001`.

## Rooms and delivery

A `Room` is an opaque string. This package does not parse it. `RoomOf(kind, id)` formats `kind:id`. An empty kind returns an empty room, and `Join` rejects that.

```go
room := websocket.RoomOf("conversation", conversationID)
```

`Hub.Join` adds the connection. `Hub.Leave` removes it and ignores a missing membership. Leaving or disconnecting drops the room map entry when the last member is gone.

`PublishRoom`, `PublishUser`, and `PublishUsers` marshal the event once. `PublishUsers` sends once to each socket even if a user id is listed twice. Delivery uses `trySend`. A full send buffer drops that frame, increments the dropped-send metric, and does not block the publisher and does not close the socket. A later frame can still be queued once the buffer has space.

`Hub.Kick` closes one connection. `Hub.KickUser` closes every connection for that user. Both queue a normal close (`1000`, reason `server shutting down`) and force the socket closed when the buffer cannot take the frame.

`Hub.IsOnline(userID)` is true when this process has at least one open socket for that user. `Hub.UserConnCount(userID)` returns how many. Both are local to this hub; they do not see other nodes.

`Hub.Close` refuses new connections, sends `connection.closing` and then a normal close to each open socket, and waits until the hub is empty. A canceled context forces the remaining sockets closed and returns `ctx.Err()`.

## Tutorial

Build a hub, require an authenticated user, join one room when the socket opens, and publish after a write. The snippet below is the shape. Token parsing and the database call live outside this package.

```go
cfg := websocket.DefaultConfig()
cfg.AllowedOrigins = []string{"https://app.example"}
cfg.MaxConnsPerUser = 4

hub, err := websocket.NewHub(cfg, log)
if err != nil {
    return err
}

srv, err := websocket.NewServer(hub, log, authenticate, websocket.WithOnConnect(func(ctx context.Context, conn *websocket.Conn) error {
    return hub.Join(conn.ID(), websocket.RoomOf("user", conn.UserID()))
}))
if err != nil {
    return err
}

srv.Router().Handle("message.send", func(c *websocket.Context) (any, error) {
    var body struct {
        ConversationID int64  `json:"conversation_id"`
        Text           string `json:"text"`
    }
    if err := c.Bind(&body); err != nil {
        return nil, err
    }
    if body.Text == "" {
        return nil, errcore.New(c, errs.ValidationMissingField)
    }
    message, err := messages.Send(c, c.Conn.UserID(), body.ConversationID, body.Text)
    if err != nil {
        return nil, err
    }
    hub.PublishRoom(websocket.RoomOf("conversation", body.ConversationID), websocket.Event{
        Type: "message.created",
        Data: message,
    })
    return message, nil
})
```

`authenticate` returns `Identity{UserID, Platform, ExpiresAt}` or an `errcore` error. Mount `srv` on the HTTP server at the socket path.

`WithAuthorizer` registers `room.join` and `room.leave`. Return `errcore.New(ctx, errs.AuthForbidden)` when the user cannot enter the room. The socket stays open. The client receives `auth.forbidden`.

To limit one method:

```go
srv.Router().Handle("typing.start", onTyping, websocket.RateLimit(websocket.Limit{
    Rate:  4,
    Burst: 4,
}))
```

A non-positive `Rate` does not limit. `Burst` below 1 is treated as 1. The bucket is per connection and per method, so two methods do not share a rate. A router limit and a method limit both run when both are installed.

Shut down with the process:

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
err := hub.Close(ctx)
```

## Implementation

`Config.Validate` rejects a non-positive timeout, a `PingPeriod` that is not strictly less than `PongWait`, a non-positive frame size or buffer, and a negative connection cap. Zero `MaxConnections` and `MaxConnsPerUser` mean unlimited. `DefaultConfig` uses a 64 KiB max frame, a send buffer of 256, an inbound buffer of 32, a 10 second write wait, a 60 second pong wait, and a 54 second ping. Tests and other in-process callers use that default. The server process does not. `config.Load` fills `Config.WebSocket` from the environment, and that value is what `NewHub` should receive:

| Variable | Maps to |
|---|---|
| `WEBSOCKET_WRITE_WAIT` | `WriteWait` |
| `WEBSOCKET_PONG_WAIT` | `PongWait` |
| `WEBSOCKET_PING_PERIOD` | `PingPeriod` |
| `WEBSOCKET_HANDSHAKE_TIMEOUT` | `HandshakeTimeout` |
| `WEBSOCKET_MAX_MESSAGE_SIZE` | `MaxMessageSize` |
| `WEBSOCKET_SEND_BUFFER` | `SendBuffer` |
| `WEBSOCKET_INBOUND_BUFFER` | `InboundBuffer` |
| `WEBSOCKET_MAX_CONNECTIONS` | `MaxConnections` |
| `WEBSOCKET_MAX_CONNS_PER_USER` | `MaxConnsPerUser` |
| `WEBSOCKET_ALLOWED_ORIGINS` | `AllowedOrigins`, comma-separated, empty for none |

Durations use Go's duration syntax (`10s`, `54s`). `WEBSOCKET_PING_PERIOD` must be shorter than `WEBSOCKET_PONG_WAIT`. An empty origin list allows only requests that send no `Origin` header. List each browser origin exactly, for example `https://app.example,https://localhost:5173`.

`Hub` guards `conns`, `users`, and `rooms` with one mutex. `Publish*` copies the target list under the read lock, marshals outside the lock, then `trySend`s. `trySend` takes the connection lock only long enough to observe `closed` and perform a non-blocking send. A full buffer returns false. It does not wait.

`Conn.send` and `Conn.inbound` are buffered channels. `sendWait` is used for handler replies and handler errors. It waits up to `WriteWait`, then counts a drop. If the dropped frame was a close, the connection is forced shut so a close is not lost in a full buffer. Read-loop errors use `trySend` so a slow client cannot stall reads.

`writeLoop` is the only goroutine that calls `WriteMessage` for text and ping frames. Close frames from that loop go through `transport.WriteClose`, which uses `WriteControl` and rejects codes outside 4000–4999. Shutdown uses a normal close (`1000`) rather than a private code. `SetWriteDeadline` is `WriteWait` on every write.

`readLoop` sets the read limit to `MaxMessageSize` and extends the read deadline on each pong. A read error ends the loop. `defer` then closes the raw socket and removes the connection from the hub.

`Router` maps `type` to a handler chain. `Use` appends middleware for every handler and rebuilds existing chains. The first middleware passed to `Use` is the outermost. `Handle` replaces an earlier registration of the same method. Method middleware runs after the router middleware. `Group` copies the current middleware list. Later `Use` calls on the parent do not change the group. Registration is safe while `Dispatch` runs. Chains are rebuilt under the write lock. Dispatch reads the chain under the read lock.

`NewServer` registers `ping`. The process mounts `Recovery`, `Access`, and `RequireUser` on `Router()` when it builds the socket. `RequireUser` returns `auth.unauthorized` when the connection has no user id. The server rejects that identity before upgrade, so this middleware is the backstop. `Router()` returns the same router for product methods. Handlers added later share middleware mounted with `Use`.

`Context.Bind` decodes `data` into `dst`. Missing data or JSON `null` leaves `dst` unchanged and returns nil. Invalid JSON is `websocket.invalid_message` wrapped around the decode error. The client still sees only `Invalid message`.

Connection ids are 16 random bytes, hex-encoded. The request context stored on the connection is detached with `context.WithoutCancel`, then tagged with `errcore.WithConnectionID` and, when the user id is non-zero, `errcore.WithUserID`. Canceling the HTTP request does not cancel the socket. `Hub.Close` and a read error do.

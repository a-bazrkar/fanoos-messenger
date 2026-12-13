# WebSocket

Keep open sockets. Route a method. Push an event to a user’s devices.

This package does not decide who may see a conversation. After a database write, a higher layer calls `PublishUser`. Error keys match HTTP. See [error-handling.md](error-handling.md).

---

## 1. What you use this for

1. Accept a socket for a logged-in user.
2. Run a handler when the client sends a method.
3. Push an event to that user’s open sockets (all their devices).

`IsOnline` only sees this process. Other nodes are invisible here.

---

## 2. Start a hub and a server

```go
cfg := websocket.DefaultConfig()
cfg.AllowedOrigins = []string{"https://app.example"}
// Default MaxConnsPerUser is 10. Set 0 for unlimited.
// Default FrameRate is 50/s, FrameBurst 100.
// config.Load does not set FrameRate or FrameBurst yet.
// Until you set them in code, a server started from the env has no frame cap.

hub, err := websocket.NewHub(cfg, log, keys)
if err != nil {
    return err
}

authenticate := func(r *http.Request) (websocket.Identity, error) {
    id, err := parseUser(r) // your code; returns int64
    if err != nil {
        return websocket.Identity{}, errcore.New(r.Context(), errs.AuthUnauthorizedKey)
    }
    return websocket.Identity{
        UserID:   websocket.UserIDFromInt64(id),
        Platform: r.URL.Query().Get("platform"),
    }, nil
}

srv, err := websocket.NewServer(hub, log, authenticate)
if err != nil {
    return err
}

http.Handle("/ws", srv)
```

`UserID` is a small typed wrapper. Models stay `int64`. Convert at the edge:

```go
uid := websocket.UserIDFromInt64(42)
n := uid.Int64()
```

Upgrade rejects: bad origin, user `0`, bad platform, expired token, or a full connection cap.

`OnConnect` (optional) runs **before** the write pump, with timeout `HandshakeTimeout`. A publish there only fills the send buffer. Do not `sendWait` or dump a large backlog in that hook.

```go
srv, err := websocket.NewServer(hub, log, authenticate,
    websocket.WithOnConnect(func(ctx context.Context, conn *websocket.Conn) error {
        // keep this short
        return nil
    }),
)
```

---

## 3. Handle one method

Client asks for a reply → include `"id"`.

```json
{"type":"user.get","id":"req-1","data":{"id":"abc"}}
```

```go
import mwws "github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/middleware/ws"

srv.Router().Use(mwws.Recovery(log), mwws.Access(log), mwws.RequireUser)

srv.Router().Handle("user.get", func(c *websocket.Context) (any, error) {
    var body struct {
        ID string `json:"id"`
    }
    if err := c.Bind(&body); err != nil {
        return nil, err
    }
    return users.Get(c, body.ID)
})
```

Reply (only because `id` was set):

```json
{"type":"user.get","id":"req-1","data":{...}}
```

No `id` → handler still runs → **no** success frame. Built-in method: `ping` → `{"server_time": <unix>}`.

---

## 4. Push an event

One user (every open device):

```go
hub.PublishUser(recipientID, websocket.Event{
    Type: "message.created",
    Data: message,
})
```

Several users (duplicate ids send once):

```go
hub.PublishUsers([]websocket.UserID{senderID, recipientID}, websocket.Event{
    Type: "message.created",
    Data: message,
})
```

Client sees a push with **no** `id`:

```json
{"type":"message.created","data":{...}}
```

Marshal once. Do not wait for a slow socket. Full send buffer → drop metric → **that socket is force-closed**.

---

## 5. Presence

```go
if hub.IsOnline(userID) {
    n := hub.UserConnCount(userID) // how many devices on this process
}
```

Local to this hub only. `UserID(0)` is always offline.

---

## 6. Kick

One socket:

```go
hub.Kick(userID, connID) // close reason: "connection closed"
```

Every socket for a user:

```go
n := hub.KickUser(userID)
```

List ids for a user: `hub.ConnIDs(userID)`.

---

## 7. Client frames and errors

Inbound:

```json
{"type":"method.name","id":"optional","data":{}}
```

Error (branch on `error.key`):

```json
{"type":"error","id":"req-1","error":{"code":...,"key":"user.not_found","message":"..."}}
```

Same keys as HTTP. INTERNAL keys are masked for the client. Logs keep the real key.

Handler:

```go
return nil, errcore.New(c, errs.UserNotFoundKey)
```

`c` is a `context.Context`. Connection id and user id go onto the error.

---

## 8. What closes the socket

| Cause | What the client sees |
|---|---|
| Expired access token | `auth.token_expired`, close **4401** |
| Frame rate exceeded | `rate_limit.exceeded`, then close |
| Full send buffer on publish/reply | drop metric, force close |
| `Kick` / `KickUser` | normal close, reason `connection closed` |
| Process shutdown | `connection.closing`, then normal close |
| Auth errors that use `CloseWithoutEvent` | close only (e.g. unauthorized → **4401**) |

Default handler errors stay open (error event only), unless the definition calls `CloseSocket`.

`DefaultConfig` frame cap: 50/s, burst 100. `FrameRate <= 0` → unlimited. Until `config.Load` wires those fields, set them in code for the process.

---

## 9. Shut down

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
err := hub.Close(ctx)
```

Stops new connections. Tells open sockets to leave. Waits until pumps finish. If `ctx` ends first → force remaining sockets → return `ctx.Err()`.

---

## Config cheat sheet

`DefaultConfig()` (tests and in-process):

- `MaxConnsPerUser = 10` (set `0` for unlimited)
- `FrameRate = 50`, `FrameBurst = 100`
- 64 KiB max frame, send buffer 256, inbound 32
- write wait 10s, pong 60s, ping 54s, handshake 10s

Process env (`config.Load` → `Config.WebSocket`):

| Variable | Field |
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
| `WEBSOCKET_ALLOWED_ORIGINS` | `AllowedOrigins` |

`FrameRate` / `FrameBurst` are **not** read from the environment yet.

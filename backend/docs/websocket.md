# WebSocket

Keep open sockets. Route a method. Push an event to a user’s devices.

This package does not decide who may see a conversation. After a database write, a higher layer calls `SendToUser`. Error keys match HTTP. See [error-handling.md](error-handling.md). Exported signatures: [websocket-public-apis.md](websocket-public-apis.md).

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
// Prefer DefaultConfig() (or merge it) before NewHub.
// config.Load copies env as-is and does not apply DefaultConfig().
// Unset WEBSOCKET_* durations fail Validate / NewHub.
// Unset WEBSOCKET_MAX_CONNS_PER_USER is 0 (unlimited), not 10.
// FrameRate / FrameBurst are not in the env; leave them unset and the process has no frame cap.

hub, err := websocket.NewHub(cfg, log, keys)
if err != nil {
    return err
}

authenticate := func(r *http.Request) (websocket.Identity, error) {
    id, expiresAt, err := parseUser(r) // your code; returns int64 and token expiry
    if err != nil {
        return websocket.Identity{}, errcore.New(r.Context(), errs.AuthUnauthorizedKey)
    }
    return websocket.Identity{
        UserID:    websocket.UserIDFromInt64(id),
        DeviceID:  websocket.DeviceID(deviceID),
        Platform:  r.URL.Query().Get("platform"),
        ExpiresAt: expiresAt, // zero means the socket never expires mid-session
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

An empty `Origin` header is allowed. Any other origin must match `AllowedOrigins` exactly. An empty `AllowedOrigins` list rejects browser clients that send `Origin`.

`OnConnect` (optional) runs **before** the write pump, with timeout `HandshakeTimeout`. A publish there only fills the send buffer. Do not `sendWait` or dump a large backlog in that hook.

```go
srv, err := websocket.NewServer(hub, log, authenticate,
    websocket.WithOnConnect(func(ctx context.Context, conn *websocket.Conn) error {
        // keep this short
        return nil
    }),
    websocket.WithOnDisconnect(func(ctx context.Context, conn *websocket.Conn) {
        // runs after the hub drops this socket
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
import mwws "github.com/a-bazrkar/fanoos-messenger/backend/internal/transport/ws/middleware"

srv.Router().Use(mwws.Access(log), mwws.Recovery(log))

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

A full inbound queue (dispatch slower than the client) sends `rate_limit.exceeded` for that frame and **leaves the socket open**.

---

## 4. Push an event

One user (every open device):

```go
hub.SendToUser(recipientID, websocket.Event{
    Type: "message.created",
    Data: message,
})
```

Several users (duplicate ids send once):

```go
hub.SendToUsers([]websocket.UserID{senderID, recipientID}, websocket.Event{
    Type: "message.created",
    Data: message,
})
```

One device (every open tab on that login):

```go
hub.SendToDevice(userID, deviceID, websocket.Event{
    Type: "session.revoked",
    Data: map[string]string{"device_id": deviceHash},
})
```

Client sees a push with **no** `id`:

```json
{"type":"message.created","data":{...}}
```

Marshal once. Do not wait for a slow socket. Full send buffer → drop metric → **that socket is force-closed**.

---

## Push events

Server pushes use `{"type","data"}` and no `id`. That key is the client's request correlation.

`you only` means every open socket of that user.

| Name | Who receives it | Payload |
| --- | --- | --- |
| `message.created` | members | message |
| `message.updated` | members | message |
| `message.deleted` | members | `{conversation_id, message_id}` |
| `message.hidden` | you only | `{conversation_id, message_id}` |
| `message.pinned` | members, or you only for a personal pin | `{conversation_id, message_id, scope, pinned_by, pinned_at}` |
| `message.unpinned` | members, or you only for a personal pin | `{conversation_id, message_id, scope}` |
| `reaction.added` | members | `{conversation_id, message_id, user_id, emoji}` |
| `reaction.removed` | members | `{conversation_id, message_id, user_id}` |
| `conversation.created` | members | conversation |
| `conversation.updated` | members | conversation |
| `conversation.deleted` | members | `{conversation_id}` |
| `conversation.read` | members | `{conversation_id, user_id, last_read_message_id}` |
| `conversation.cleared` | you only | `{conversation_id, cleared_before_message_id}` |
| `member.joined` | members | member |
| `member.updated` | members | member |
| `member.left` | members, plus the leaver | member |
| `member.settings_updated` | you only | member |
| `join_request.sent` | group owner and admins | join request |
| `join_request.resolved` | requester and admins | join request |
| `invite.created` | group owner and admins | invite |
| `invite.revoked` | group owner and admins | invite |
| `invite.deleted` | group owner and admins | `{conversation_id, code}` |
| `friendship.created` | both users | friendship |
| `friendship.updated` | both users | friendship |
| `friendship.deleted` | both users | `{id, requester_id, addressee_id}` |
| `block.added` | you only | block |
| `block.removed` | you only | `{blocked_id}` |
| `user.updated` | watching connections (not blocked) | user |
| `user.presence_changed` | watching connections with `Presence` access | `{user_id, status}` (`status` is `null` when hidden) |
| `user.last_seen_updated` | watching connections with `LastSeen` access | `{user_id, last_seen_at}` (`last_seen_at` is `null` when hidden) |
| `user.settings_updated` | you only | settings |
| `session.revoked` | that device, then close it | `{device_id}` |
| `typing` | members except the sender | `{conversation_id, user_id}` |

### User subscriptions

Delivery of `user.presence_changed` and `user.last_seen_updated` is per connection and subscription-driven. Each connection declares the users visible on its screen; the server resolves and keeps per-edge access policies in sync across settings, block, and friendship changes (see [watchers.md](watchers.md) and [watchers-contract.md](watchers-contract.md)):

- `user.watch.set` with `{"user_ids": ["<user_hashid>", ...]}` replaces this connection's watch set and replies with `{"count": N, "limit": M, "items": [{"user_id": "...", "status": ..., "last_seen_at": ...}]}`. `{"user_ids":[]}` clears the set. Exceeding `USER_WATCH_MAX_PER_CONN` returns `user.watch_limit_exceeded` and mutates nothing.
- `user.watch.add` with `{"user_ids": ["<user_hashid>", ...]}` adds newcomers and replies with snapshots only for those newly added users.
- `user.watch.remove` with `{"user_ids": ["<user_hashid>", ...]}` removes targets and replies with `{"count": N, "limit": M}`.
- `user.watch.get` returns `{"count": N, "limit": M, "user_ids": [...]}` for this connection.
- On live visibility downgrades, blocks, or unfriends, the server pushes `status: null` / `last_seen_at: null` immediately; on upgrades/unblocks/accepts, it pushes the current value. Subscriptions are cleaned up automatically on disconnect.

`scope` on pin events is `conversation` or `personal`. Skip `user.updated`, `user.presence_changed`, and `user.last_seen_updated` recipients who have a block in either direction. `friends` means accepted friends only. A direct-chat peer who is not a friend is omitted when visibility is `friends`. Hidden presence or last seen is omitted; it is never replaced with a fake value.

Connected is live hub state. It is not stored. Chosen `presence_mode` is `online`, `dnd`, or `offline`. A disconnected user is always `offline`. A connected user with `presence_mode = offline` stays `offline`. A connected user with `presence_mode = online` or `dnd` is shown as that status. `user.presence_changed` carries the effective status and is sent only when it changes. When the last connection closes and `presence_mode` is `online` or `dnd`, the server writes `user_presence.last_seen_at`. Last seen is not written when `presence_mode` is `offline`.

`message.created`:

```json
{"type":"message.created","data":{"id":"a1b2c3d4e5","conversation_id":"f6g7h8i9j0","sender_id":"k1l2m3n4o5","kind":"text","created_at":1700000000000,"updated_at":1700000000000,"deleted_at":null,"text":{"content":"hello","reply_to_message_id":null,"edited_at":null},"system":null}}
```

`message.deleted`:

```json
{"type":"message.deleted","data":{"conversation_id":"f6g7h8i9j0","message_id":"a1b2c3d4e5"}}
```

`reaction.added` means the user set that emoji. Clients replace the user's previous reaction on the message:

```json
{"type":"reaction.added","data":{"conversation_id":"f6g7h8i9j0","message_id":"a1b2c3d4e5","user_id":"k1l2m3n4o5","emoji":"👍"}}
```

`reaction.removed`:

```json
{"type":"reaction.removed","data":{"conversation_id":"f6g7h8i9j0","message_id":"a1b2c3d4e5","user_id":"k1l2m3n4o5"}}
```

`typing`:

```json
{"type":"typing","data":{"conversation_id":"f6g7h8i9j0","user_id":"k1l2m3n4o5"}}
```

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
hub.KickConn(userID, connID) // close reason: "connection closed"
```

Every socket on one device:

```go
n := hub.KickDevice(userID, deviceID)
```

Every socket for a user:

```go
n := hub.KickUser(userID)
```

List ids for a user: `hub.UserConnIDs(userID)`.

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
| Already-expired token at upgrade | HTTP JSON `auth.token_expired`, socket **not** opened |
| Token expires after connect | close **4401**, reason `Token has expired`, **no** error event (`CloseWithoutEvent`) |
| Frame rate exceeded | `rate_limit.exceeded`, then close |
| Full send buffer on publish/reply | drop metric, force close |
| `KickConn` / `KickUser` | normal close, reason `connection closed` |
| Process shutdown | `connection.closing`, then normal close |
| Auth errors that use `CloseWithoutEvent` | close only (e.g. unauthorized → **4401**) |

Default handler errors stay open (error event only), unless the definition calls `CloseSocket`.

Mid-session expiry needs a non-zero `Identity.ExpiresAt` from the authenticator. A zero expiry never closes the socket for age. An idle socket notices on the next ping (within `PingPeriod`, default 54s). The next inbound frame notices immediately.

`DefaultConfig` frame cap: 50/s, burst 100. `FrameRate <= 0` → unlimited. Until you set those fields in code (they are not in `config.Load`), the process has no frame cap.

---

## 9. Shut down

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
err := hub.Close(ctx)
```

Stops new connections. Tells open sockets to leave. Waits until pumps finish. If `ctx` ends first → force remaining sockets (cancel their contexts) → return `ctx.Err()`. A handler that ignores cancel can still be running after `Close` returns.

---

## Config cheat sheet

`DefaultConfig()` (tests and in-process):

- `MaxConnsPerUser = 10` (set `0` for unlimited)
- `FrameRate = 50`, `FrameBurst = 100`
- 64 KiB max frame, send buffer 256, inbound 32
- write wait 10s, pong 60s, ping 54s, handshake 10s

Process env (`config.Load` → `Config.WebSocket`):

`config.Load` copies these values as-is. It does **not** merge `DefaultConfig()`. Unset duration / size fields are zero and fail `NewHub`. Unset `WEBSOCKET_MAX_CONNECTIONS` / `WEBSOCKET_MAX_CONNS_PER_USER` mean unlimited.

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

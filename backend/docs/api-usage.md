# API usage

This is the application guide. `internal/packages` is the engine. It does not know users, Gin routes, or which message a missing row should show. You define that in the rest of `internal`, and this page is the path to copy.

The engine itself, field by field, is [error-handling.md](error-handling.md). Frames, presence, kick, and shutdown are [websocket.md](websocket.md).

One slice runs through every layer: load a user by public id. A second, shorter slice stores a file. Handlers and service methods are not filled in yet. The snippets below are the shape to put in those files.

## Signing keys

Access tokens are HS256 JWTs. `TOKEN_KEYS` is a comma-separated list of `kid:secret` pairs. Each secret is standard base64 and must decode to at least 32 bytes. `TOKEN_ACTIVE_KID` is the kid used to sign new tokens and must be one of the configured kids. Parse accepts a token signed with any kid that is still in `TOKEN_KEYS`.

`TOKEN_REFRESH_REUSE_GRACE` is a Go duration such as `10s`. When unset it defaults to `10s`. `0` disables the grace window. A negative value fails startup. Inside the window, presenting a just-rotated refresh token is treated as a retry of a lost response. After the window, reuse revokes that session.

### Rotating the signing key

1. Add the new `kid:secret` pair to `TOKEN_KEYS`.
2. Set `TOKEN_ACTIVE_KID` to the new kid so new tokens are signed with it.
3. Keep the old key in `TOKEN_KEYS` for at least the access-token lifetime (`TOKEN_ACCESS_TTL`).
4. Remove the old key. Tokens signed with that kid then fail verification.

## Auth sessions

`GET /auth/sessions` returns one row per device that still has an unrevoked, unexpired refresh token, ordered by `last_seen_at` descending.

Each item has `id` (`id.Device`), `device_name`, `last_seen_at`, `created_at`, and `current`. `device_name` is the stored device name, or the user agent when the name is empty.

`current` is true when the access token's device claim matches that row. The access token carries the user id in `sub`, the refresh-token id in `jti`, and the device id in `did`, all as hashids.

`POST /auth/logout` revokes the current session. `POST /auth/sessions/:id/logout` takes a device id and refuses the current device.

Register and login take `device_key`, the client-generated identifier stored on `user_devices`. `GET /auth/sessions` returns the server device row `id`, which is what session revoke uses.

## User settings

`GET /auth/settings` returns the authenticated user's settings: `presence_mode`, `presence_visibility`, `last_seen_visibility`, `who_can_message`, `who_can_send_friend_requests`, `who_can_add_to_groups`, and `updated_at`. `presence_mode` is `online`, `dnd`, or `offline`.

`PATCH /auth/settings` updates any subset of those fields. Enum values are checked by request rules. A successful patch publishes `user.settings_updated` to that user's own devices. Changing `presence_mode` also publishes `user.presence_changed` when the effective status changes.

`GET /auth/me` returns the account plus the caller's own effective `status` and `last_seen_at`. Public user objects nested on friendships and blocks do not include those fields. `presence_mode = dnd` only affects push notifications; this server has no notifier yet, so the value is stored and returned.

Registration inserts `user_settings` and `user_presence` in the same transaction as the user. Defaults are presence mode `online`, visibilities `everyone`, contact rules `everyone`, and `last_seen_at` null.

## Message reactions

A user may have at most one reaction on a message. Setting a reaction inserts that row or replaces the stored emoji and keeps the same reaction id. Setting the same emoji again writes nothing and publishes nothing.

Removing a reaction deletes the caller's row for that message. The remove call does not take an emoji. Removing when no row exists succeeds and publishes nothing.

The caller must be an active member of the conversation. The message must exist, be visible to that member, and not be deleted. Emoji must be a single emoji.

When someone else reacts, or changes their reaction, the message author gets a `member_unread_reactions` row for that reaction if it is missing. Reacting to your own message creates no unread row. Removing a reaction deletes its unread row.

`reaction.added` means set. Its payload is `{conversation_id, message_id, user_id, emoji}`. Clients replace that user's previous reaction. `reaction.removed` payload is `{conversation_id, message_id, user_id}`. Both go to conversation members, and only after a change commits.

A message still lists reactions as one item per user: `id`, `user_id`, `emoji`, and `created_at`. Clients can group those items by emoji.

## User relationships

A friendship is one row per unordered pair. Status is `pending` or `accepted`. A block is directional: the caller blocks another user.

Sending a friend request creates a pending row with the caller as requester. Sending the same outgoing request again returns the existing row and publishes nothing. If the other user already sent a pending request, sending accepts it. Already accepted friends get `friend.already_exists`.

A new request is denied when either user has blocked the other, or when the target's `who_can_send_friend_requests` is `nobody`. Existing friends and already-pending requests skip that privacy check. Accepting an incoming request, including the auto-accept on send, still checks blocks and skips `who_can_send_friend_requests`.

Only the addressee can accept. The requester accepting gets `friend.access_denied`. Accepting an already accepted pair returns the row.

Removing a friendship cancels an outgoing request, declines an incoming one, or unfriends. A missing pair is `friend.not_found`.

Blocking another user inserts the block and deletes any friendship or pending request in the same transaction. Blocking again returns the existing block and publishes nothing. Unblocking deletes the caller's block. Unblocking when no block exists succeeds and publishes nothing. Unblocking does not restore friendship. Blocking does not close a direct chat.

`friendship.created`, `friendship.updated`, and `friendship.deleted` go to both users. `block.added` and `block.removed` go to the blocker only. Events publish only after a change commits.

Mutual friends are accepted friends shared by two users. A block in either direction denies that list.

## 1. Where a call belongs

| Layer | What it does | What it does not do |
| --- | --- | --- |
| `internal/packages/errcore` | Registry, `*Error`, classify, log line, HTTP and socket bodies, panic recovery | No user keys, no Gin routes |
| `internal/errs` | Code, key, category, client message, socket and retry policy | No database calls |
| `internal/repository` | A missing row is that entity's `not_found` key. Other driver errors use a database key | Does not write HTTP |
| `internal/service` | Validation, a row treated as gone, and other business rules | Does not write JSON or a socket frame |
| `internal/transport/rest` | Validate input, call the service, `c.JSON` on success, `c.Error` on failure | Does not call `Classify` or `Log` |
| `internal/transport/ws` | A method returns `(any, error)`. The connection loop writes the frame | Does not build an error JSON by hand |

Startup already installs the engine. You do not repeat this in a handler. It lives in `cmd/command/server.go`:

```go
errcore.MustRegisterCategories(errs.Categories()...)
errcore.MustLoad(errs.Catalogs()...)
errcore.SetDebug(cfg.Debug)

srv, err := rest.New(log, cfg.HTTP.TrustedProxies)
srv.Use(
    middleware.RequestID(),
    middleware.Access(log),
    middleware.Recovery(log),
    middleware.Errors(log),
)
```

HTTP middleware lives in `transport/rest/middleware`. `RequestID` stores the request id, method, and path on the request context. Pass that context into the service so the log line can carry them. `Errors` is what turns a Gin error into the client JSON. `Recovery` does the same for a panic.

## 2. Write one definition

A new error is three pieces in `internal/errs`: a numeric code, a key, and a method on a catalog struct that returns `errcore.Definition`. `MustLoad` calls every exported method on the structs listed in `Catalogs`. A method that is not `func() errcore.Definition` panics at startup. A struct you forget to put in `Catalogs` is never loaded.

`user.not_found` is already defined. This is that definition, and it is the pattern for the next one.

Code and key, in `base_code.go`:

```go
UserNotFoundCode errcore.Code = 10011
UserNotFoundKey  errcore.Key  = "user.not_found"
```

Codes are `10000` through `19999`. Keys are lowercase segments separated by dots. Call sites and clients match on the key. The sentence in `Def` is what the client reads.

The category is declared once and reused. `NotFoundCategory` is HTTP 404 and log level `info`:

```go
NotFoundCategory = errcore.NewCategory("NOT_FOUND", 404, 4404, errcore.LogInfo)
```

The catalog method. `Def` copies the status and the log level from the category, leaves the socket open, and sends no retry fields. Chain a setter only when this error needs one.

```go
type User struct{}

func (User) NotFound() errcore.Definition {
    return errcore.Def(UserNotFoundCode, UserNotFoundKey, NotFoundCategory, "User not found")
}
```

`User` is already inside `Catalogs()`:

```go
func Catalogs() []any {
    return []any{
        User{},
        Auth{},
        // ...
        Internal{},
    }
}
```

A new catalog file is picked up only when its struct value is in that list. `Internal{}` must stay. It registers `internal.unexpected_error` and `internal.panic_recovered`, and `MustLoad` panics without them.

Setters, when the definition needs more than `Def`:

```go
// Close the socket. The client gets a close frame, code 4000+status, and no error event.
func (User) InvalidCredentials() errcore.Definition {
    return errcore.Def(UserInvalidCredentialsCode, UserInvalidCredentialsKey, AuthenticationCategory, "Invalid credentials").
        CloseSocket(errcore.CloseWithoutEvent)
}

// Tell the client and the log that the call can be retried.
func (Validation) RateLimitExceeded() errcore.Definition {
    return errcore.Def(RateLimitExceededCode, RateLimitExceededKey, RateLimitCategory, "Rate limit exceeded").
        SetRetryable(errcore.SendClientAndServer)
}

// Log-only retry. The client body does not include retryable.
func (Platform) ServiceUnavailable() errcore.Definition {
    return errcore.Def(ExternalServiceUnavailableCode, ExternalServiceUnavailableKey, ExternalCategory, "The service is temporarily unavailable").
        SetRetryable(errcore.SendServerOnly)
}
```

`CloseSocket(errcore.CloseWithEvent)` sends the error event and then closes. `CloseSocket(errcore.CloseWithoutEvent)` sends only the close frame. `Def` leaves the socket open. That default policy is not exported. Callers do not set it.

`OverrideLogLevel` replaces the level the category bound. `RetryAfterMillis` sets a fixed wait. A positive fixed wait wins over the wait a limiter attaches later with `WithRetryAfter`.

Use the key from call sites. Do not branch on the message.

```go
if errors.Is(err, errcore.New(nil, errs.UserNotFoundKey)) {
    // same key, including when the error is wrapped with fmt.Errorf("%w")
}
```

## 3. Repository

A repository turns a missing row into that entity's `not_found` key with `errcore.New`. `user.not_found` is the user lookup. The same call uses `friend.not_found`, `block.not_found`, `file.not_found`, `conversation.not_found`, `message.not_found`, `member.not_found`, `reaction.not_found`, or `invite.not_found` for those entities. Every other driver or context failure goes through `dbutil.ClassifyError`.

`ClassifyError` maps context cancel/deadline onto `context.canceled` / `context.deadline_exceeded` (both `INTERNAL`, so the client still sees `internal.unexpected_error`) and maps other driver errors with `databaseKey`. `DATABASE` uses `WithInternalServerError`, so the client still sees `internal.unexpected_error` and HTTP 500. The log keeps the specific key.

| Driver error | Key |
| --- | --- |
| `context.Canceled` | `context.canceled` |
| `context.DeadlineExceeded` | `context.deadline_exceeded` |
| `gorm.ErrRecordNotFound` on a call that did not check an entity key | `database.not_found` |
| unique or primary-key violation | `database.conflict` |
| the database file or a table is locked | `database.busy` |
| read-only, permission, I/O, corrupt, full, or a file that cannot be opened | `database.connection_failed` |
| other constraint or query failure | `database.query_failed` |
| anything else, including a nil row | `internal.unexpected_error` |

`GetByID` checks not-found explicitly:

```go
func (r *User) GetByID(ctx context.Context, id int64) (model.User, error) {
    var user model.User
    err := r.db.GORM(ctx).Where("id = ?", id).First(&user).Error
    if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return model.User{}, errcore.New(ctx, errs.UserNotFoundKey)
        }
        return model.User{}, dbutil.ClassifyError(ctx, err)
    }
    return user, nil
}
```

Creates use `dbutil.CreateOne` / `dbutil.CreateMany`. The client message for a miss is "User not found" and HTTP 404. A driver failure's client message is "An unexpected error occurred", and the SQL text stays on the cause and on the log line. A list that matches nothing is an empty slice and is not an error. A row with no entity `not_found` key, such as a refresh token, a pin, or a membership request, uses `ClassifyError` only, so a miss there is `database.not_found`.

The repository does not call `c.JSON`, `Classify`, or `Log`.

## 4. Service

The service chooses the key. Pass `ctx` through. `middleware.RequestID` has already stored the request id, method, and path on it, and `errcore.New` / `Wrap` copy those onto the error.

`*service.Service` holds `repo` and `utils`. A method in package `service` can use both. `utils.HashID` turns the public id into the row id.

```go
func (s *Service) GetUser(ctx context.Context, publicID string) (model.User, error) {
    id, err := s.utils.HashID.Decode(publicID)
    if err != nil {
        return model.User{}, errcore.Wrap(ctx, errs.ValidationInvalidInputKey, err)
    }

    user, err := s.repo.User.GetByID(ctx, id)
    if err != nil {
        return model.User{}, err
    }
    if user.DeletedAt != nil {
        return model.User{}, errcore.New(ctx, errs.UserNotFoundKey)
    }
    return user, nil
}
```

What each branch does:

- A bad public id is `validation.invalid_input`. The hashid error stays on the cause for the log. The client sees "Invalid input".
- A missing row is already `user.not_found` from the repository. A row this product treats as gone uses the same key. `New` has no cause. The client sees "User not found" and HTTP 404, because that definition uses `NotFoundCategory`.
- Any other driver error is returned as the repository wrapped it. The client sees "An unexpected error occurred" and HTTP 500, because `DATABASE` is masked. The log keeps `database.query_failed`, `database.conflict`, `database.busy`, `database.connection_failed`, or `internal.unexpected_error`. `database.busy` is the only database key marked retryable. You do not wrap it a second time.

A business rule that must keep an internal note uses `WrapWithMessage`. The note is logged. The client still sees the registry message.

```go
return model.User{}, errcore.WrapWithMessage(ctx, errs.UserAccountDisabledKey, err, "login blocked")
```

A limiter wait is attached at the place that computed it. The definition must use `SetRetryable`, or the wait is dropped.

```go
return errcore.New(ctx, errs.RateLimitExceededKey).WithRetryAfter(waitMs)
```

The wait reaches the client only when three things line up. `WithRateLimit` on the category does not send anything by itself.

1. The definition calls `SetRetryable(errcore.SendClientAndServer)` or `SendServerOnly`. `SendNone`, which is what `Def` sets, drops the wait even if you called `WithRetryAfter`.
2. The category was built with `WithRateLimit`. `RateLimitCategory` is. A category without that flag ignores `WithRetryAfter` unless the definition also has a positive `RetryAfterMillis`.
3. `Classify` then picks the number: a positive `RetryAfterMillis` on the definition wins. Otherwise, for a rate-limit category, it uses `Error.RetryAfter()`, which is the value from `WithRetryAfter`. Otherwise the wait is 0.

`SendClientAndServer` writes `retryable` and `retry_after_ms` on the log line and in the client JSON. `SendServerOnly` writes them only on the log line. `rate_limit.exceeded` uses `SendClientAndServer` and `RateLimitCategory`, so a wait attached with `WithRetryAfter` is what the client sees.

The WebSocket `RateLimit` middleware and the Gin route `RateLimit` middleware are the places that compute that wait. The socket middleware keeps a token bucket per connection and per method. `rate.Limiter` is created with `Limit.Rate` events per second and `Limit.Burst` tokens. A burst below 1 is treated as 1. Each call reserves one token. If the reservation's delay is above zero, the reservation is cancelled and the delay, in milliseconds, is passed to `WithRetryAfter`. A delay under one millisecond is reported as 1. The handler does not calculate this. The Gin middleware uses the same bucket rules and calls `transport.AbortWithError` with that error, which writes `retryable` and `retry_after_ms` on the HTTP body.

The service does not write a response. It returns the `*errcore.Error`.

## 5. Gin

A typical Gin handler writes the failure itself:

```go
user, err := svc.GetUser(c.Request.Context(), id)
if err != nil {
    c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
    return
}
```

That puts the driver text, or the whole `key: message: cause` string, in the body, and it picks a status the definition already owns. Gin's own `c.AbortWithError(status, err)` is also the wrong call. It commits the status with an empty body. `middleware.Errors` then sees a written response and leaves it, so the client never gets the registry JSON.

A handler in this server is a method on `handler.Handler` in `transport/rest/handler`. It uses `h.validator` and `h.service`. On success it writes the resource with `c.JSON`. On failure it attaches the service error and returns. The middleware writes the body.

`middleware.Errors` is already mounted. After the handler returns it takes the last Gin error, if the body is still unwritten, and calls `transport.AbortWithError`. That classifies, logs once, and writes:

```json
{"error":{"code":10011,"key":"user.not_found","message":"User not found"}}
```

The handler:

```go
type getUserRequest struct {
    ID string `json:"id" validate:"required"`
}

func (h *Handler) GetUser(c *gin.Context) {
    var req getUserRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        _ = c.Error(errcore.Wrap(c.Request.Context(), errs.ValidationInvalidInputKey, err))
        return
    }
    if err := h.validator.Validate(&req); err != nil {
        _ = c.Error(errcore.Wrap(c.Request.Context(), errs.ValidationInvalidInputKey, err))
        return
    }

    user, err := h.service.GetUser(c.Request.Context(), req.ID)
    if err != nil {
        _ = c.Error(err)
        return
    }
    c.JSON(http.StatusOK, user)
}
```

Bind errors and validator errors are plain Go errors. Wrap them with `validation.invalid_input` before they reach the middleware. If you pass the validator error through, `Classify` treats it as an unknown failure and the client sees `internal.unexpected_error`.

`c.Error` does not stop the rest of this function. `return` does. `c.Abort()` is optional and only skips later handlers in the chain. It does not write a body, so the middleware still writes the JSON.

Call `transport.AbortWithError(c, log, err)` only when this function must write the JSON before it returns, and then return. The handler does not hold the logger. The middleware does, which is why `c.Error` is the normal path. Do not call `classify.Classify` or `classify.Log` from a handler. `AbortWithError` does both.

A panic in the handler is `recovery.Gin`, mounted outside `Errors`. The client sees `internal.unexpected_error`. The log keeps `internal.panic_recovered`, and the panic text is on that line.

Register the route in `SetupRoutes`:

```go
func (s *Server) SetupRoutes(h *Handler) {
    s.engine.POST("/users/get", h.GetUser)
}
```

## 6. WebSocket

A method returns a value or an error. The connection loop classifies the error, logs it, and writes the frame. You do not call `transport.Respond` from a handler. Frames, presence, kick, and shutdown: [websocket.md](websocket.md).

`ws.SetupRoutes` mounts methods on the `*websocket.Server` from `websocket.NewServer`. Middleware lives in `transport/ws/middleware`:

```go
import mwws "github.com/a-bazrkar/fanoos-messenger/backend/internal/transport/ws/middleware"

func SetupRoutes(socket *websocket.Server, h *handler.Handler, log logger.Logger) {
    socket.Router().Use(
        mwws.Access(log),
        mwws.Recovery(log),
    )
    socket.Router().Handle("user.get", h.GetUser)
    socket.Router().Handle("message.send", h.Send,
        mwws.RateLimit(websocket.Limit{Rate: 5, Burst: 10}),
    )
}
```

`Recovery` turns a panic in the handler into an error event and leaves the socket open. A socket `RateLimit` is per connection, per `RateLimit` instance, and per method. A router limit and a method limit stay separate even when they use the same numbers. `Rate` is events per second. A non-positive rate does not limit. The handler still returns `rate_limit.exceeded` from the middleware. You do not check the bucket yourself.

Gin uses the same wait on one route. Each `middleware.RateLimit` call owns its own buckets, keyed by client IP, so two routes do not share a rate. `Rate` is events per second. A non-positive rate does not limit. `Burst` below 1 is treated as 1. Rejection calls `transport.AbortWithError` with `rate_limit.exceeded` and `WithRetryAfter`, so the handler does not run and the body carries `retryable` and `retry_after_ms`. An IP is removed after it has been idle long enough for its bucket to refill, at least one second and at most one hour. A later request does the removal, and the next request from that IP starts a new bucket. The key is `c.ClientIP()`. With Gin's default trusted-proxy list, `X-Forwarded-For` or `X-Real-IP` is the key when the request carries one. Otherwise the key is the TCP peer address.

```go
s.engine.POST("/messages", middleware.RateLimit(log, middleware.Limit{Rate: 5, Burst: 10}), h.Send)
```

The handler signature is `func(*websocket.Context) (any, error)`. `Bind` decodes `data`. A bind failure is already an `*errcore.Error`.

```go
func (h *Handler) GetUser(c *websocket.Context) (any, error) {
    var req struct {
        ID string `json:"id" validate:"required"`
    }
    if err := c.Bind(&req); err != nil {
        return nil, err
    }
    if err := h.validator.Validate(&req); err != nil {
        return nil, errcore.Wrap(c, errs.ValidationInvalidInputKey, err)
    }
    return h.service.GetUser(c, req.ID)
}
```

`*websocket.Context` is a `context.Context`, so it can be passed to the service. The service copies the connection's request id the same way an HTTP handler's context does.

Returning the service error is the whole failure path. If the definition is `user.not_found`, the client gets an error event and the socket stays open, because that definition does not call `CloseSocket`. If the definition is `user.invalid_credentials`, the loop writes a close frame and no error event, because that definition uses `CloseWithoutEvent`. The handler does not close the socket.

A successful result is written only when the inbound frame had an `id`. An empty `id` means the client did not ask for a reply. The handler still runs.

After a write that other sockets must see, publish from the caller that owns the hub. The handler does not, unless it was given the hub. `SendToUser` and `SendToUsers` marshal once and do not wait for a slow socket. A full send buffer force-closes that socket.

```go
hub.SendToUsers([]websocket.UserID{senderID, recipientID}, websocket.Event{
    Type: "message.created",
    Data: payload,
})
```

The upgrade is HTTP, before any method runs. The authenticator returns `websocket.Identity` or an error from `errs`. A non-nil error becomes the HTTP JSON body from the registry, and the socket is not opened. `Identity.UserID` is `websocket.UserID`:

```go
func authenticate(r *http.Request) (websocket.Identity, error) {
    userID, expiresAt, err := parseUser(r) // int64 and token expiry
    if err != nil {
        return websocket.Identity{}, errcore.New(r.Context(), errs.AuthUnauthorizedKey)
    }
    return websocket.Identity{
        UserID:    websocket.UserIDFromInt64(userID),
        Platform:  r.URL.Query().Get("platform"),
        ExpiresAt: expiresAt, // zero means the socket never expires mid-session
    }, nil
}
```

`NewServer` requires the hub and this function. A nil hub or a nil authenticator returns an error. Pass the logger. `WithOnConnect` runs after the socket is registered and before the write pump. `WithOnDisconnect` runs after the hub drops that socket.

```go
hub, err := websocket.NewHub(cfg, log, keys)
socket, err := websocket.NewServer(hub, log, authenticate,
    websocket.WithOnConnect(onConnect),
)
http.Handle("/ws", socket)
```

Prefer `cfg` from `websocket.DefaultConfig()`, then set `AllowedOrigins`, `MaxConnections`, and `MaxConnsPerUser`. `DefaultConfig` sets `MaxConnsPerUser` to 10. An explicit `0` means unlimited. `config.Load` also fills `Config.WebSocket` from `WEBSOCKET_*` env vars as-is; it does not merge `DefaultConfig()`. Unset durations fail `NewHub`. Unset connection caps mean unlimited. `FrameRate` / `FrameBurst` are not in the env yet.

## 7. Storage inside a service

`storage` stores bytes. The service decides what a bad upload means, then saves the storage key on a `model.File` row. `*service.Service` does not hold a store yet. Add one beside `repo`, filled from `storage.New` at startup.

```go
store, err := storage.New(storage.Config{
    Root:     cfg.Root,
    MaxBytes: cfg.MaxBytes,
})
```

`Root` and a positive `MaxBytes` are required.

```go
func (s *Service) PutFile(ctx context.Context, uploaderID int64, name string, r io.Reader) (model.File, error) {
    obj, err := s.files.Put(ctx, r)
    if err != nil {
        switch {
        case errors.Is(err, storage.ErrEmpty), errors.Is(err, storage.ErrTooLarge):
            return model.File{}, errcore.Wrap(ctx, errs.ValidationInvalidInputKey, err)
        case errors.Is(err, storage.ErrKey):
            return model.File{}, errcore.Wrap(ctx, errs.ValidationInvalidInputKey, err)
        default:
            return model.File{}, errcore.Wrap(ctx, errs.InternalUnexpectedErrorKey, err)
        }
    }

    row := &model.File{
        UploaderID: uploaderID,
        StorageKey: obj.Key,
        FileName:   name,
        MimeType:   obj.MIME,
        SizeBytes:  obj.Size,
        SHA256:     obj.SHA256[:],
    }
    if err := s.repo.File.Create(ctx, row); err != nil {
        return model.File{}, err
    }
    return *row, nil
}
```

`Put` of the same bytes returns the existing key and does not write a second file. Keep `Object.Key` and `Object.SHA256`. Width and height are set for jpeg, png, gif, and webp, and stay `0` otherwise.

`ErrEmpty` and `ErrTooLarge` are storage sentinels. The service maps them to a client key. `ErrNotFound` and `ErrKey` stay storage errors at the storage boundary. Wrap them when they must leave the service. A missing object that a caller asked to open is `errs.FileNotFoundKey`:

```go
body, err := s.files.Open(ctx, key)
if errors.Is(err, storage.ErrNotFound) {
    return nil, errcore.New(ctx, errs.FileNotFoundKey)
}
```

`Remove` of a missing file returns nil. `Verify` re-reads the file and checks the SHA-256 the row stored. The HTTP and socket handlers from the sections above return this service error the same way. They do not inspect `storage.ErrTooLarge` themselves.

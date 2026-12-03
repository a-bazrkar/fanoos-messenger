# API usage

Skim this, then write the feature. Existing codes are the constants in `internal/errs`. Add a new one with the `def` pattern below. Returning the error is enough: Gin and the socket write the JSON and write the log.

You do not call the logger from a service. `classify.Log` runs once in the HTTP middleware or the socket write path. It calls `log.WithLevel` with the level stored on that code.

| Definition level | Logger call |
|---|---|
| `errcore.LogDebug` | `logger.Debug` |
| `errcore.LogInfo` | `logger.Info` |
| `errcore.LogWarn` | `logger.Warn` |
| `errcore.LogError` | `logger.Error` |

A not-found code is `LogInfo`, so it is not `log.Error()`. Database and internal codes are `LogError`, so those are. The log message is `"error"`. The cause is attached with `Err`. `Error()` is that same text if you print the value yourself.

## Return an error

```go
return nil, errcore.New(ctx, errs.ConversationNotFound)

return nil, errcore.Wrap(ctx, errs.DatabaseQueryFailed, err)

return nil, errcore.WrapWithMessage(ctx, errs.DatabaseQueryFailed, err, "list messages")
```

`New` has no underlying error. `Wrap` keeps the driver error for the log. The fourth argument of `WrapWithMessage` is `detail`, your note about which operation failed.

```go
err.Error()
// "database.query_failed: A database operation failed: list messages: ERROR: connection reset"
```

That string is code, registry message, detail, cause. The client gets only the first two:

```json
{"error":{"code":"database.query_failed","message":"A database operation failed"}}
```

A socket puts the same object under `error` and sets `"type":"error"`. Pass the request context or the `*websocket.Context` so the log line gets the user id and the request id.

```go
if errors.Is(err, errcore.New(nil, errs.UserNotFound)) { /* codes match */ }

err = err.WithMetadata(map[string]any{"conversation_id": id}) // log field, not JSON
```

`cmd/server` calls `errcore.MustLoad(errs.Catalogs()...)`, `errcore.SetDebug`, and `classify.Redact("password", "token")` before it mounts HTTP middleware with `srv.Use`. `Redact` replaces those exact `WithMetadata` keys with `[redacted]` in the log. The cause, `detail`, and the client message are not passed through it. `classify.Redact()` with no keys clears it.

`APP_DEBUG=true` adds `error.stack` to the JSON. The cause and `detail` stay out of it.

In Gin, `c.Error(err)` or `transport.AbortWithError(c, err)` is the handoff. The status is the number on the definition (`404`, `401`, `503`). That number is the HTTP status code.

A plain `error` from GORM, storage, the validator, or the token parser becomes `internal.unexpected_error` if you return it raw. Wrap it first.

## Add a code

In `internal/errs/code.go`:

```go
MessageEditExpired errcore.Code = "message.edit_expired"
```

On the domain struct, one method is one error:

```go
func (Message) EditExpired() errcore.Definition {
    return errcore.Def(MessageEditExpired, errcore.CategoryValidation, "This message can no longer be edited", http.StatusBadRequest, errcore.LogInfo, false, false)
}
```

Arguments: code, category, client sentence, HTTP status, log level, retryable, alert. The status is an `http.Status*` constant. `errcore.MustLoad(errs.Catalogs()...)` calls every exported method that returns `errcore.Definition`.

`errcore.DefClose` is the same, plus a close code. The socket then gets a close frame and no error event. Gin still returns the JSON.

```go
return errcore.DefClose(AuthTokenExpired, errcore.CategoryAuthentication, "Token has expired", http.StatusUnauthorized, errcore.LogWarn, false, false, errcore.CloseCodeAuth)
```

| Close | When |
|---|---|
| none (`Def`) | Error event, socket stays open. This is the normal case, including `auth.forbidden`. |
| `4001` `CloseCodeAuth` | `user.invalid_credentials`, `auth.unauthorized`, `auth.token_expired`, `auth.invalid_token`. Close frame only. |
| `4000` | Panic in the read, write, or dispatch goroutine. No JSON body. |
| `1000` | `Hub.Close`, `Kick`, `KickUser`. Reason `server shutting down`. |

A panic inside your handler returns `internal.panic_recovered` and leaves the socket open. A new close code must be in `4000`–`4999`.

Categories: `CategoryValidation`, `CategoryAuthentication`, `CategoryAuthorization`, `CategoryNotFound`, `CategoryConflict`, `CategoryRateLimit`, `CategoryExternal`, `CategoryDatabase`, `CategoryInternal`. Not-found, validation, and authorization stay open. Use `def` for those.

## WebSocket

```go
hub, err := websocket.NewHub(cfg.WebSocket, log)
srv, err := websocket.NewServer(hub, log, authenticate,
    websocket.WithOnConnect(joinRooms),
    websocket.WithAuthorizer(allowRoom),
)
srv.Router().Use(websocket.Recovery(log), websocket.Access(log), websocket.RequireUser)
```

`cfg.WebSocket` comes from `config.Load` (`WEBSOCKET_*` in `.env.example`). `authenticate` returns `Identity{UserID, Platform, ExpiresAt}` or an `errs` error. That error is HTTP JSON and no socket.

`WithOnConnect` joins rooms after upgrade. An error drops that socket. `WithAuthorizer` enables `room.join` and `room.leave`. Return `errs.AuthForbidden` to refuse one room. The socket stays open.

```go
srv.Router().Handle("message.send", func(c *websocket.Context) (any, error) {
    var body struct {
        ConversationID int64  `json:"conversation_id"`
        Text           string `json:"text"`
    }
    if err := c.Bind(&body); err != nil {
        return nil, err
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

`Bind` decodes `data`. A success with an `id` is written back. A success with an empty `id` writes nothing. Publish after the database commit. A full send buffer drops that one frame. `PublishUser` and `PublishUsers` hit every open device for those users.

```go
hub.Join(conn.ID(), websocket.RoomOf("conversation", id))
hub.Leave(conn.ID(), room)
hub.Kick(connID)
hub.KickUser(userID)
srv.Router().Handle("typing.start", onTyping, websocket.RateLimit(websocket.Limit{Rate: 4, Burst: 4}))
```

`c.Conn.ID`, `UserID`, `Platform`, and `ExpiresAt` are fixed at upgrade. The hub does not know DND or who is in a conversation. You decide that before `Join` and `PublishUser`.

```go
err = hub.Close(ctx) // connection.closing, then close 1000
```

## Storage

```go
store, err := storage.New(cfg.Storage) // STORAGE_ROOT, STORAGE_MAX_BYTES
obj, err := store.Put(ctx, file)       // obj.Key, Size, SHA256, MIME, Width, Height
f, err := store.Open(ctx, obj.Key)     // caller closes f
err = store.Remove(ctx, obj.Key)       // missing file is success
err = store.Verify(ctx, obj.Key, obj.SHA256)
```

The key is `<2 hex>/<sha256 hex>`. The same bytes return the same key. `ErrEmpty` and `ErrTooLarge` on put, `ErrNotFound` and `ErrKey` on open. Map them to an `errs` code before they leave the service.

## Timer

```go
clock := timer.New()
ms := clock.Now() // UTC unix milliseconds, the INTEGER stored in SQLite
```

The server builds one clock and passes it to `service.NewService`. Service methods stamp rows with `s.timer.Now()`.

## Hashid

```go
ids, err := hashid.New(cfg.HashID) // HASHID_SALT, HASHID_MIN_LENGTH
public, err := ids.Encode(id)      // one positive row id
id, err := ids.Decode(public)
```

The server passes that value to `service.NewService`. Service methods use `s.hashid.Encode` and `s.hashid.Decode`.

## Validation

```go
err := h.validator.Validate(&body) // validate tags
if err != nil {
    return nil, errcore.Wrap(ctx, errs.ValidationInvalidInput, err)
}
```

The server builds one validator and passes it to the HTTP and WebSocket handlers. The field list is the cause, in `Error()` and the log. The client sees `validation.invalid_input`.

## Tokens

The server builds one signer with `token.New(cfg.Token)` (`TOKEN_SECRET`, `TOKEN_ISSUER`, `TOKEN_ACCESS_TTL`) and passes it on `service.Utility`. Service methods use `s.utils.Token`.

```go
raw, expiresAt, err := s.utils.Token.Sign(userID) // HS256 access token
userID, err := s.utils.Token.Parse(raw)           // signature, issuer, expiry
plain, hash, err := token.NewRefresh()            // send plain once, store hash
```

Put `expiresAt` on `Identity.ExpiresAt` when the socket opens. A parse failure is a plain Go error. Wrap it as `errs.AuthInvalidToken`.

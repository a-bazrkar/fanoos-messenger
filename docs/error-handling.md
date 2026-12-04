# Error handling

This is the mechanism in `internal/packages/errcore`. Application catalogs register categories, numeric codes, keys, and client messages. Those catalogs change. This guide does not list them.

Two keys are reserved by the package. The application registers their message, category, HTTP status, and alert flag:

- `internal.unexpected_error` (`errcore.InternalUnexpectedErrorKey`, code `10161`)
- `internal.panic_recovered` (`errcore.InternalPanicRecoveredKey`, code `10162`)

`SetDefault` panics when either key is missing. `Fallback` returns the registered `internal.unexpected_error` definition. The package does not invent a message or a status for it.

```go
func SetDefault(r *Registry) {
    if r == nil {
        panic("errcore: nil registry")
    }
    if _, ok := r.Lookup(InternalUnexpectedErrorKey); !ok {
        panic("errcore: " + string(InternalUnexpectedErrorKey) + " is not registered")
    }
    if _, ok := r.Lookup(InternalPanicRecoveredKey); !ok {
        panic("errcore: " + string(InternalPanicRecoveredKey) + " is not registered")
    }
    defaultRegistry.Store(r)
}

func Fallback() Definition {
    def, ok := Lookup(InternalUnexpectedErrorKey)
    if !ok {
        panic("errcore: " + string(InternalUnexpectedErrorKey) + " is not registered")
    }
    return def
}
```

## Concepts

### Code and key

`Code` is the number sent to clients. Valid codes are `10000` through `19999`.

`Key` is the stable identifier, lowercase segments separated by dots, such as `user.not_found`. Call sites and clients match on the key. The public message is text for a person. It is not a branch condition.

```go
// Code is the numeric identifier sent to clients.
type Code int

// Key is the stable, lowercase, dot-separated identifier.
// Call sites match on a key. They must not branch on the public message.
type Key string

const (
    InternalUnexpectedErrorCode Code = 10161
    InternalPanicRecoveredCode  Code = 10162

    InternalUnexpectedErrorKey Key = "internal.unexpected_error"
    InternalPanicRecoveredKey  Key = "internal.panic_recovered"
)
```

`errors.Is` on an `*errcore.Error` matches the key. Two errors with the same key match. The numeric code is not compared.

```go
func (e *Error) Is(target error) bool {
    if e == nil || target == nil || e.Key == "" {
        return false
    }
    other, ok := target.(*Error)
    if !ok || other == nil || other.Key == "" {
        return false
    }
    return e.Key == other.Key
}
```

### Category

A category binds three facts that many definitions share:

- a public name, uppercase words and underscores, such as `NOT_FOUND`
- an HTTP status from 400 through 599
- a log level: `debug`, `info`, `warn`, or `error`

```go
type Category struct {
    name      string
    status    int
    level     LogLevel
    rateLimit bool
}

func NewCategory(name string, status int, level LogLevel) Category {
    return Category{name: name, status: status, level: level}
}

// WithRateLimit marks the category so a retry policy other than SendNone fills
// retry_after_ms from the limiter that rejected the call.
func (c Category) WithRateLimit() Category {
    c.rateLimit = true
    return c
}
```

`WithRateLimit` marks the category so a retry policy can fill `retry_after_ms` from the wait stored on the error. The flag does not send retry fields and does not compute the wait. The caller computes the milliseconds, usually from a limiter, and stores them with `WithRetryAfter`. `Classify` copies that number only when the definition's `RetrySend` is not `SendNone` and the definition's own `RetryAfter` is zero. A positive `RetryAfterMillis` on the definition replaces the limiter wait. `SendClientAndServer` puts the number in the client JSON. `SendServerOnly` puts it only on the log line.

`Def` copies the category status onto `HTTPStatus` and the category level onto `LogLevel`.

### Definition

A definition is the contract for one key.

```go
type Definition struct {
    Code        Code
    Key         Key
    Category    Category
    Message     string
    HTTPStatus  int
    RetrySend   RetrySend
    RetryAfter  int
    Retryable   bool
    LogLevel    LogLevel
    ShouldAlert bool
    Socket      SocketPolicy
    CloseCode   int
}
```

Build it with `Def`, then chain the setters you need. `Def` itself sets `Socket` to the unexported default `sendEvent` (send an error event, leave the connection open), `RetrySend` to `SendNone` (write retry fields nowhere), `Retryable` to false, and `ShouldAlert` to false. Status and level come from the category. Callers do not set `sendEvent`.

```go
func Def(code Code, key Key, category Category, message string) Definition {
    return Definition{
        Code:       code,
        Key:        key,
        Category:   category,
        Message:    message,
        HTTPStatus: category.Status(),
        LogLevel:   category.Level(),
        Socket:     sendEvent,
        RetrySend:  SendNone,
        Retryable:  false,
    }
}
```

The policies are real strings. An empty string is not a policy. `Validate` rejects it.

```go
const (
    sendEvent        SocketPolicy = "event"       // unexported default
    CloseWithoutEvent  SocketPolicy = "close"
    CloseWithEvent     SocketPolicy = "event_close"
)

const (
    SendNone            RetrySend = "none"
    SendServerOnly      RetrySend = "server"
    SendClientAndServer RetrySend = "client_server"
)
```

Setters return a copy:

```go
func (d Definition) SetRetryable(policy RetrySend) Definition {
    switch policy {
    case SendNone, SendServerOnly, SendClientAndServer:
    default:
        panic("errcore: invalid retry policy " + string(policy))
    }
    d.RetrySend = policy
    d.Retryable = policy != SendNone
    return d
}

func (d Definition) CloseSocket(policy SocketPolicy) Definition {
    if policy != CloseWithoutEvent && policy != CloseWithEvent {
        panic("errcore: CloseSocket requires a closing policy")
    }
    d.Socket = policy
    d.CloseCode = WSCloseCode(d.HTTPStatus)
    return d
}

func WSCloseCode(httpStatus int) int {
    return 4000 + httpStatus
}
```

- `OverrideLogLevel` replaces the level the category bound
- `WithAlert` sets `ShouldAlert`. The flag is written on the log line
- `SetRetryable` chooses where retry fields are written. `SendServerOnly` writes them on the log line. `SendClientAndServer` writes them on the log line and in the client JSON. `Retryable` is true for every policy other than `SendNone`
- `RetryAfterMillis` sets a fixed wait in milliseconds. A negative value is stored as zero. A positive value replaces the wait taken from a limiter
- `CloseSocket` requires `CloseWithoutEvent` or `CloseWithEvent`. It sets `CloseCode` to `4000 + HTTP status`. A 401 definition closes with `4401`

One definition that closes the socket, and one that tells the client to retry:

```go
errcore.Def(code, key, authCategory, "Invalid token").CloseSocket(errcore.CloseWithoutEvent)

errcore.Def(code, key, rateLimitCategory, "Rate limit exceeded").
    SetRetryable(errcore.SendClientAndServer)
```

`Validate` rejects a definition whose `Retryable` flag disagrees with `RetrySend`, an empty socket policy, a close code without a closing policy, a protocol close code outside `4000`–`4999`, a status that does not match the category, an empty message, a bad key, or a code outside `10000`–`19999`.

### Registry

The registry is an immutable map from key to definition. `NewRegistry` validates and returns one. `SetDefault` publishes it for the process. `Lookup`, `New`, `Wrap`, `Classify`, and `Fallback` read that registry. Later calls do not mutate the map.

```go
type Registry struct {
    byKey map[Key]Definition
}

func (r *Registry) Lookup(key Key) (Definition, bool) {
    if r == nil {
        return Definition{}, false
    }
    def, ok := r.byKey[key]
    return def, ok
}
```

`MustRegisterCategories` installs the only categories `MustLoad` accepts. A definition whose category value is not exactly one of those values panics at load. The match includes the rate-limit flag.

```go
func RegisteredCategory(c Category) bool {
    table := categorySet.Load()
    if table == nil {
        return false
    }
    got, ok := table.byName[c.name]
    return ok && got == c
}
```

### Error and client message

`*errcore.Error` is the value handlers return.

```go
type Error struct {
    Code     Code
    Key      Key
    Category Category
    Message  string
    Cause    error
    Metadata map[string]any

    detail     string
    op         Operation
    retryAfter int
}

type Operation struct {
    RequestID         string
    TraceID           string
    UserID            int64
    HasUserID         bool
    ConversationID    int64
    HasConversationID bool
    ConnectionID      string
    Method            string
    Path              string
    Frames            []string
}
```

`Message` is the registry text captured at construction. `detail` is an internal note. It is included in `Error()` so a log can show it. It is never copied into the client JSON. `Cause` stays on the unwrap chain for `errors.Is` and `errors.As`. Its text is logged. It is not a client field.

```go
func (e *Error) Error() string {
    if e == nil {
        return ""
    }
    msg := string(e.Key)
    if e.Message != "" {
        msg += ": " + e.Message
    }
    if e.detail != "" {
        msg += ": " + e.detail
    }
    if e.Cause != nil {
        msg += ": " + e.Cause.Error()
    }
    return msg
}

func (e *Error) Unwrap() error {
    if e == nil {
        return nil
    }
    return e.Cause
}
```

`Error()` returns `key: message: detail: cause` with empty parts omitted. That string is for logs. Client responses use the registry message.

### Classification

`classify.Classify` turns any `error` into one struct the transports share. `Classify` does not log and does not write a response. The caller does that.

```go
type Classification struct {
    Code       errcore.Code
    Key        errcore.Key
    Category   errcore.Category
    Message    string
    HTTPStatus int

    LogLevel     errcore.LogLevel
    ShouldLog    bool
    ShouldAlert  bool
    Retryable    bool
    RetrySend    errcore.RetrySend
    RetryAfterMs int

    Socket    errcore.SocketPolicy
    CloseCode int

    Cause     error
    Metadata  map[string]any
    Stack     string
    Operation errcore.Operation
}
```

`Message` is safe for clients. `Cause`, `Metadata`, and `Stack` are for logs. `Socket` and `CloseCode` are copied from the definition. Classify does not open or close a connection.

A nil error becomes a zero classification with `ShouldLog` false. `classify.Log` writes nothing for it.

### What is internal, what is public

The only object a client receives is `PublicError`.

```go
type PublicError struct {
    Code         int      `json:"code"`
    Key          string   `json:"key"`
    Message      string   `json:"message"`
    Stack        []string `json:"stack,omitempty"`
    Retryable    bool     `json:"retryable,omitempty"`
    RetryAfterMs int      `json:"retry_after_ms,omitempty"`
}

type HTTPBody struct {
    Error PublicError `json:"error"`
}

type Event struct {
    Type  string      `json:"type"`
    Error PublicError `json:"error"`
}
```

Internal, server only:

- the Go cause, including driver text
- `detail`
- metadata, after the redactor
- the panic value
- the Go stack on the log line
- request id, trace id, user id, conversation id, connection id
- category name, log level, alert flag

Public, client JSON:

- `code` (number)
- `key` (string)
- `message` (registry text)
- `stack`, only when `SetDebug(true)` is on at response time
- `retryable` and `retry_after_ms`, only when the definition uses `SendClientAndServer`

`Public` is the function that drops everything else:

```go
func Public(class classify.Classification) PublicError {
    class = prepare(class)
    out := PublicError{Code: int(class.Code), Key: string(class.Key), Message: class.Message}
    if class.RetrySend == errcore.SendClientAndServer {
        out.Retryable = class.Retryable
        if class.RetryAfterMs > 0 {
            out.RetryAfterMs = class.RetryAfterMs
        }
    }
    if !errcore.Debug() {
        return out
    }
    if class.Stack != "" {
        out.Stack = splitStack(class.Stack)
        return out
    }
    if len(class.Operation.Frames) > 0 {
        out.Stack = class.Operation.Frames
    }
    return out
}
```

## Components

### errcore

Types and constructors live in the root package. Each constructor calls `build`.

```go
func New(ctx context.Context, key Key) *Error {
    return build(ctx, key, nil, "")
}

func Wrap(ctx context.Context, key Key, cause error) *Error {
    return build(ctx, key, cause, "")
}

func WrapWithMessage(ctx context.Context, key Key, cause error, detail string) *Error {
    return build(ctx, key, cause, detail)
}
```

`WithMetadata` returns a copy that merges log fields. An empty key is skipped. The receiver is unchanged. `WithRetryAfter` returns a copy with a computed wait in milliseconds. A non-positive wait returns the same pointer.

```go
func (e *Error) WithRetryAfter(ms int) *Error {
    if e == nil || ms <= 0 {
        return e
    }
    cp := *e
    cp.retryAfter = ms
    return &cp
}
```

`Operation()` returns the ids copied at construction, and caller frames when debug was on at construction.

Context helpers store those ids. An empty string is not stored. A nil context is treated as `context.Background` on the `With*` side and as missing on the getter side. The context value itself is not stored on the error.

```go
func WithRequestID(ctx context.Context, id string) context.Context {
    return withString(ctx, keyRequestID, id)
}

func withString(ctx context.Context, k ctxKey, id string) context.Context {
    if ctx == nil {
        ctx = context.Background()
    }
    if id == "" {
        return ctx
    }
    return context.WithValue(ctx, k, id)
}

func WithUserID(ctx context.Context, id int64) context.Context {
    return withInt(ctx, keyUserID, id)
}
```

The same pair exists for trace id, conversation id, connection id, method, and path. `UserID` of `0` is stored. `HasUserID` is then true. A missing user id and a stored `0` are different.

Startup is `MustRegisterCategories`, `MustLoad`, `SetDebug`, and `classify.Redact` or `classify.SetMetadataRedactor`. `Debug` reports the flag. `Keys` and `Definitions` read the process registry. `Definitions` returns a copy.

### classify

`Classify(err)` reads the process registry and the redactor. The four branches are the whole function:

```go
func Classify(err error) Classification {
    if err == nil {
        return Classification{}
    }
    var app *errcore.Error
    if !stderrors.As(err, &app) || app == nil {
        return fromDefinition(errcore.Fallback(), err, nil, errcore.Operation{})
    }
    op := app.Operation()
    def, ok := errcore.Lookup(app.Key)
    if !ok {
        meta := applyMetadataRedactor(app.Metadata)
        out := make(map[string]any, len(meta)+1)
        for k, v := range meta {
            out[k] = v
        }
        out["unregistered_code"] = string(app.Key)
        return fromDefinition(errcore.Fallback(), err, out, op)
    }
    return fromDefinition(def, err, applyMetadataRedactor(app.Metadata), op)
}
```

`fromDefinition` copies the contract onto the classification and sets `ShouldLog` because `Classify` is only called with a non-nil error. The wait is resolved here:

```go
func retryAfter(def errcore.Definition, cause error) int {
    if def.RetrySend == errcore.SendNone {
        return 0
    }
    if def.RetryAfter > 0 {
        return def.RetryAfter
    }
    if !def.Category.HasRateLimit() {
        return 0
    }
    var app *errcore.Error
    if !stderrors.As(cause, &app) || app == nil {
        return 0
    }
    return app.RetryAfter()
}
```

`Log(log, class, ctx, scope)` writes one structured line. A nil logger writes nothing. A disabled level writes nothing. `Classify` does not call `Log`.

Field order for ids and routes:

1. the operation snapshot captured when the error was built
2. the same fields on `ctx`, when the snapshot is empty
3. `scope.Method` and `scope.Path`, which replace both

```go
type Scope struct {
    Transport string
    Component string
    Method    string
    Path      string
}
```

`scope.Transport` and `scope.Component` come only from the scope. `component` is omitted when it is empty or equal to `transport`. The writes that implement that order:

```go
if id := firstString(class.Operation.RequestID, requestID(ctx)); id != "" {
    ev.Str("request_id", id)
}
if class.Operation.HasUserID {
    ev.Int64("user_id", class.Operation.UserID)
} else if id, ok := userID(ctx); ok {
    ev.Int64("user_id", id)
}
if scope.Component != "" && scope.Component != scope.Transport {
    ev.Str("component", scope.Component)
}
if method := firstString(scope.Method, firstString(class.Operation.Method, methodOf(ctx))); method != "" {
    ev.Str("method", method)
}
```

`firstString` returns the first non-empty argument. That is why a method on `Scope` replaces the method stored on the operation.

`Redact(keys...)` installs a process redactor that replaces those metadata keys with `"[redacted]"` before classify stores them and again before log writes them. `Redact()` with no keys clears it. `SetMetadataRedactor` installs a custom function. Nil clears it.

```go
func Redact(keys ...string) {
    set := make(map[string]struct{}, len(keys))
    for _, key := range keys {
        if key == "" {
            continue
        }
        set[key] = struct{}{}
    }
    if len(set) == 0 {
        SetMetadataRedactor(nil)
        return
    }
    SetMetadataRedactor(func(meta map[string]any) map[string]any {
        if len(meta) == 0 {
            return meta
        }
        out := maps.Clone(meta)
        for key := range set {
            if _, ok := out[key]; ok {
                out[key] = "[redacted]"
            }
        }
        return out
    })
}
```

`MetricKey(transport)` returns the key string, the category name, and the transport. It omits user, request, and conversation ids so a counter stays low-cardinality. Nothing in this package increments a counter.

### transport

`prepare` runs inside `Public`. An empty code, key, message, or an HTTP status outside 400–599 is replaced from `Fallback`. `Classify` already fills these. `prepare` is the last guard before a body is written.

```go
func prepare(class classify.Classification) classify.Classification {
    fb := errcore.Fallback()
    if class.Code == 0 {
        class.Code = fb.Code
    }
    if class.Key == "" {
        class.Key = fb.Key
    }
    if class.Message == "" {
        class.Message = fb.Message
    }
    if class.HTTPStatus < 400 || class.HTTPStatus > 599 {
        class.HTTPStatus = fb.HTTPStatus
    }
    return class
}

func HTTPBodyFrom(class classify.Classification) HTTPBody {
    return HTTPBody{Error: Public(class)}
}

func EventFrom(class classify.Classification) Event {
    return Event{Type: EventTypeError, Error: Public(class)}
}
```

HTTP. `AbortWithError` classifies, logs once through the logger argument, writes the JSON body, and aborts. A nil logger writes no line. A second call on the same request does not log again and does not replace a written body.

```go
func AbortWithError(c *gin.Context, log logger.Logger, err error) {
    if c == nil || err == nil {
        return
    }
    class := classify.Classify(err)
    if !isHandled(c) {
        markHandled(c)
        classify.Log(log, class, requestContext(c), httpScope(c))
    }
    WriteHTTPError(c, class)
}

func WriteHTTPError(c *gin.Context, class classify.Classification) {
    if c == nil {
        return
    }
    if c.Writer.Written() {
        c.Abort()
        return
    }
    class = prepare(class)
    c.AbortWithStatusJSON(class.HTTPStatus, HTTPBodyFrom(class))
}
```

`WriteHTTPError` does not log. Recovery uses it after the panic line is already written. The scope `AbortWithError` passes is the request method and path, so those replace the method and path on the operation:

```go
func httpScope(c *gin.Context) classify.Scope {
    scope := classify.Scope{Transport: "http", Component: "http"}
    if c == nil || c.Request == nil {
        return scope
    }
    scope.Method = c.Request.Method
    if c.Request.URL != nil {
        scope.Path = c.Request.URL.Path
    }
    return scope
}
```

WebSocket. The caller is the only goroutine writing data frames. This package does not take a write lock. `Respond` applies the socket policy:

```go
func Respond(conn *websocket.Conn, class classify.Classification) error {
    if conn == nil {
        return stderrors.New("transport: nil connection")
    }
    switch class.Socket {
    case errcore.CloseWithoutEvent:
        decision, _ := CloseDecision(class)
        return WriteClose(conn, decision.Code, decision.Reason)
    case errcore.CloseWithEvent:
        if err := WriteEvent(conn, class); err != nil {
            return err
        }
        decision, _ := CloseDecision(class)
        return WriteClose(conn, decision.Code, decision.Reason)
    default:
        return WriteEvent(conn, class)
    }
}
```

`WriteEvent` returns a write error and does not write again. `CloseConn` sends a close frame when the policy closes. `WriteControl` is safe while another goroutine writes data frames. A policy that keeps the socket open returns an error and writes nothing.

`WriteClose` requires a code in `4000`–`4999`. The reason is truncated to 123 bytes on a UTF-8 boundary. An empty reason becomes `Fallback().Message`.

```go
const CloseCodePanic = 4000
```

`CloseCodePanic` is the close code for a recovered panic. `WSCloseCode` never returns it, because `4000 + status` for a real HTTP status is `4400` or higher.

### recovery

`report` is the shared panic path. It wraps the value as `internal.panic_recovered`, classifies it, stores the Go stack on the classification, and logs once.

```go
func report(log logger.Logger, value any, stack []byte, ctx context.Context, scope classify.Scope) classify.Classification {
    err := errcore.Wrap(ctx, errcore.InternalPanicRecoveredKey, panicCause(value))
    class := classify.Classify(err)
    class.Stack = string(stack)
    classify.Log(log, class, ctx, scope)
    return class
}

func panicCause(value any) error {
    if err, ok := value.(error); ok && err != nil {
        return err
    }
    return fmt.Errorf("%v", value)
}
```

`Gin(log)` is Gin's recovery middleware with Gin's own logger disabled. The panic is logged once through `log`, then `WriteHTTPError` writes the public body. A body that was already written is left unchanged.

```go
func Gin(log logger.Logger) gin.HandlerFunc {
    return gin.CustomRecoveryWithWriter(nil, func(c *gin.Context, recovered any) {
        class := report(log, recovered, debug.Stack(), requestContext(c), classify.Scope{
            Transport: "http",
            Component: "gin",
            Method:    method,
            Path:      path,
        })
        if c.Writer.Written() {
            c.Abort()
            return
        }
        transport.WriteHTTPError(c, class)
    })
}
```

`Do` runs `fn` on the caller goroutine and recovers a panic there. `Go` does the same in a new goroutine. A nil `fn` returns immediately. When `conn` is set, a close frame is sent with `WriteClose` and `CloseCodePanic`, so it does not share the data-frame writer. A nil `conn` is only logged. The close reason is `class.Message`, the registry text, which does not include the panic value.

```go
func Do(log logger.Logger, conn *websocket.Conn, cc ConnContext, fn func()) {
    if fn == nil {
        return
    }
    defer func() {
        value := recover()
        if value == nil {
            return
        }
        class := report(log, value, debug.Stack(), cc.context(), classify.Scope{
            Transport: "websocket",
            Component: "websocket",
        })
        if conn == nil {
            return
        }
        if err := transport.WriteClose(conn, transport.CloseCodePanic, class.Message); err != nil && log != nil {
            log.WithLevel(logger.Error).Err(err).Str("connection_id", cc.ConnectionID).Msg("websocket close after panic failed")
        }
    }()
    fn()
}
```

`ConnContext.context` copies the connection ids. A zero user id or conversation id is left unset.

## Flow

### 1. Startup installs the contract

The process has one registry, one category set, one debug flag, and one metadata redactor. Call these before the server accepts traffic.

```go
errcore.MustRegisterCategories(categories...)
errcore.MustLoad(catalogs...)
errcore.SetDebug(debug)
classify.Redact("password", "token")
```

1. `MustRegisterCategories` stores the category values definitions may use.
   1. An empty list panics.
   2. A duplicate name panics.
   3. A name that is not uppercase words and underscores panics.
   4. A status outside 400–599 panics.
   5. A log level other than `debug`, `info`, `warn`, or `error` panics.
2. `MustLoad` reads each catalog struct and installs the registry.
   1. A nil catalog, a nil pointer, or a value that is not a struct panics.
   2. An anonymous struct panics because it has no name. The name is the struct type name in lower case, and it is used only to reject a duplicate catalog. It is not sent to clients or logs.
   3. Every exported method must be `func() Definition`. Any other signature panics with the method name. A catalog with no such methods panics.

```go
for i := 0; i < typ.NumMethod(); i++ {
    method := typ.Method(i)
    bound := v.Method(i)
    bt := bound.Type()
    if bt.NumIn() != 0 || bt.NumOut() != 1 || bt.Out(0) != defType {
        panic(fmt.Sprintf("errcore: catalog %s method %s must be func() Definition", name, method.Name))
    }
    defs = append(defs, bound.Call(nil)[0].Interface().(Definition))
}
```

   4. Each definition's category must be one of the values from step 1. A lookalike built with `NewCategory` that was not registered panics.
   5. `NewRegistry` validates keys, codes, messages, status, socket policy, and retry policy. A duplicate key or a duplicate numeric code panics.
   6. `SetDefault` panics when `internal.unexpected_error` or `internal.panic_recovered` is absent. The check is the function at the top of this guide.
3. `SetDebug` records whether client responses may include a stack. The flag is process-wide. Frames are captured at `New` / `Wrap` only when the flag is already true.

```go
func SetDebug(on bool) {
    debugOn.Store(on)
}
```

4. `classify.Redact` or `SetMetadataRedactor` installs the metadata rewrite. Skip the call when no key needs rewriting.

### 2. A call site builds an error

```go
ctx = errcore.WithRequestID(ctx, requestID)
err := errcore.WrapWithMessage(ctx, key, cause, "SELECT id FROM users").
    WithMetadata(map[string]any{"table": "users"})
```

`build` is what `New`, `Wrap`, and `WrapWithMessage` share:

```go
func build(ctx context.Context, key Key, cause error, detail string) *Error {
    e := &Error{
        Key:    key,
        Cause:  cause,
        detail: detail,
        op:     captureOperation(ctx),
    }
    if Debug() {
        e.op.Frames = captureFrames()
    }
    if def, ok := Lookup(key); ok {
        e.Code = def.Code
        e.Category = def.Category
        e.Message = def.Message
    }
    return e
}
```

1. `captureOperation` copies request id, trace id, user id, conversation id, connection id, method, and path off `ctx`. The context is not retained. Cancelling `ctx` does not clear the snapshot.
2. When `Debug()` is true, `build` appends up to 32 caller frames. Frames inside `runtime` and inside `errcore` are dropped. The file path is the path `runtime` reported.
3. `Lookup` fills `Code`, `Category`, and `Message` when the key is registered.
   1. A known key carries the registry message. `detail` and `cause` stay off that message. They stay on the `Error` value.
   2. An unknown key still returns an `*Error`. The `if def, ok` branch is skipped, so `Code`, `Category`, and `Message` stay empty. The key, cause, detail, and operation are kept. `Classify` maps it to the fallback.
4. `Error()` is the string logs use when they print the cause chain. It is not the HTTP or WebSocket body. The client body is `Public`.
5. `WithMetadata` and `WithRetryAfter` return new values. Handlers can add a limiter wait without changing the definition's fixed wait.

### 3. Classify resolves one public result

`class := classify.Classify(err)`. The function is in the classify section above. Each branch below is one path through it.

#### 3.1 A nil error

```go
if err == nil {
    return Classification{}
}
```

`ShouldLog` is false. `Log` returns. Transports should not be called with it.

#### 3.2 A known key

`errors.As` finds the `*errcore.Error`, including when it is wrapped with `fmt.Errorf("%w")`. `Lookup` hits.

```go
return fromDefinition(def, err, applyMetadataRedactor(app.Metadata), op)
```

1. Code, key, category, message, HTTP status, log level, alert, retry policy, socket policy, and close code are copied from that definition.
2. `ShouldLog` is set to true inside `fromDefinition`.
3. Metadata is passed through the redactor. The map on the error is left as the caller built it.
4. The operation snapshot is copied.
5. The cause on the classification is the error passed to `Classify`, so the unwrap chain remains intact.
6. `RetryAfterMs` comes from `retryAfter`:
   1. `SendNone` yields `0`. A `WithRetryAfter` on the error is ignored.
   2. A positive `RetryAfterMillis` on the definition wins over `WithRetryAfter`.
   3. Otherwise a category with `WithRateLimit` uses `Error.RetryAfter`.
   4. Otherwise the wait is `0`.

#### 3.3 An unknown key

The error is still an `*errcore.Error`, and `Lookup` misses.

```go
out["unregistered_code"] = string(app.Key)
return fromDefinition(errcore.Fallback(), err, out, op)
```

1. The public fields come from `Fallback`, the registered `internal.unexpected_error` definition.
2. Metadata keeps the redacted caller map and adds `unregistered_code` set to the key that missed.
3. The operation snapshot is kept, so request ids captured at construction still reach the log.

#### 3.4 A plain error

A database error, `io.EOF`, or any value that is not an `*errcore.Error`.

```go
if !stderrors.As(err, &app) || app == nil {
    return fromDefinition(errcore.Fallback(), err, nil, errcore.Operation{})
}
```

1. The public fields come from `Fallback`.
2. The cause on the classification is that plain error. Its text is logged and is not placed in `message`.
3. The operation is empty. `Log` can still fill ids from the `ctx` argument.

### 4. Log writes one server line

`classify.Log(log, class, ctx, scope)`. The client never sees this line.

```go
func Log(log logger.Logger, class Classification, ctx context.Context, scope Scope) {
    if !class.ShouldLog || log == nil {
        return
    }
    ev := log.WithLevel(loggerLevel(class.LogLevel))
    ev.Int64("error_code", int64(class.Code))
    ev.Str("error_key", string(class.Key))
    ev.Str("error_category", class.Category.Name())
    if class.Cause != nil {
        ev.Err(class.Cause)
    }
    // request_id, trace_id, user_id, conversation_id, connection_id
    // transport, component, method, path
    if meta := applyMetadataRedactor(class.Metadata); len(meta) > 0 {
        ev.Interface("metadata", meta)
    }
    if class.Stack != "" {
        ev.Str("stack", class.Stack)
    }
    ev.Bool("alert", class.ShouldAlert)
    if class.RetrySend == errcore.SendServerOnly || class.RetrySend == errcore.SendClientAndServer {
        ev.Bool("retryable", class.Retryable)
        if class.RetryAfterMs > 0 {
            ev.Int64("retry_after_ms", int64(class.RetryAfterMs))
        }
    }
    ev.Msg("error")
}
```

The line is skipped when `ShouldLog` is false, `log` is nil, or the logger's level is above the classification level. The message text is `error`. `ev.Err` writes the cause, which for an `*errcore.Error` is the `Error()` string: key, registry message, detail, and the wrapped cause.

Fields, and when they are omitted:

| Field | When it is written |
| --- | --- |
| `error_code` | always |
| `error_key` | always |
| `error_category` | always |
| the cause (`Err`) | the classification has a cause |
| `request_id` | operation, otherwise `ctx` |
| `trace_id` | operation, otherwise `ctx` |
| `user_id` | operation when `HasUserID`, otherwise `ctx` when a user id was stored |
| `conversation_id` | operation when `HasConversationID`, otherwise `ctx` |
| `connection_id` | operation, otherwise `ctx` |
| `transport` | `scope.Transport` is non-empty |
| `component` | `scope.Component` is non-empty and different from `transport` |
| `method` | `scope.Method`, otherwise the operation, otherwise `ctx` |
| `path` | `scope.Path`, otherwise the operation, otherwise `ctx` |
| `metadata` | the redacted map is non-empty |
| `stack` | `class.Stack` is non-empty. Panic recovery sets this. Caller frames from `SetDebug` are not copied onto the log line |
| `alert` | always, true or false |
| `retryable` | `RetrySend` is `SendServerOnly` or `SendClientAndServer` |
| `retry_after_ms` | that same policy, and the wait is greater than 0 |

`SendNone` writes neither retry field. That is the `if` around `ev.Bool("retryable", ...)`.

### 5. HTTP writes the client body

`transport.AbortWithError(c, log, err)` is the call a Gin handler or the error middleware uses. The function is in the transport section.

1. `Classify` runs.
2. When this request has not logged an error yet, the handled flag is set and `Log` runs with transport `http`, component `http`, and the request method and path. Those scope fields replace the method and path on the operation.
3. A second `AbortWithError` on the same request finds the flag and does not log.
4. `WriteHTTPError` runs.
   1. A nil context returns.
   2. A body that was already written is aborted and left unchanged. `c.Writer.Written()` is that check.
   3. `prepare` fills any empty public field from `Fallback`.
   4. The status is `class.HTTPStatus`.
   5. The body is `HTTPBodyFrom`, which is `{"error": Public(class)}`.

Client object for a database failure whose definition is code `10141`, key `database.query_failed`, HTTP 500, the default open-socket policy, and `SendNone`:

```json
{"error":{"code":10141,"key":"database.query_failed","message":"A database operation failed"}}
```

1. `retryable` and `retry_after_ms` are added only for `SendClientAndServer`. A zero wait omits `retry_after_ms`. Both come from the `if class.RetrySend == errcore.SendClientAndServer` branch in `Public`.
2. `stack` is added only when `Debug()` is true.
   1. A non-empty `class.Stack` is split into lines, at most 64. Panic recovery sets this.
   2. Otherwise `Operation.Frames` are sent. Those frames exist only when debug was on at `New` or `Wrap`.
3. Cause text, detail, metadata, category, and alert are absent because `PublicError` has no fields for them.

`WriteHTTPError` is the same write without the log. Use it when the line was already written.

### 6. WebSocket applies the socket policy

`transport.Respond(conn, class)` switches on `class.Socket`. The switch is in the transport section.

#### 6.1 Default, connection stays open

`Def` selects this by setting `Socket` to the unexported `sendEvent`. Callers do not name it. The `default` branch of `Respond` writes one error event and leaves the connection open.

```json
{"type":"error","error":{"code":10141,"key":"database.query_failed","message":"A database operation failed"}}
```

The same public rules as HTTP apply: retry fields only for `SendClientAndServer`, stack only when debug is on. Both transports call `Public`.

#### 6.2 CloseWithoutEvent

`CloseSocket(CloseWithoutEvent)` selects this. `Respond` takes that branch: a close frame, and no error event.

1. The code is `class.CloseCode`, set by `CloseSocket` to `4000 + HTTP status`. A 401 definition closes with `4401`.
2. The reason is the public message, truncated to 123 bytes on a UTF-8 boundary.
3. An empty reason is replaced with `Fallback().Message` inside `WriteClose`.

#### 6.3 CloseWithEvent

`CloseSocket(CloseWithEvent)` selects this. `Respond` writes the error event, then the close frame. A failed event write returns before the close. The close code and reason follow 6.2.

#### 6.4 A failed write

`WriteEvent` returns the writer error and does not write a second frame. `Respond` returns that error before the close frame when the event write fails. That is the `if err := WriteEvent` check in the `CloseWithEvent` branch.

#### 6.5 Panic close

A recovered panic on a socket uses `WriteClose(conn, transport.CloseCodePanic, class.Message)`. `CloseCodePanic` is `4000`. It is not `4000 + 500`. The reason is the registry message for `internal.panic_recovered`. The panic value is on the log line, because `report` stored it as the cause, and is not in the reason.

### 7. A panic is recovered and then classified

#### 7.1 HTTP

`recovery.Gin(log)` is installed as middleware. The body of the recovery function is in the recovery section.

1. Gin catches the panic. `CustomRecoveryWithWriter(nil, ...)` disables Gin's own logger, so the line is not duplicated.
2. `report` wraps the value with `internal.panic_recovered`. An `error` panic stays the cause. Any other value is formatted with `%v` by `panicCause`.
3. `Classify` loads that definition.
4. The Go stack is stored on `class.Stack` and `Log` writes it. The log scope is transport `http`, component `gin`, plus the request method and path.
5. When the response was already written, the body is left unchanged and the request is aborted.
6. Otherwise `WriteHTTPError` writes the public JSON. The client message is the registry message. The panic text is not in that JSON, because `Public` copies `class.Message`, not the cause.
7. When `Debug()` is on, the client `stack` is the Go stack from step 4, capped at 64 lines by `splitStack`.

#### 7.2 WebSocket goroutines

`recovery.Do` and `recovery.Go` wrap a read loop, a write loop, or a dispatch loop. `Do` is in the recovery section.

1. A nil function returns before the `defer`.
2. `recover` runs. A nil recover value means the function returned normally, and the `defer` returns.
3. `report` classifies and logs with transport `websocket` and component `websocket`. `ConnContext` supplies request id, connection id, and, when non-zero, user id and conversation id.
4. A nil connection stops there.
5. Otherwise `WriteClose` sends code `4000` and the registry message. A close error is logged separately when `log` is non-nil. The caller may close the socket after `Do` returns. The close frame is sent first.

Handler panics inside the websocket router use `websocket.Recovery`, which classifies `internal.panic_recovered`, logs it, and returns the error to the connection. That path sends an error event and keeps the socket open, because the panic definition keeps the default open-socket policy unless the catalog calls `CloseSocket`. It is separate from `recovery.Do`, which closes the socket when a pump goroutine panics.

### 8. One failure, two views

A handler hits a driver error and wraps a registered key whose category is HTTP 500, log level `error`, the default open-socket policy, and `SendNone`. The numbers below are that definition: code `10141`, key `database.query_failed`, message `A database operation failed`, category `DATABASE`.

```go
err := errcore.Wrap(ctx, key, errors.New("UNIQUE constraint failed: users.email"))
```

`build` fills `Message` from the registry and stores the driver error on `Cause`. `ctx` holds request id `req-1`. Debug is off at construction and at response time, so `e.op.Frames` stays nil. The logger writes one JSON line. The cause is the `error` field, produced by `ev.Err(class.Cause)`, which calls `Error()`. The line's message is `error`, from `ev.Msg("error")`.

```json
{
  "level": "error",
  "error_code": 10141,
  "error_key": "database.query_failed",
  "error_category": "DATABASE",
  "error": "database.query_failed: A database operation failed: UNIQUE constraint failed: users.email",
  "request_id": "req-1",
  "transport": "http",
  "method": "POST",
  "path": "/v1/users",
  "alert": false,
  "message": "error"
}
```

`detail` sits between the registry message and the driver text when `WrapWithMessage` was used, because `Error()` concatenates key, message, detail, then cause. `metadata` appears when `WithMetadata` was used, after the redactor. `retryable` is absent because the policy is `SendNone` and the `if` in `Log` skips both retry fields. `stack` is absent because this is not a panic, so `class.Stack` is empty, and caller frames are not copied onto that field.

The client `error` object, on HTTP and on a WebSocket event, is `Public`:

```json
{"code":10141,"key":"database.query_failed","message":"A database operation failed"}
```

The driver text, the request id, and `alert` are absent. `PublicError` has no fields for them.

The same error with `SetDebug(true)` before `Wrap`, and still true when the body is written, adds `stack` to the client object. `build` captured `Operation.Frames`, and `Public` copies them when `class.Stack` is empty. The frames are caller locations. They do not include the driver string. The log line still has no `stack` field, because `Log` writes `class.Stack` only.

The same call with debug turned on only after `Wrap` sends no `stack`. Frames are captured at construction, inside `build`, and that call already returned.

A panic with debug off logs `stack` and the panic text, because `report` sets `class.Stack` before `Log`, and the panic value is the cause. The client still sees only the registry message for `internal.panic_recovered`, because `Debug()` is false and `Public` returns before copying the stack. With debug on at response time, the client also receives that Go stack, capped at 64 lines, and still does not receive the panic text.

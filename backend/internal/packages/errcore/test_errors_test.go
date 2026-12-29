//nolint:all // test file
package errcore

import (
	"context"
	stderrors "errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"testing"
)

const (
	codeUserNotFound         Key = "user.not_found"
	codeDatabaseQueryFailed  Key = "database.query_failed"
	codeConversationNotFound Key = "conversation.not_found"
	codeMessageNotFound      Key = "message.not_found"
	codeAuthInvalidToken     Key = "auth.invalid_token"
)

var (
	catNotFound = NewCategory("NOT_FOUND", 404, 4404, LogInfo)
	catDatabase = NewCategory("DATABASE", 500, 4500, LogError)
	catAuth     = NewCategory("AUTHENTICATION", 401, 4401, LogWarn)
	catInternal = NewCategory("INTERNAL", 500, 4500, LogError)
)

func TestMain(m *testing.M) {
	reg, err := NewRegistry([]Definition{
		Def(19001, codeUserNotFound, catNotFound, "User not found"),
		Def(19002, codeDatabaseQueryFailed, catDatabase, "A database operation failed"),
		Def(19003, codeConversationNotFound, catNotFound, "Conversation not found"),
		Def(19004, codeMessageNotFound, catNotFound, "Message not found"),
		Def(19005, codeAuthInvalidToken, catAuth, "Invalid token").CloseSocket(CloseWithoutEvent),
		Def(InternalUnexpectedErrorCode, InternalUnexpectedErrorKey, catInternal, "Registered fallback").WithAlert(),
		Def(InternalPanicRecoveredCode, InternalPanicRecoveredKey, catInternal, "Registered panic").WithAlert(),
	})
	if err != nil {
		panic(err)
	}
	SetDefault(reg)
	os.Exit(m.Run())
}

func TestNewUsesRegistry(t *testing.T) {
	err := New(nil, codeUserNotFound)
	if err.Key != codeUserNotFound || err.Category != catNotFound || err.Message != "User not found" {
		t.Fatalf("error = %+v", err)
	}
	if err.Cause != nil || err.detail != "" {
		t.Fatalf("new error carries cause or detail: %+v", err)
	}
}

func TestIsKey(t *testing.T) {
	err := New(nil, codeUserNotFound)
	if !IsKey(err, codeUserNotFound) {
		t.Fatal("matching key was rejected")
	}
	if IsKey(err, codeConversationNotFound) {
		t.Fatal("different key matched")
	}
	if !IsKey(fmt.Errorf("load user: %w", err), codeUserNotFound) {
		t.Fatal("wrapped application error was not found")
	}
	if IsKey(stderrors.New("plain"), codeUserNotFound) {
		t.Fatal("plain error matched")
	}
	if IsKey(nil, codeUserNotFound) {
		t.Fatal("nil error matched")
	}
}

func TestWrapUnwrapAndIs(t *testing.T) {
	cause := stderrors.New("sql connection")
	err := Wrap(nil, codeDatabaseQueryFailed, cause)
	if !stderrors.Is(err, cause) {
		t.Fatal("cause was dropped")
	}
	if stderrors.Unwrap(err) != cause {
		t.Fatal("unwrap mismatch")
	}
	if !stderrors.Is(err, New(nil, codeDatabaseQueryFailed)) {
		t.Fatal("same code did not match")
	}
	if stderrors.Is(err, New(nil, codeUserNotFound)) {
		t.Fatal("different code matched")
	}

	wrapped := fmt.Errorf("load user: %w", New(nil, codeConversationNotFound))
	if !stderrors.Is(wrapped, New(nil, codeConversationNotFound)) {
		t.Fatal("wrapped application error was not found")
	}
	var target *Error
	if !stderrors.As(wrapped, &target) {
		t.Fatal("errors.As failed")
	}
	if target.Key != codeConversationNotFound || target.Message != "Conversation not found" {
		t.Fatalf("as = %+v", target)
	}
}

func TestWrapWithMessageKeepsPublicMessage(t *testing.T) {
	cause := io.EOF
	err := WrapWithMessage(nil, codeUserNotFound, cause, "SELECT secret FROM users")
	if err.Message != "User not found" {
		t.Fatalf("public message = %q", err.Message)
	}
	if err.detail != "SELECT secret FROM users" {
		t.Fatalf("detail = %q", err.detail)
	}
	text := err.Error()
	for _, part := range []string{"user.not_found", "User not found", "SELECT secret FROM users", "EOF"} {
		if !strings.Contains(text, part) {
			t.Fatalf("Error() = %q, missing %q", text, part)
		}
	}
}

func TestWithServerMetadataCopies(t *testing.T) {
	base := New(nil, codeMessageNotFound)
	first := base.WithServerMetadata(map[string]any{"id": 1, "": "skip"})
	second := first.WithServerMetadata(map[string]any{"id": 2, "room": "a"})
	if base.ServerMetadata != nil {
		t.Fatalf("base metadata = %#v", base.ServerMetadata)
	}
	if first.ServerMetadata["id"] != 1 || len(first.ServerMetadata) != 1 {
		t.Fatalf("first metadata = %#v", first.ServerMetadata)
	}
	if _, ok := first.ServerMetadata[""]; ok {
		t.Fatal("empty key was stored")
	}
	if second.ServerMetadata["id"] != 2 || second.ServerMetadata["room"] != "a" {
		t.Fatalf("second metadata = %#v", second.ServerMetadata)
	}
}

func TestWithClientMetadataCopies(t *testing.T) {
	base := New(nil, codeMessageNotFound)
	first := base.WithClientMetadata(map[string]any{"username": "too short", "": "skip"})
	second := first.WithClientMetadata(map[string]any{"username": "required", "password": "required"})
	if base.ClientMetadata != nil {
		t.Fatalf("base client metadata = %#v", base.ClientMetadata)
	}
	if first.ClientMetadata["username"] != "too short" || len(first.ClientMetadata) != 1 {
		t.Fatalf("first client metadata = %#v", first.ClientMetadata)
	}
	if _, ok := first.ClientMetadata[""]; ok {
		t.Fatal("empty key was stored")
	}
	if second.ClientMetadata["username"] != "required" || second.ClientMetadata["password"] != "required" {
		t.Fatalf("second client metadata = %#v", second.ClientMetadata)
	}
}

func TestLookupAndFallback(t *testing.T) {
	def, ok := Lookup(codeAuthInvalidToken)
	if !ok || def.Message != "Invalid token" || def.HTTPStatus != 401 || def.Category != catAuth || def.CloseCode != 4401 {
		t.Fatalf("lookup = %+v ok=%v", def, ok)
	}
	if _, ok := Lookup(Key("missing.code")); ok {
		t.Fatal("unknown code was registered")
	}
	fb := Fallback()
	if fb.Key != InternalUnexpectedErrorKey || fb.Code != InternalUnexpectedErrorCode || fb.Message != "Registered fallback" || fb.HTTPStatus != 500 || !fb.ShouldAlert {
		t.Fatalf("fallback = %+v", fb)
	}
}

func TestUnknownCodeStillBuilds(t *testing.T) {
	err := New(nil, Key("no.such_code"))
	if err.Key != "no.such_code" || err.Message != "" || err.Code != 0 || err.Category != (Category{}) {
		t.Fatalf("error = %+v", err)
	}
}

func TestNewRegistryRejectsDuplicate(t *testing.T) {
	def := Def(19010, "test.duplicate", catNotFound, "Duplicate")
	if _, err := NewRegistry([]Definition{def, def}); err == nil {
		t.Fatal("duplicate code was accepted")
	}
}

func TestNewRegistryRejectsInvalidSocketPolicy(t *testing.T) {
	base := Def(19011, "test.socket", catNotFound, "Missing")
	withCode := base
	withCode.CloseCode = 4404
	if _, err := NewRegistry([]Definition{withCode}); err == nil {
		t.Fatal("close code without a close policy was accepted")
	}
	closing := base
	closing.Socket = CloseWithoutEvent
	if _, err := NewRegistry([]Definition{closing}); err == nil {
		t.Fatal("close policy without a private close code was accepted")
	}
	closing.CloseCode = 1000
	if _, err := NewRegistry([]Definition{closing}); err == nil {
		t.Fatal("protocol close code was accepted")
	}
}

func TestLookupIsConcurrent(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for n := 0; n < 100; n++ {
				if _, ok := Lookup(codeUserNotFound); !ok {
					t.Error("missing user.not_found")
					return
				}
				if len(Keys()) == 0 {
					t.Error("empty code list")
					return
				}
			}
		}()
	}
	wg.Wait()
}

func TestValidateRejectsDuplicatesAndInvalidDefinitions(t *testing.T) {
	valid := Def(19001, codeUserNotFound, catNotFound, "User not found")
	if err := Validate([]Definition{valid, valid}); err == nil {
		t.Fatal("duplicate code was accepted")
	}
	mismatch := valid
	mismatch.HTTPStatus = 200
	badLevel := valid
	badLevel.Key = "user.bad_level"
	badLevel.Code = 19020
	badLevel.LogLevel = "fatal"
	badRetry := valid
	badRetry.Key = "user.bad_retry"
	badRetry.Code = 19025
	badRetry.Retryable = true
	badSocket := valid
	badSocket.Key = "user.bad_socket"
	badSocket.Code = 19026
	badSocket.Socket = ""
	cases := []Definition{
		Def(19021, "Bad.Code", catNotFound, "User not found"),
		Def(19022, "single", catNotFound, "User not found"),
		Def(19023, codeUserNotFound, NewCategory("nope", 404, 4404, LogInfo), "User not found"),
		Def(19024, codeUserNotFound, catNotFound, ""),
		mismatch,
		badLevel,
		badRetry,
		badSocket,
		Def(9999, "test.low_code", catNotFound, "Low"),
		Def(20000, "test.high_code", catNotFound, "High"),
		Def(19051, "test.bad_status", NewCategory("LOW", 399, 4404, LogInfo), "Low"),
	}
	a := Def(19050, "test.one_code", catNotFound, "A")
	b := Def(19050, "test.other_code", catNotFound, "B")
	if err := Validate([]Definition{a, b}); err == nil {
		t.Fatal("duplicate numeric code was accepted")
	}
	for _, def := range cases {
		if err := Validate([]Definition{def}); err == nil {
			t.Fatalf("accepted invalid definition %+v", def)
		}
	}
}

func TestNilRegistryAndError(t *testing.T) {
	var reg *Registry
	if _, ok := reg.Lookup(codeUserNotFound); ok || reg.Keys() != nil {
		t.Fatal("nil registry returned data")
	}
	var err *Error
	if err.Error() != "" || err.Unwrap() != nil || err.Is(New(nil, codeUserNotFound)) || err.RetryAfter() != 0 {
		t.Fatal("nil error receiver")
	}
	if err.WithServerMetadata(map[string]any{"a": 1}) != nil || err.WithClientMetadata(map[string]any{"a": "b"}) != nil || err.WithRetryAfter(5) != nil {
		t.Fatal("nil error copy")
	}
	op := err.Operation()
	if op.RequestID != "" || op.HasUserID || op.HasConversationID || len(op.Frames) != 0 {
		t.Fatalf("nil operation = %+v", op)
	}
}

func TestWithRetryAfter(t *testing.T) {
	base := New(nil, codeUserNotFound)
	if got := base.WithRetryAfter(0); got != base {
		t.Fatal("zero wait changed the pointer")
	}
	if got := base.WithRetryAfter(-1); got != base {
		t.Fatal("negative wait changed the pointer")
	}
	next := base.WithRetryAfter(25)
	if next == base || next.RetryAfter() != 25 || base.RetryAfter() != 0 {
		t.Fatalf("retry = %d base = %d", next.RetryAfter(), base.RetryAfter())
	}
}

func TestContextIDsAreCopied(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	ctx = WithRequestID(ctx, "req")
	ctx = WithTraceID(ctx, "")
	ctx = WithUserID(ctx, 3)
	ctx = WithConversationID(ctx, 8)
	ctx = WithConnectionID(ctx, "c1")
	ctx = WithMethod(ctx, "GET")
	ctx = WithPath(ctx, "/v")
	err := New(ctx, codeUserNotFound)
	cancel()
	op := err.Operation()
	if op.RequestID != "req" || op.TraceID != "" || !op.HasUserID || op.UserID != 3 {
		t.Fatalf("op = %+v", op)
	}
	if !op.HasConversationID || op.ConversationID != 8 || op.ConnectionID != "c1" || op.Method != "GET" || op.Path != "/v" {
		t.Fatalf("op = %+v", op)
	}
	if _, ok := TraceID(WithTraceID(nil, "")); ok {
		t.Fatal("empty trace id was stored")
	}
	if id, ok := UserID(WithUserID(context.Background(), 0)); !ok || id != 0 {
		t.Fatalf("user id = %d ok=%v", id, ok)
	}
	if _, ok := Method(WithMethod(nil, "")); ok {
		t.Fatal("empty method was stored")
	}
	if _, ok := Path(WithPath(nil, "")); ok {
		t.Fatal("empty path was stored")
	}
	if _, ok := ConnectionID(WithConnectionID(nil, "")); ok {
		t.Fatal("empty connection id was stored")
	}
	if _, ok := ConversationID(nil); ok {
		t.Fatal("nil context returned a conversation id")
	}
}

func TestFramesOnlyWhenDebug(t *testing.T) {
	SetDebug(false)
	if len(New(nil, codeUserNotFound).Operation().Frames) != 0 {
		t.Fatal("frames while debug is off")
	}
	SetDebug(true)
	t.Cleanup(func() { SetDebug(false) })
	frames := New(nil, codeUserNotFound).Operation().Frames
	if len(frames) == 0 {
		t.Fatal("no frames")
	}
	for _, frame := range frames {
		if strings.Contains(frame, "/errcore.") || strings.Contains(frame, "/errcore/") {
			t.Fatalf("frame inside errcore: %s", frame)
		}
	}
}

func TestDefinitionBuilders(t *testing.T) {
	base := Def(19040, "test.builder", catNotFound, "Built")
	if base.Socket != sendEvent || base.RetrySend != SendNone || base.Retryable || base.HTTPStatus != 404 || base.LogLevel != LogInfo {
		t.Fatalf("base = %+v", base)
	}
	leveled := base.OverrideLogLevel(LogError)
	if leveled.LogLevel != LogError || base.LogLevel != LogInfo {
		t.Fatal("level override mutated the receiver or missed")
	}
	alerted := base.WithAlert()
	if !alerted.ShouldAlert || base.ShouldAlert {
		t.Fatal("alert flag")
	}
	cleared := base.SetRetryable(SendClientAndServer).RetryAfterMillis(-5)
	if !cleared.Retryable || cleared.RetrySend != SendClientAndServer || cleared.RetryAfter != 0 {
		t.Fatalf("cleared = %+v", cleared)
	}
	wait := base.SetRetryable(SendServerOnly).RetryAfterMillis(40)
	if wait.RetryAfter != 40 || !wait.Retryable || wait.RetrySend != SendServerOnly {
		t.Fatalf("wait = %+v", wait)
	}
	closed := base.CloseSocket(CloseWithEvent)
	if closed.Socket != CloseWithEvent || closed.CloseCode != 4404 {
		t.Fatalf("closed = %+v", closed)
	}
	kept := base.KeepOriginalStatus()
	if !kept.KeepsOriginalStatus() || base.KeepsOriginalStatus() {
		t.Fatal("keep original status mutated the receiver or missed")
	}
	mustPanic(t, func() { base.SetRetryable(RetrySend("nope")) })
	mustPanic(t, func() { base.CloseSocket(sendEvent) })
}

func TestSetDefaultRequiresReservedKeys(t *testing.T) {
	mustPanicText(t, "nil registry", func() { SetDefault(nil) })
	reg, err := NewRegistry([]Definition{
		Def(InternalUnexpectedErrorCode, InternalUnexpectedErrorKey, catInternal, "Registered fallback").WithAlert(),
	})
	if err != nil {
		t.Fatal(err)
	}
	mustPanicText(t, string(InternalPanicRecoveredKey)+" is not registered", func() { SetDefault(reg) })
}

func TestKeysAndDefinitions(t *testing.T) {
	keys := Keys()
	if len(keys) == 0 {
		t.Fatal("empty keys")
	}
	for i := 1; i < len(keys); i++ {
		if keys[i-1] >= keys[i] {
			t.Fatalf("keys not lexical: %v", keys)
		}
	}
	defs := Definitions()
	if len(defs) != len(keys) {
		t.Fatalf("definitions = %d keys = %d", len(defs), len(keys))
	}
	if defs[0].Key != keys[0] {
		t.Fatalf("definition key = %s want %s", defs[0].Key, keys[0])
	}
}

func TestMustRegisterCategories(t *testing.T) {
	mustPanic(t, func() { MustRegisterCategories() })
	mustPanic(t, func() { MustRegisterCategories(NewCategory("bad", 404, 4404, LogInfo)) })
	mustPanic(t, func() { MustRegisterCategories(NewCategory("NOT_FOUND", 200, 4404, LogInfo)) })
	mustPanic(t, func() { MustRegisterCategories(NewCategory("NOT_FOUND", 404, 4404, LogLevel("fatal"))) })
	mustPanic(t, func() { MustRegisterCategories(NewCategory("NOT_FOUND", 404, 1000, LogInfo)) })
	mustPanic(t, func() { MustRegisterCategories(catNotFound, catNotFound) })
	limited := catInternal.WithRateLimit()
	MustRegisterCategories(catNotFound, limited)
	if !RegisteredCategory(catNotFound) {
		t.Fatal("not found was not registered")
	}
	if RegisteredCategory(catInternal) {
		t.Fatal("rate-limit flag was ignored")
	}
	if !RegisteredCategory(limited) || !limited.HasRateLimit() {
		t.Fatal("rate limit category missing")
	}
	if catNotFound.Name() != "NOT_FOUND" || catNotFound.Status() != 404 || catNotFound.Level() != LogInfo || catNotFound.HasRateLimit() || catNotFound.HasInternalServerError() {
		t.Fatal("category accessors")
	}
	masked := catInternal.WithInternalServerError()
	MustRegisterCategories(catNotFound, masked)
	if RegisteredCategory(catInternal) || RegisteredCategory(limited) {
		t.Fatal("internal server error flag was ignored")
	}
	if !RegisteredCategory(masked) || !masked.HasInternalServerError() || masked.HasRateLimit() {
		t.Fatal("internal server error category missing")
	}
	if RegisteredCategory(NewCategory("OTHER", 404, 4404, LogInfo)) {
		t.Fatal("unregistered category matched")
	}
}

type sampleCatalog struct{}

func (sampleCatalog) Missing() Definition {
	return Def(19031, "sample.missing", catNotFound, "Missing")
}

func (sampleCatalog) Extra() string { return "nope" }

type emptyNamed struct{}

type dupCatalog struct{}

func (dupCatalog) One() Definition {
	return Def(19032, "dup.one", catNotFound, "One")
}

type oneCatalog struct{}

func (oneCatalog) One() Definition {
	return Def(19033, "one.missing", catNotFound, "One")
}

func TestMustLoadRejectsBadCatalogs(t *testing.T) {
	mustPanicText(t, "nil catalog", func() { MustLoad(nil) })
	mustPanicText(t, "has no name", func() { MustLoad(struct{}{}) })
	mustPanicText(t, "method Extra must be func() Definition", func() { MustLoad(sampleCatalog{}) })
	mustPanicText(t, "has no definitions", func() { MustLoad(emptyNamed{}) })
	mustPanicText(t, "duplicate catalog", func() { MustLoad(dupCatalog{}, dupCatalog{}) })
	mustPanicText(t, "not a struct", func() { MustLoad(1) })

	MustRegisterCategories(catInternal)
	mustPanicText(t, "category NOT_FOUND is not registered", func() { MustLoad(oneCatalog{}) })
	var nilPtr *oneCatalog
	mustPanicText(t, "nil catalog", func() { MustLoad(nilPtr) })
}

func mustPanic(t *testing.T, fn func()) {
	t.Helper()
	mustPanicText(t, "", fn)
}

func mustPanicText(t *testing.T, substr string, fn func()) {
	t.Helper()
	defer func() {
		value := recover()
		if value == nil {
			t.Fatal("expected panic")
		}
		if substr != "" && !strings.Contains(fmt.Sprint(value), substr) {
			t.Fatalf("panic = %v", value)
		}
	}()
	fn()
}

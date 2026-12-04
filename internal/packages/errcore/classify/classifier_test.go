package classify

import (
	"bytes"
	"context"
	stderrors "errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/a-bazrkar/love-backend-go/internal/errs"
	"github.com/a-bazrkar/love-backend-go/internal/packages/errcore"
	"github.com/a-bazrkar/love-backend-go/internal/packages/logger"
)

func TestMain(m *testing.M) {
	errcore.MustRegisterCategories(errs.Categories()...)
	errcore.MustLoad(errs.Catalogs()...)
	os.Exit(m.Run())
}

func TestClassifyKnownAndWrapped(t *testing.T) {
	err := errcore.New(nil, errs.UserNotFoundKey)
	class := Classify(err)
	if class.Key != errs.UserNotFoundKey || class.Category != errs.NotFoundCategory {
		t.Fatalf("class = %+v", class)
	}
	if class.Message != "User not found" || class.HTTPStatus != 404 || class.LogLevel != errcore.LogInfo {
		t.Fatalf("class = %+v", class)
	}
	if !class.ShouldLog || class.ShouldAlert || class.Retryable {
		t.Fatalf("flags = %+v", class)
	}

	cause := stderrors.New(`sql: SELECT password FROM users WHERE token = "secret"`)
	wrapped := fmt.Errorf("repo: %w", errcore.Wrap(nil, errs.DatabaseQueryFailedKey, cause))
	class = Classify(wrapped)
	if class.Key != errs.DatabaseQueryFailedKey || class.HTTPStatus != 500 || class.LogLevel != errcore.LogError {
		t.Fatalf("class = %+v", class)
	}
	if class.Message != "A database operation failed" {
		t.Fatalf("message = %q", class.Message)
	}
	if strings.Contains(class.Message, "SELECT") || strings.Contains(class.Message, "password") {
		t.Fatalf("public message leaked internals: %q", class.Message)
	}
	if !stderrors.Is(class.Cause, cause) {
		t.Fatal("original cause was dropped")
	}
}

func TestClassifyUnknownAndNil(t *testing.T) {
	if class := Classify(nil); class.ShouldLog || class.Key != "" || class.Message != "" || class.HTTPStatus != 0 {
		t.Fatalf("nil class = %+v", class)
	}

	secret := stderrors.New("dial tcp password=hunter2")
	class := Classify(secret)
	if class.Key != errcore.InternalUnexpectedErrorKey || class.Category != errs.InternalCategory {
		t.Fatalf("class = %+v", class)
	}
	if class.Message != "An unexpected error occurred" || class.HTTPStatus != 500 || class.LogLevel != errcore.LogError {
		t.Fatalf("class = %+v", class)
	}
	if !class.ShouldLog || !class.ShouldAlert {
		t.Fatalf("flags = %+v", class)
	}
	if strings.Contains(class.Message, "hunter2") || class.Message == secret.Error() {
		t.Fatalf("public message = %q", class.Message)
	}

	unregistered := errcore.New(nil, "no.such_code")
	class = Classify(unregistered)
	if class.Key != errcore.InternalUnexpectedErrorKey || class.Message != "An unexpected error occurred" {
		t.Fatalf("class = %+v", class)
	}
	if class.Metadata["unregistered_code"] != "no.such_code" {
		t.Fatalf("metadata = %#v", class.Metadata)
	}
}

func TestClassifyLevels(t *testing.T) {
	cases := []struct {
		code  errcore.Key
		level errcore.LogLevel
	}{
		{errs.ValidationInvalidInputKey, errcore.LogInfo},
		{errs.UserNotFoundKey, errcore.LogInfo},
		{errs.UserInvalidCredentialsKey, errcore.LogWarn},
		{errs.AuthUnauthorizedKey, errcore.LogWarn},
		{errs.RateLimitExceededKey, errcore.LogWarn},
		{errs.DatabaseConnectionFailedKey, errcore.LogError},
		{errs.ExternalServiceUnavailableKey, errcore.LogError},
		{errcore.InternalUnexpectedErrorKey, errcore.LogError},
		{errcore.InternalPanicRecoveredKey, errcore.LogError},
	}
	for _, tc := range cases {
		class := Classify(errcore.New(nil, tc.code))
		if class.LogLevel != tc.level {
			t.Fatalf("%s level = %s, want %s", tc.code, class.LogLevel, tc.level)
		}
	}
	conn := Classify(errcore.New(nil, errs.DatabaseConnectionFailedKey))
	if !conn.ShouldAlert || !conn.Retryable {
		t.Fatalf("connection flags = %+v", conn)
	}
	rate := Classify(errcore.New(nil, errs.RateLimitExceededKey))
	if !rate.Retryable || rate.ShouldAlert || rate.HTTPStatus != 429 {
		t.Fatalf("rate = %+v", rate)
	}

	credentials := Classify(errcore.New(nil, errs.UserInvalidCredentialsKey))
	if credentials.Socket != errcore.CloseWithoutEvent || credentials.CloseCode != errcore.WSCloseCode(401) {
		t.Fatalf("credentials socket = %q code=%d", credentials.Socket, credentials.CloseCode)
	}
	forbidden := Classify(errcore.New(nil, errs.AuthForbiddenKey))
	if forbidden.Socket == errcore.CloseWithoutEvent || forbidden.Socket == errcore.CloseWithEvent || forbidden.CloseCode != 0 {
		t.Fatalf("forbidden socket = %q code=%d", forbidden.Socket, forbidden.CloseCode)
	}
}

func TestLogRedactsMetadataAndKeepsContext(t *testing.T) {
	var buf bytes.Buffer
	log := logger.Writer(&buf)
	err := errcore.New(nil, errs.AuthInvalidTokenKey).WithMetadata(map[string]any{
		"password": "s3cret",
		"token":    "raw-token",
		"user_id":  "do-not-promote",
	})
	plain := Classify(err)
	if plain.Metadata["password"] != "s3cret" || plain.Metadata["token"] != "raw-token" {
		t.Fatalf("metadata = %#v", plain.Metadata)
	}

	Redact("password", "token")
	t.Cleanup(func() { Redact() })

	class := Classify(err)
	if class.Metadata["password"] != "[redacted]" || class.Metadata["token"] != "[redacted]" {
		t.Fatalf("metadata = %#v", class.Metadata)
	}
	if class.Metadata["user_id"] != "do-not-promote" {
		t.Fatalf("safe metadata = %#v", class.Metadata)
	}

	ctx := errcore.WithRequestID(context.Background(), "req-1")
	ctx = errcore.WithTraceID(ctx, "trace-1")
	ctx = errcore.WithUserID(ctx, 42)
	ctx = errcore.WithConversationID(ctx, 7)
	ctx = errcore.WithConnectionID(ctx, "conn-1")
	Log(log, class, ctx, Scope{Transport: "http", Component: "auth"})

	line := buf.String()
	for _, part := range []string{
		`"error_code":10024`,
		`"error_key":"auth.invalid_token"`,
		`"error_category":"AUTHENTICATION"`,
		`"request_id":"req-1"`,
		`"trace_id":"trace-1"`,
		`"user_id":42`,
		`"conversation_id":7`,
		`"connection_id":"conn-1"`,
		`"transport":"http"`,
		`"component":"auth"`,
		`[redacted]`,
	} {
		if !strings.Contains(line, part) {
			t.Fatalf("log %q missing %s", line, part)
		}
	}
	if strings.Contains(line, "s3cret") || strings.Contains(line, "raw-token") {
		t.Fatalf("log leaked secrets: %s", line)
	}

	key := class.MetricKey("http")
	if key != (MetricKey{Code: "auth.invalid_token", Category: "AUTHENTICATION", Transport: "http"}) {
		t.Fatalf("metric key = %+v", key)
	}
}

func TestLogKeepsSnapshotWithoutLiveContext(t *testing.T) {
	ctx := errcore.WithRequestID(context.Background(), "req-snap")
	err := errcore.New(ctx, errs.UserNotFoundKey)
	var buf bytes.Buffer
	Log(logger.Writer(&buf), Classify(err), context.Background(), Scope{Transport: "http", Component: "http"})
	if !strings.Contains(buf.String(), "req-snap") {
		t.Fatalf("log dropped snapshot: %s", buf.String())
	}
}

func TestLogFillsMissingIDFromLiveContext(t *testing.T) {
	built := errcore.WithRequestID(context.Background(), "req-snap")
	err := errcore.New(built, errs.UserNotFoundKey)
	live := errcore.WithUserID(context.Background(), 9)
	var buf bytes.Buffer
	Log(logger.Writer(&buf), Classify(err), live, Scope{Transport: "http", Component: "http"})
	line := buf.String()
	if !strings.Contains(line, "req-snap") || !strings.Contains(line, `"user_id":9`) {
		t.Fatalf("log = %s", line)
	}
}

func TestLogSkipsNilClassification(t *testing.T) {
	var buf bytes.Buffer
	Log(logger.Writer(&buf), Classify(nil), context.Background(), Scope{Transport: "http", Component: "http"})
	if buf.Len() != 0 {
		t.Fatalf("logged nil error: %s", buf.String())
	}
}

func TestLogUsesRedactorOutput(t *testing.T) {
	SetMetadataRedactor(func(map[string]any) map[string]any {
		return map[string]any{"note": "visible", "password": "[gone]"}
	})
	t.Cleanup(func() { SetMetadataRedactor(nil) })

	err := errcore.New(nil, errs.UserNotFoundKey).WithMetadata(map[string]any{
		"password": "nested-secret",
		"note":     "visible",
	})
	class := Classify(err)
	if class.Metadata["password"] != "[gone]" || class.Metadata["note"] != "visible" {
		t.Fatalf("metadata = %#v", class.Metadata)
	}

	var buf bytes.Buffer
	Log(logger.Writer(&buf), class, context.Background(), Scope{Transport: "http", Component: "http"})
	line := buf.String()
	if strings.Contains(line, "nested-secret") {
		t.Fatalf("log leaked secret: %s", line)
	}
	if !strings.Contains(line, "visible") || !strings.Contains(line, "[gone]") {
		t.Fatalf("log = %s", line)
	}
}

func TestClassifyRetryAfter(t *testing.T) {
	t.Cleanup(func() { errcore.MustLoad(errs.Catalogs()...) })
	reg, err := errcore.NewRegistry([]errcore.Definition{
		errcore.Def(errcore.InternalUnexpectedErrorCode, errcore.InternalUnexpectedErrorKey, errs.InternalCategory, "An unexpected error occurred").WithAlert(),
		errcore.Def(errcore.InternalPanicRecoveredCode, errcore.InternalPanicRecoveredKey, errs.InternalCategory, "An unexpected error occurred").WithAlert(),
		errcore.Def(19001, "test.fixed_retry", errs.RateLimitCategory, "Wait").SetRetryable(errcore.SendClientAndServer).RetryAfterMillis(1500),
		errcore.Def(19002, "test.limit_retry", errs.RateLimitCategory, "Wait").SetRetryable(errcore.SendClientAndServer),
		errcore.Def(19003, "test.no_retry", errs.NotFoundCategory, "Missing"),
		errcore.Def(19004, "test.server_retry", errs.ExternalCategory, "Down").SetRetryable(errcore.SendServerOnly).RetryAfterMillis(250),
	})
	if err != nil {
		t.Fatal(err)
	}
	errcore.SetDefault(reg)

	fixed := Classify(errcore.New(nil, "test.fixed_retry").WithRetryAfter(10))
	if fixed.RetryAfterMs != 1500 || fixed.RetrySend != errcore.SendClientAndServer {
		t.Fatalf("fixed = %+v", fixed)
	}
	limited := Classify(errcore.New(nil, "test.limit_retry").WithRetryAfter(800))
	if limited.RetryAfterMs != 800 {
		t.Fatalf("limited = %+v", limited)
	}
	none := Classify(errcore.New(nil, "test.no_retry").WithRetryAfter(800))
	if none.RetryAfterMs != 0 || none.Retryable {
		t.Fatalf("none = %+v", none)
	}
	server := Classify(errcore.New(nil, "test.server_retry"))
	if server.RetryAfterMs != 250 || server.RetrySend != errcore.SendServerOnly {
		t.Fatalf("server = %+v", server)
	}

	var buf bytes.Buffer
	Log(logger.Writer(&buf), server, context.Background(), Scope{Transport: "http", Component: "http"})
	if !strings.Contains(buf.String(), `"retryable":true`) || !strings.Contains(buf.String(), `"retry_after_ms":250`) {
		t.Fatalf("log = %s", buf.String())
	}
	buf.Reset()
	Log(logger.Writer(&buf), none, context.Background(), Scope{Transport: "http", Component: "http"})
	if strings.Contains(buf.String(), "retryable") || strings.Contains(buf.String(), "retry_after_ms") {
		t.Fatalf("log = %s", buf.String())
	}
}

func TestLogScopeOverridesMethod(t *testing.T) {
	ctx := errcore.WithMethod(context.Background(), "GET")
	ctx = errcore.WithPath(ctx, "/old")
	err := errcore.New(ctx, errs.UserNotFoundKey)
	var buf bytes.Buffer
	Log(logger.Writer(&buf), Classify(err), context.Background(), Scope{
		Transport: "http",
		Component: "http",
		Method:    "POST",
		Path:      "/new",
	})
	line := buf.String()
	if !strings.Contains(line, `"method":"POST"`) || !strings.Contains(line, `"path":"/new"`) {
		t.Fatalf("log = %s", line)
	}
	if strings.Contains(line, "GET") || strings.Contains(line, "/old") {
		t.Fatalf("log kept the operation route: %s", line)
	}
	if strings.Contains(line, `"component"`) {
		t.Fatalf("component duplicated transport: %s", line)
	}
}

func TestRedactEmptyClears(t *testing.T) {
	Redact("password")
	t.Cleanup(func() { SetMetadataRedactor(nil) })
	Redact()
	err := errcore.New(nil, errs.UserNotFoundKey).WithMetadata(map[string]any{"password": "s3cret"})
	class := Classify(err)
	if class.Metadata["password"] != "s3cret" {
		t.Fatalf("metadata = %#v", class.Metadata)
	}
	Redact("", "")
	class = Classify(err)
	if class.Metadata["password"] != "s3cret" {
		t.Fatalf("empty keys installed a redactor: %#v", class.Metadata)
	}
}

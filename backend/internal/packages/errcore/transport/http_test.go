//nolint:all // test file
package transport

import (
	"bytes"
	"encoding/json"
	stderrors "errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore/classify"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/gin-gonic/gin"
)

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	errcore.MustRegisterCategories(errs.Categories()...)
	errcore.MustLoad(errs.Catalogs()...)
	os.Exit(m.Run())
}

func TestInternalCategoryIsMaskedForClient(t *testing.T) {
	err := errcore.New(nil, errs.InternalPanicRecoveredKey)
	class := classify.Classify(err)
	if class.Key != errs.InternalPanicRecoveredKey || class.Code != errcore.InternalPanicRecoveredCode || class.Category != errs.InternalCategory {
		t.Fatalf("class = %+v", class)
	}
	if !class.ShouldAlert {
		t.Fatal("panic log alert was cleared")
	}

	public := Public(class)
	if public.Code != int(errcore.InternalUnexpectedErrorCode) || public.Key != string(errcore.InternalUnexpectedErrorKey) || public.Message != "An unexpected error occurred" {
		t.Fatalf("public = %+v", public)
	}
	if public.Retryable || public.RetryAfterMs != 0 {
		t.Fatalf("public retry = %+v", public)
	}

	var buf bytes.Buffer
	w, c := newContext()
	AbortWithError(c, logger.Writer(&buf), err)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", w.Code)
	}
	body := decodeBody(t, w.Body.Bytes())
	if body.Error.Code != int(errcore.InternalUnexpectedErrorCode) || body.Error.Key != "internal.unexpected_error" || body.Error.Message != "An unexpected error occurred" {
		t.Fatalf("body = %+v", body)
	}
	logLine := buf.String()
	if !strings.Contains(logLine, `"error_key":"internal.panic_recovered"`) || !strings.Contains(logLine, `"error_code":10162`) {
		t.Fatalf("log = %s", logLine)
	}

	w, c = newContext()
	AbortWithError(c, logger.Nop(), errcore.New(nil, errs.UserNotFoundKey))
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d", w.Code)
	}
	body = decodeBody(t, w.Body.Bytes())
	if body.Error.Key != "user.not_found" || body.Error.Message != "User not found" {
		t.Fatalf("body = %+v", body)
	}
}

func TestMaskKeepsRateLimitAndDefinitionAlert(t *testing.T) {
	t.Cleanup(func() {
		errcore.MustRegisterCategories(errs.Categories()...)
		errcore.MustLoad(errs.Catalogs()...)
	})
	both := errcore.NewCategory("BOTH", 429, 4429, errcore.LogError).WithInternalServerError().WithRateLimit()
	errcore.MustRegisterCategories(append(errs.Categories(), both)...)
	reg, err := errcore.NewRegistry([]errcore.Definition{
		errcore.Def(errcore.InternalUnexpectedErrorCode, errcore.InternalUnexpectedErrorKey, errs.InternalCategory, "An unexpected error occurred").WithAlert(),
		errcore.Def(errcore.InternalPanicRecoveredCode, errcore.InternalPanicRecoveredKey, errs.InternalCategory, "An unexpected error occurred").WithAlert(),
		errcore.Def(19011, "test.masked_quiet", both, "Quiet failure").OverrideLogLevel(errcore.LogWarn).SetRetryable(errcore.SendClientAndServer),
		errcore.Def(19012, "test.masked_loud", both, "Loud failure").OverrideLogLevel(errcore.LogInfo).WithAlert(),
		errcore.Def(19013, "test.masked_status", both, "Kept status").KeepOriginalStatus().CloseSocket(errcore.CloseWithEvent),
		errcore.Def(19014, "test.masked_close", both, "Masked close").CloseSocket(errcore.CloseWithEvent),
	})
	if err != nil {
		t.Fatal(err)
	}
	errcore.SetDefault(reg)

	quiet := classify.Classify(errcore.New(nil, "test.masked_quiet").WithRetryAfter(900))
	if quiet.Key != "test.masked_quiet" || quiet.LogLevel != errcore.LogWarn || quiet.ShouldAlert || quiet.RetryAfterMs != 900 {
		t.Fatalf("quiet class = %+v", quiet)
	}
	public := Public(quiet)
	if public.Key != string(errcore.InternalUnexpectedErrorKey) || public.Code != int(errcore.InternalUnexpectedErrorCode) || public.Message != "An unexpected error occurred" {
		t.Fatalf("public = %+v", public)
	}
	if !public.Retryable || public.RetryAfterMs != 900 {
		t.Fatalf("public dropped rate limit = %+v", public)
	}

	var buf bytes.Buffer
	w, c := newContext()
	AbortWithError(c, logger.Writer(&buf), errcore.New(nil, "test.masked_quiet").WithRetryAfter(900))
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", w.Code)
	}
	body := decodeBody(t, w.Body.Bytes())
	if body.Error.Key != "internal.unexpected_error" || !body.Error.Retryable || body.Error.RetryAfterMs != 900 {
		t.Fatalf("body = %+v", body)
	}
	logLine := buf.String()
	if !strings.Contains(logLine, `"error_key":"test.masked_quiet"`) || !strings.Contains(logLine, `"level":"warn"`) || !strings.Contains(logLine, `"alert":false`) || !strings.Contains(logLine, `"retry_after_ms":900`) {
		t.Fatalf("log = %s", logLine)
	}

	loud := classify.Classify(errcore.New(nil, "test.masked_loud"))
	if loud.LogLevel != errcore.LogInfo || !loud.ShouldAlert || loud.Retryable {
		t.Fatalf("loud class = %+v", loud)
	}
	buf.Reset()
	w, c = newContext()
	AbortWithError(c, logger.Writer(&buf), errcore.New(nil, "test.masked_loud"))
	logLine = buf.String()
	if !strings.Contains(logLine, `"error_key":"test.masked_loud"`) || !strings.Contains(logLine, `"level":"info"`) || !strings.Contains(logLine, `"alert":true`) || strings.Contains(logLine, "retryable") {
		t.Fatalf("log = %s", logLine)
	}
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", w.Code)
	}

	kept := classify.Classify(errcore.New(nil, "test.masked_status"))
	if kept.HTTPStatus != 429 || kept.CloseCode != 4429 || !kept.KeepOriginalStatus {
		t.Fatalf("kept class = %+v", kept)
	}
	w, c = newContext()
	AbortWithError(c, logger.Nop(), errcore.New(nil, "test.masked_status"))
	if w.Code != 429 {
		t.Fatalf("kept status = %d", w.Code)
	}
	body = decodeBody(t, w.Body.Bytes())
	if body.Error.Key != "internal.unexpected_error" {
		t.Fatalf("kept body = %+v", body)
	}
	decision, ok := CloseDecision(kept)
	if !ok || decision.Code != 4429 {
		t.Fatalf("kept close = %+v ok=%v", decision, ok)
	}

	maskedClose := classify.Classify(errcore.New(nil, "test.masked_close"))
	w, c = newContext()
	AbortWithError(c, logger.Nop(), errcore.New(nil, "test.masked_close"))
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("masked close status = %d", w.Code)
	}
	decision, ok = CloseDecision(maskedClose)
	if !ok || decision.Code != 4500 || maskedClose.Socket != errcore.CloseWithEvent {
		t.Fatalf("masked close = %+v socket=%s ok=%v", decision, maskedClose.Socket, ok)
	}
}

func TestAbortWritesPublicJSON(t *testing.T) {
	w, c := newContext()
	AbortWithError(c, logger.Nop(), errcore.New(nil, errs.UserNotFoundKey))

	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d", w.Code)
	}
	if !strings.Contains(w.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("content type = %q", w.Header().Get("Content-Type"))
	}
	body := decodeBody(t, w.Body.Bytes())
	if body.Error.Key != "user.not_found" || body.Error.Message != "User not found" {
		t.Fatalf("body = %+v", body)
	}
	if !c.IsAborted() {
		t.Fatal("context was not aborted")
	}
}

func TestAbortHidesUnknownError(t *testing.T) {
	w, c := newContext()
	AbortWithError(c, logger.Nop(), stderrors.New("sql: password=hunter2 host=/var/lib/db"))

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", w.Code)
	}
	raw := w.Body.String()
	if strings.Contains(raw, "hunter2") || strings.Contains(raw, "/var/lib") || strings.Contains(raw, "sql:") {
		t.Fatalf("body leaked internals: %s", raw)
	}
	body := decodeBody(t, w.Body.Bytes())
	if body.Error.Key != "internal.unexpected_error" || body.Error.Message != "An unexpected error occurred" {
		t.Fatalf("body = %+v", body)
	}
	assertOnlyPublicKeys(t, w.Body.Bytes())
}

func TestAbortDatabaseErrorUsesRegistryMessage(t *testing.T) {
	w, c := newContext()
	err := errcore.Wrap(nil, errs.InternalUnexpectedErrorKey, stderrors.New("UNIQUE constraint failed: users.email"))
	AbortWithError(c, logger.Nop(), err)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", w.Code)
	}
	raw := w.Body.String()
	if strings.Contains(raw, "UNIQUE") || strings.Contains(raw, "users.email") {
		t.Fatalf("body leaked internals: %s", raw)
	}
	body := decodeBody(t, w.Body.Bytes())
	if body.Error.Key != "internal.unexpected_error" || body.Error.Message != "An unexpected error occurred" {
		t.Fatalf("body = %+v", body)
	}
}

func TestAbortDoesNotWriteTwice(t *testing.T) {
	w, c := newContext()
	AbortWithError(c, logger.Nop(), errcore.New(nil, errs.UserNotFoundKey))
	AbortWithError(c, logger.Nop(), errcore.New(nil, errs.UserAlreadyExistsKey))

	body := decodeBody(t, w.Body.Bytes())
	if body.Error.Key != "user.not_found" {
		t.Fatalf("body = %+v", body)
	}
	if strings.Count(w.Body.String(), `"code"`) != 1 {
		t.Fatalf("body written more than once: %s", w.Body.String())
	}
}

func TestWriteHTTPErrorLeavesWrittenResponse(t *testing.T) {
	w, c := newContext()
	c.String(http.StatusOK, "partial")
	WriteHTTPError(c, classify.Classify(errcore.New(nil, errs.UserNotFoundKey)))

	if w.Code != http.StatusOK || w.Body.String() != "partial" {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
}

func TestAbortWithErrorStopsHandlers(t *testing.T) {
	r := gin.New()
	nextCalled := false
	r.GET("/", func(c *gin.Context) {
		AbortWithError(c, logger.Nop(), errcore.New(nil, errs.UserNotFoundKey))
	}, func(c *gin.Context) {
		nextCalled = true
		c.Status(http.StatusOK)
	})

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if nextCalled {
		t.Fatal("handler after AbortWithError ran")
	}
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d", w.Code)
	}
}

func TestDebugStackIsOmittedUnlessEnabled(t *testing.T) {
	errcore.SetDebug(false)
	w, c := newContext()
	cause := stderrors.New("UNIQUE constraint failed: users.email")
	AbortWithError(c, logger.Nop(), errcore.Wrap(nil, errs.InternalUnexpectedErrorKey, cause))
	if strings.Contains(w.Body.String(), `"stack"`) || strings.Contains(w.Body.String(), "UNIQUE") {
		t.Fatalf("body = %s", w.Body.String())
	}

	errcore.SetDebug(true)
	t.Cleanup(func() { errcore.SetDebug(false) })
	w, c = newContext()
	AbortWithError(c, logger.Nop(), errcore.Wrap(nil, errs.InternalUnexpectedErrorKey, cause))
	raw := w.Body.String()
	if !strings.Contains(raw, `"stack"`) || !strings.Contains(raw, `"key":"internal.unexpected_error"`) {
		t.Fatalf("body = %s", raw)
	}
	if strings.Contains(raw, "UNIQUE") || strings.Contains(raw, "users.email") {
		t.Fatalf("body leaked cause: %s", raw)
	}
}

func TestAbortWithErrorOmitsServerMetadata(t *testing.T) {
	w, c := newContext()
	err := errcore.New(nil, errs.UserNotFoundKey).WithServerMetadata(map[string]any{
		"password": "s3cret",
		"items":    []any{map[string]any{"token": "raw-token"}},
	})
	AbortWithError(c, logger.Nop(), err)

	raw := w.Body.String()
	if strings.Contains(raw, "s3cret") || strings.Contains(raw, "raw-token") || strings.Contains(raw, "password") || strings.Contains(raw, "metadata") {
		t.Fatalf("body leaked server metadata: %s", raw)
	}
	assertOnlyPublicKeys(t, w.Body.Bytes())
}

func TestAbortWithErrorIncludesClientMetadata(t *testing.T) {
	w, c := newContext()
	err := errcore.New(nil, errs.ValidationInvalidInputKey).WithClientMetadata(map[string]any{
		"username": "failed on the 'min' tag",
		"password": "failed on the 'required' tag",
	})
	AbortWithError(c, logger.Nop(), err)

	body := decodeBody(t, w.Body.Bytes())
	if body.Error.Metadata["username"] != "failed on the 'min' tag" || body.Error.Metadata["password"] != "failed on the 'required' tag" {
		t.Fatalf("metadata = %#v", body.Error.Metadata)
	}
	assertOnlyPublicKeys(t, w.Body.Bytes())
}

func newContext() (*httptest.ResponseRecorder, *gin.Context) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	return w, c
}

func decodeBody(t *testing.T, raw []byte) HTTPBody {
	t.Helper()
	var body HTTPBody
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatalf("decode %s: %v", raw, err)
	}
	return body
}

func TestAbortLogsOnce(t *testing.T) {
	var buf bytes.Buffer
	log := logger.Writer(&buf)
	w, c := newContext()
	AbortWithError(c, log, errcore.New(nil, errs.UserNotFoundKey))
	AbortWithError(c, log, errcore.New(nil, errs.UserAlreadyExistsKey))
	if strings.Count(buf.String(), `"error_key"`) != 1 {
		t.Fatalf("log = %s", buf.String())
	}
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d", w.Code)
	}
	AbortWithError(nil, log, errcore.New(nil, errs.UserNotFoundKey))
	AbortWithError(c, nil, errcore.New(nil, errs.UserAlreadyExistsKey))
	if strings.Count(buf.String(), `"error_key"`) != 1 {
		t.Fatalf("nil logger wrote a second line: %s", buf.String())
	}
}

func TestClientRetryFieldsFollowPolicy(t *testing.T) {
	w, c := newContext()
	err := errcore.New(nil, errs.RateLimitExceededKey).WithRetryAfter(1500)
	AbortWithError(c, logger.Nop(), err)
	body := decodeBody(t, w.Body.Bytes())
	if !body.Error.Retryable || body.Error.RetryAfterMs != 1500 {
		t.Fatalf("body = %+v", body)
	}

	w, c = newContext()
	var buf bytes.Buffer
	AbortWithError(c, logger.Writer(&buf), errcore.New(nil, errs.ExternalServiceUnavailableKey))
	raw := w.Body.String()
	if strings.Contains(raw, "retryable") || strings.Contains(raw, "retry_after_ms") {
		t.Fatalf("server-only retry leaked: %s", raw)
	}
	if !strings.Contains(buf.String(), `"retryable":true`) {
		t.Fatalf("log = %s", buf.String())
	}
	if strings.Contains(buf.String(), "retry_after_ms") {
		t.Fatalf("log invented a wait: %s", buf.String())
	}
}

func TestPublicFillsEmptyClassification(t *testing.T) {
	errcore.SetDebug(false)
	out := Public(classify.Classification{})
	fb := errcore.Fallback()
	if out.Code != int(fb.Code) || out.Key != string(fb.Key) || out.Message != fb.Message || len(out.Stack) != 0 {
		t.Fatalf("public = %+v", out)
	}
	if out.Retryable || out.RetryAfterMs != 0 {
		t.Fatalf("public retry = %+v", out)
	}
}

func assertOnlyPublicKeys(t *testing.T, raw []byte) {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatal(err)
	}
	if len(body) != 1 {
		t.Fatalf("top-level keys = %#v", body)
	}
	errObj, ok := body["error"].(map[string]any)
	if !ok {
		t.Fatalf("error object = %#v", body["error"])
	}
	allowed := map[string]struct{}{
		"code": {}, "key": {}, "message": {}, "metadata": {},
		"stack": {}, "retryable": {}, "retry_after_ms": {},
	}
	for k := range errObj {
		if _, ok := allowed[k]; !ok {
			t.Fatalf("unexpected public key %q in %#v", k, errObj)
		}
	}
	if _, ok := errObj["code"]; !ok {
		t.Fatal("missing code")
	}
	if _, ok := errObj["key"]; !ok {
		t.Fatal("missing key")
	}
	if _, ok := errObj["message"]; !ok {
		t.Fatal("missing message")
	}
}

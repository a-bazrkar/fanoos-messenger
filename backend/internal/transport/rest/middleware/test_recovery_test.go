//nolint:all // test file
package middleware

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/hashid"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/gin-gonic/gin"
)

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	if err := hashid.Init(hashid.Config{
		Salt:      "auth-mw-test-salt",
		MinLength: 10,
		Alphabet:  "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890",
	}); err != nil {
		panic(err)
	}
	errcore.MustRegisterCategories(errs.Categories()...)
	errcore.MustLoad(errs.Catalogs()...)
	os.Exit(m.Run())
}

func TestRecoveryPanicReturnsGenericError(t *testing.T) {
	var buf strings.Builder
	log := logger.Writer(&buf)
	r := gin.New()
	r.Use(Recovery(log))
	r.GET("/boom", func(c *gin.Context) {
		ctx := errcore.WithRequestID(c.Request.Context(), "req-panic")
		c.Request = c.Request.WithContext(ctx)
		panic("panic-token-secret")
	})

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/boom", nil))
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", w.Code)
	}
	if strings.Contains(w.Body.String(), "panic-token-secret") || strings.Contains(w.Body.String(), "goroutine") {
		t.Fatalf("body leaked panic: %s", w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"key":"internal.unexpected_error"`) {
		t.Fatalf("body = %s", w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "An unexpected error occurred") {
		t.Fatalf("body = %s", w.Body.String())
	}
	line := buf.String()
	for _, part := range []string{"panic-token-secret", `"stack"`, "req-panic", `"method":"GET"`, `"path":"/boom"`} {
		if !strings.Contains(line, part) {
			t.Fatalf("log %q missing %s", line, part)
		}
	}
	if strings.Contains(line, "[Recovery]") {
		t.Fatalf("gin recovery logger duplicated the panic: %s", line)
	}
	if strings.Count(line, `"error_key":"internal.panic_recovered"`) != 1 {
		t.Fatalf("panic logged more than once: %s", line)
	}
}

func TestRecoveryPanicIncludesStackWhenDebug(t *testing.T) {
	errcore.SetDebug(true)
	t.Cleanup(func() { errcore.SetDebug(false) })
	r := gin.New()
	r.Use(Recovery(logger.Nop()))
	r.GET("/boom", func(c *gin.Context) {
		panic("panic-token-secret")
	})

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/boom", nil))
	raw := w.Body.String()
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d body=%s", w.Code, raw)
	}
	if !strings.Contains(raw, `"key":"internal.unexpected_error"`) || !strings.Contains(raw, `"stack"`) {
		t.Fatalf("body = %s", raw)
	}
	if strings.Contains(raw, "panic-token-secret") {
		t.Fatalf("body leaked panic value: %s", raw)
	}
}

func TestRecoveryPanicKeepsWrittenBody(t *testing.T) {
	r := gin.New()
	r.Use(Recovery(logger.Nop()))
	r.GET("/", func(c *gin.Context) {
		c.String(http.StatusOK, "partial")
		panic("panic-after-write")
	})

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if w.Code != http.StatusOK || w.Body.String() != "partial" {
		t.Fatalf("status=%d body=%q", w.Code, w.Body.String())
	}
	if strings.Contains(w.Body.String(), "panic-after-write") {
		t.Fatal(w.Body.String())
	}
}

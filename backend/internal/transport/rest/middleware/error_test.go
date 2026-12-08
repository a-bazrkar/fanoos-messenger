//nolint:all // test file
package middleware

import (
	stderrors "errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore/transport"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/gin-gonic/gin"
)

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	errcore.MustRegisterCategories(errs.Categories()...)
	errcore.MustLoad(errs.Catalogs()...)
	os.Exit(m.Run())
}

func TestErrorsWritesLeftoverErrorOnce(t *testing.T) {
	r := gin.New()
	r.Use(Errors(logger.Nop()))
	r.GET("/", func(c *gin.Context) {
		_ = c.Error(errcore.New(nil, errs.MessageNotFoundKey))
	})

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), `"key":"message.not_found"`) || !strings.Contains(w.Body.String(), "Message not found") {
		t.Fatalf("body = %s", w.Body.String())
	}
	if strings.Contains(w.Body.String(), `"stack"`) {
		t.Fatalf("debug stack leaked: %s", w.Body.String())
	}
}

func TestErrorsSkipsHandledAbort(t *testing.T) {
	var buf strings.Builder
	log := logger.Writer(&buf)
	r := gin.New()
	r.Use(Errors(log))
	r.GET("/", func(c *gin.Context) {
		ctx := errcore.WithRequestID(c.Request.Context(), "req-7")
		c.Request = c.Request.WithContext(ctx)
		transport.AbortWithError(c, log, errcore.New(nil, errs.UserNotFoundKey))
		_ = c.Error(stderrors.New("second internal failure"))
	})

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if !strings.Contains(w.Body.String(), `"key":"user.not_found"`) {
		t.Fatalf("body = %s", w.Body.String())
	}
	if strings.Contains(w.Body.String(), "second internal") {
		t.Fatalf("second error leaked: %s", w.Body.String())
	}
	if strings.Count(buf.String(), `"error_key":"user.not_found"`) != 1 {
		t.Fatalf("log count wrong: %s", buf.String())
	}
	if strings.Contains(buf.String(), "second internal") {
		t.Fatalf("second error was logged by the error middleware: %s", buf.String())
	}
}

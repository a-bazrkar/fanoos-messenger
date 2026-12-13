//nolint:all // test file
package wsmw

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore/classify"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/websocket"
)

func TestMain(m *testing.M) {
	errcore.MustRegisterCategories(errs.Categories()...)
	errcore.MustLoad(errs.Catalogs()...)
	os.Exit(m.Run())
}

func testKeys() websocket.Keys {
	return websocket.Keys{
		InvalidMessage:  errs.WebsocketInvalidMessageKey,
		MethodNotFound:  errs.WebsocketMethodNotFoundKey,
		ConnectionLimit: errs.WebsocketConnectionLimitKey,
		Unauthorized:    errs.AuthUnauthorizedKey,
		Forbidden:       errs.AuthForbiddenKey,
		TokenExpired:    errs.AuthTokenExpiredKey,
		InvalidInput:    errs.ValidationInvalidInputKey,
		MissingField:    errs.ValidationMissingFieldKey,
		RateLimited:     errs.RateLimitExceededKey,
		Unavailable:     errs.ExternalServiceUnavailableKey,
	}
}

func TestRecoveryHidesPanic(t *testing.T) {
	router := websocket.NewRouter(testKeys())
	router.Use(Recovery(logger.Nop()))
	router.Handle("boom", func(*websocket.Context) (any, error) {
		panic("secret-boom")
	})
	_, err := router.Dispatch(websocket.NewContext(context.Background(), websocket.NewConn(testKeys(), 0), "boom", ""))
	if !errors.Is(err, errcore.New(nil, errcore.InternalPanicRecoveredKey)) {
		t.Fatalf("err = %v", err)
	}
	class := classify.Classify(err)
	if strings.Contains(class.Message, "secret-boom") || strings.Contains(class.Message, "goroutine") {
		t.Fatalf("body leaked panic: %s", class.Message)
	}
}

func TestRateLimitStacks(t *testing.T) {
	router := websocket.NewRouter(testKeys())
	router.Use(RateLimit(websocket.Limit{Rate: 10, Burst: 10}))
	router.Handle("tick", func(*websocket.Context) (any, error) {
		return "ok", nil
	}, RateLimit(websocket.Limit{Rate: 0.01, Burst: 1}))
	router.Handle("other", func(*websocket.Context) (any, error) {
		return "ok", nil
	})
	conn := websocket.NewConn(testKeys(), 0)
	first := websocket.NewContext(context.Background(), conn, "tick", "1")
	if _, err := router.Dispatch(first); err != nil {
		t.Fatal(err)
	}
	second := websocket.NewContext(context.Background(), conn, "tick", "2")
	_, err := router.Dispatch(second)
	var app *errcore.Error
	if !errors.As(err, &app) || app.RetryAfter() < 1000 || !errors.Is(err, errcore.New(nil, errs.RateLimitExceededKey)) {
		retry := 0
		if app != nil {
			retry = app.RetryAfter()
		}
		t.Fatalf("err = %v retry = %d", err, retry)
	}
	other := websocket.NewContext(context.Background(), conn, "other", "3")
	if _, err := router.Dispatch(other); err != nil {
		t.Fatal(err)
	}
}

func TestRateLimitIdenticalLayersStayIndependent(t *testing.T) {
	limit := websocket.Limit{Rate: 5, Burst: 1}
	router := websocket.NewRouter(testKeys())
	router.Use(RateLimit(limit))
	router.Handle("tick", func(*websocket.Context) (any, error) {
		return "ok", nil
	}, RateLimit(limit))
	conn := websocket.NewConn(testKeys(), 0)
	first := websocket.NewContext(context.Background(), conn, "tick", "1")
	if _, err := router.Dispatch(first); err != nil {
		t.Fatalf("first dispatch shared one bucket across identical limits: %v", err)
	}
	second := websocket.NewContext(context.Background(), conn, "tick", "2")
	_, err := router.Dispatch(second)
	if !errors.Is(err, errcore.New(nil, errs.RateLimitExceededKey)) {
		t.Fatalf("second dispatch = %v", err)
	}
}

func TestRequireUser(t *testing.T) {
	router := websocket.NewRouter(testKeys())
	router.Use(RequireUser)
	router.Handle("ping", func(*websocket.Context) (any, error) { return "ok", nil })
	_, err := router.Dispatch(websocket.NewContext(context.Background(), websocket.NewConn(testKeys(), 0), "ping", ""))
	if !errors.Is(err, errcore.New(nil, errs.AuthUnauthorizedKey)) {
		t.Fatalf("err = %v", err)
	}
	authed := websocket.NewContext(context.Background(), websocket.NewConn(testKeys(), 4), "ping", "9")
	result, err := router.Dispatch(authed)
	if err != nil || result != "ok" {
		t.Fatalf("result=%v err=%v", result, err)
	}
}

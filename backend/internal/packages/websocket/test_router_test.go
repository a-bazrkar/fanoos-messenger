//nolint:all // test file
package websocket

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore/classify"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/hashid"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/metrics"
)

func TestMain(m *testing.M) {
	if err := hashid.Init(hashid.Config{
		Salt:      "websocket-test-salt",
		MinLength: 10,
		Alphabet:  "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890",
	}); err != nil {
		panic(err)
	}
	errcore.MustRegisterCategories(errs.Categories()...)
	errcore.MustLoad(errs.Catalogs()...)
	os.Exit(m.Run())
}

func TestMiddlewareOrderAndGroupIsolation(t *testing.T) {
	var got []string
	record := func(name string) Middleware {
		return func(next Handler) Handler {
			return func(c *Context) (any, error) {
				got = append(got, name)
				return next(c)
			}
		}
	}
	router := NewRouter(testKeys())
	router.Use(record("global"))
	parent := router.Group(record("parent"))
	child := parent.Use(record("child"))
	parent.Handle("parent", func(*Context) (any, error) {
		got = append(got, "parent-handler")
		return nil, nil
	})
	child.Handle("child", func(*Context) (any, error) {
		got = append(got, "child-handler")
		return nil, nil
	}, record("method"))

	if _, err := router.Dispatch(frame("parent")); err != nil {
		t.Fatal(err)
	}
	if strings.Join(got, ",") != "global,parent,parent-handler" {
		t.Fatalf("parent order = %v", got)
	}
	got = nil
	if _, err := router.Dispatch(frame("child")); err != nil {
		t.Fatal(err)
	}
	if strings.Join(got, ",") != "global,parent,child,method,child-handler" {
		t.Fatalf("child order = %v", got)
	}

	router.Use(record("later"))
	got = nil
	if _, err := router.Dispatch(frame("child")); err != nil {
		t.Fatal(err)
	}
	if strings.Join(got, ",") != "global,later,parent,child,method,child-handler" {
		t.Fatalf("rebuilt order = %v", got)
	}
}

func TestUnknownMethodErrorEvent(t *testing.T) {
	router := NewRouter(testKeys())
	c := frame("not-a-real-method")
	c.in.ID = "req-1"
	_, err := router.Dispatch(c)
	if !errors.Is(err, errcore.New(nil, errs.WebsocketMethodNotFoundKey)) {
		t.Fatalf("err = %v", err)
	}
	body := clientError(t, "req-1", err)
	if body["type"] != "error" || body["id"] != "req-1" {
		t.Fatalf("body = %#v", body)
	}
	event, ok := body["error"].(map[string]any)
	if !ok || event["key"] != "websocket.method_not_found" || event["message"] != "Unknown method" {
		t.Fatalf("error = %#v", body["error"])
	}
	note := clientError(t, "", err)
	if _, ok := note["id"]; ok {
		t.Fatalf("empty id was encoded: %#v", note)
	}
	for _, label := range metrics.HandlerMethods() {
		if label == "not-a-real-method" {
			t.Fatal("client method became a metric label")
		}
	}
	found := false
	for _, label := range metrics.HandlerMethods() {
		if label == "unknown" {
			found = true
		}
	}
	if !found {
		t.Fatalf("labels = %v", metrics.HandlerMethods())
	}
}

func TestHandlePanicsOnBadRegistration(t *testing.T) {
	router := NewRouter(testKeys())
	assertPanic(t, func() { router.Handle("", func(*Context) (any, error) { return nil, nil }) })
	assertPanic(t, func() { router.Handle("ping", nil) })
}

func TestHandleReplacesDuplicate(t *testing.T) {
	router := NewRouter(testKeys())
	router.Handle("ping", func(*Context) (any, error) { return "old", nil })
	router.Handle("ping", func(*Context) (any, error) { return "new", nil })
	got, err := router.Dispatch(frame("ping"))
	if err != nil || got != "new" {
		t.Fatalf("got=%v err=%v", got, err)
	}
}

func assertPanic(t *testing.T, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()
	fn()
}

func frame(method string) *Context {
	return &Context{Context: context.Background(), in: inbound{Type: method}}
}

func clientError(t *testing.T, id string, err error) map[string]any {
	t.Helper()
	raw, merr := encodeError(id, classify.Classify(err))
	if merr != nil {
		t.Fatal(merr)
	}
	var body map[string]any
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatal(err)
	}
	return body
}

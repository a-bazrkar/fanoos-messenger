//nolint:all // test file
package recovery

import (
	stderrors "errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/errs"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/gorilla/websocket"
)

func TestMain(m *testing.M) {
	errcore.MustRegisterCategories(errs.Categories()...)
	errcore.MustLoad(errs.Catalogs()...)
	os.Exit(m.Run())
}

func TestGoPanicClosesWithoutLeaking(t *testing.T) {
	server, client := wsPair(t)
	var buf strings.Builder
	log := logger.Writer(&buf)
	Go(log, server, ConnContext{RequestID: "req-9", ConnectionID: "conn-1", UserID: 4}, func() {
		panic("panic-token-secret")
	})

	_ = client.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, data, err := client.ReadMessage()
	if err == nil {
		t.Fatalf("received data frame %s", data)
	}
	var closed *websocket.CloseError
	if !stderrors.As(err, &closed) {
		t.Fatalf("err = %v", err)
	}
	if closed.Code != 4000 {
		t.Fatalf("close code = %d text=%q", closed.Code, closed.Text)
	}
	if strings.Contains(closed.Text, "panic-token-secret") || strings.Contains(closed.Text, "goroutine") {
		t.Fatalf("close text leaked panic: %q", closed.Text)
	}
	if closed.Text != "An unexpected error occurred" {
		t.Fatalf("close text = %q", closed.Text)
	}

	line := buf.String()
	for _, part := range []string{"panic-token-secret", `"stack"`, "conn-1", "req-9", `"user_id":4`, `"transport":"websocket"`} {
		if !strings.Contains(line, part) {
			t.Fatalf("log %q missing %s", line, part)
		}
	}
}

func TestDoNilFunction(t *testing.T) {
	Do(logger.Nop(), nil, ConnContext{}, nil)
	Go(logger.Nop(), nil, ConnContext{}, nil)
}

func TestDoRecoversNonErrorPanic(t *testing.T) {
	var buf strings.Builder
	Do(logger.Writer(&buf), nil, ConnContext{}, func() {
		panic(7)
	})
	line := buf.String()
	if !strings.Contains(line, `"error_key":"internal.panic_recovered"`) || !strings.Contains(line, "7") {
		t.Fatalf("log = %s", line)
	}
}

func TestGoNilConnectionLogsPanic(t *testing.T) {
	logged := make(chan struct{})
	writer := &notifyWriter{ch: logged}
	log := logger.Writer(writer)
	Go(log, nil, ConnContext{ConnectionID: "solo"}, func() {
		panic("nil-conn-panic")
	})
	select {
	case <-logged:
	case <-time.After(2 * time.Second):
		t.Fatal("panic was not logged")
	}
	if !strings.Contains(writer.String(), "nil-conn-panic") {
		t.Fatalf("log = %s", writer.String())
	}
}

func TestGoPanicCloseRacesWithDataWriter(t *testing.T) {
	server, client := wsPair(t)
	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-stop:
				return
			default:
			}
			_ = server.WriteMessage(websocket.TextMessage, []byte("tick"))
		}
	}()

	Go(logger.Nop(), server, ConnContext{ConnectionID: "race"}, func() {
		panic("race-panic-token")
	})

	deadline := time.Now().Add(3 * time.Second)
	sawClose := false
	for time.Now().Before(deadline) {
		_ = client.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
		_, data, err := client.ReadMessage()
		if err == nil {
			if strings.Contains(string(data), "race-panic-token") {
				t.Fatalf("data leaked panic: %s", data)
			}
			continue
		}
		var closed *websocket.CloseError
		if stderrors.As(err, &closed) && closed.Code == 4000 {
			if strings.Contains(closed.Text, "race-panic-token") {
				t.Fatalf("close leaked panic: %q", closed.Text)
			}
			sawClose = true
			break
		}
	}
	close(stop)
	wg.Wait()
	if !sawClose {
		t.Fatal("panic did not close the connection")
	}
}

type notifyWriter struct {
	mu  sync.Mutex
	buf strings.Builder
	ch  chan struct{}
}

func (w *notifyWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	n, err := w.buf.Write(p)
	select {
	case <-w.ch:
	default:
		close(w.ch)
	}
	return n, err
}

func (w *notifyWriter) String() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.buf.String()
}

func wsPair(t *testing.T) (*websocket.Conn, *websocket.Conn) {
	t.Helper()
	upgrader := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
	accepted := make(chan *websocket.Conn, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		accepted <- conn
	}))
	t.Cleanup(srv.Close)

	url := "ws" + strings.TrimPrefix(srv.URL, "http")
	client, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })
	server := <-accepted
	t.Cleanup(func() { _ = server.Close() })
	return server, client
}

//nolint:all // test file
package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore/transport"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	"github.com/gin-gonic/gin"
)

func TestRateLimitRejectsSecondHit(t *testing.T) {
	var hits int
	var buf strings.Builder
	log := logger.Writer(&buf)
	r := gin.New()
	r.Use(Errors(log))
	r.POST("/messages", RateLimit(log, Limit{Rate: 0.01, Burst: 1}), func(c *gin.Context) {
		hits++
		c.Status(http.StatusNoContent)
	})

	first := serve(r, "/messages", "203.0.113.10:1")
	if first.Code != http.StatusNoContent || hits != 1 {
		t.Fatalf("first = %d hits = %d", first.Code, hits)
	}

	second := serve(r, "/messages", "203.0.113.10:1")
	body := decodeRateLimit(t, second)
	if second.Code != http.StatusTooManyRequests || hits != 1 {
		t.Fatalf("second = %d hits = %d body = %+v", second.Code, hits, body)
	}
	if body.Error.Key != "rate_limit.exceeded" || !body.Error.Retryable || body.Error.RetryAfterMs < 1000 {
		t.Fatalf("body = %+v", body)
	}
	if strings.Count(second.Body.String(), `"key":"rate_limit.exceeded"`) != 1 || !strings.Contains(second.Body.String(), `"retry_after_ms":`) {
		t.Fatalf("body written twice: %s", second.Body.String())
	}
	if strings.Count(buf.String(), `"error_key":"rate_limit.exceeded"`) != 1 || !strings.Contains(buf.String(), `"retry_after_ms":`) {
		t.Fatalf("log = %s", buf.String())
	}
}

func TestRateLimitIsolatesRoutes(t *testing.T) {
	r := gin.New()
	limit := Limit{Rate: 0.01, Burst: 1}
	r.POST("/messages", RateLimit(logger.Nop(), limit), func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})
	r.POST("/typing", RateLimit(logger.Nop(), limit), func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	if code := serve(r, "/messages", "203.0.113.10:1").Code; code != http.StatusNoContent {
		t.Fatalf("messages = %d", code)
	}
	if code := serve(r, "/messages", "203.0.113.10:1").Code; code != http.StatusTooManyRequests {
		t.Fatalf("messages again = %d", code)
	}
	if code := serve(r, "/typing", "203.0.113.10:1").Code; code != http.StatusNoContent {
		t.Fatalf("typing = %d", code)
	}
}

func TestRateLimitIsolatesIPs(t *testing.T) {
	r := gin.New()
	r.POST("/messages", RateLimit(logger.Nop(), Limit{Rate: 0.01, Burst: 1}), func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	if code := serve(r, "/messages", "203.0.113.10:1").Code; code != http.StatusNoContent {
		t.Fatalf("first ip = %d", code)
	}
	if code := serve(r, "/messages", "203.0.113.10:1").Code; code != http.StatusTooManyRequests {
		t.Fatalf("first ip again = %d", code)
	}
	if code := serve(r, "/messages", "203.0.113.11:1").Code; code != http.StatusNoContent {
		t.Fatalf("second ip = %d", code)
	}
}

func TestRateLimitDropsIdleIPs(t *testing.T) {
	limit := Limit{Rate: 1, Burst: 2}
	table := &ipTable{limiters: map[string]*ipLimiter{}, idle: idleAfter(limit)}
	start := time.Unix(1_700_000_000, 0)
	if allowed, _ := table.allow("203.0.113.10", limit, start); !allowed {
		t.Fatal("first ip rejected")
	}
	if allowed, _ := table.allow("203.0.113.11", limit, start); !allowed {
		t.Fatal("second ip rejected")
	}
	if _, ok := table.limiters["203.0.113.10"]; !ok {
		t.Fatal("first ip missing before idle")
	}

	kept := start.Add(table.idle - time.Millisecond)
	if allowed, _ := table.allow("203.0.113.10", limit, kept); !allowed {
		t.Fatal("refresh rejected")
	}
	if _, ok := table.limiters["203.0.113.11"]; !ok {
		t.Fatal("second ip swept early")
	}

	later := start.Add(table.idle)
	if allowed, _ := table.allow("203.0.113.12", limit, later); !allowed {
		t.Fatal("later ip rejected")
	}
	if _, ok := table.limiters["203.0.113.11"]; ok {
		t.Fatal("idle ip kept")
	}
	if _, ok := table.limiters["203.0.113.10"]; !ok {
		t.Fatal("refreshed ip dropped")
	}
	if _, ok := table.limiters["203.0.113.12"]; !ok {
		t.Fatal("later ip missing")
	}
}

func TestRateLimitIgnoresNonPositiveRate(t *testing.T) {
	var hits int
	r := gin.New()
	r.POST("/messages", RateLimit(nil, Limit{Rate: 0, Burst: 1}), func(c *gin.Context) {
		hits++
		c.Status(http.StatusNoContent)
	})
	for i := 0; i < 5; i++ {
		if code := serve(r, "/messages", "203.0.113.10:1").Code; code != http.StatusNoContent {
			t.Fatalf("hit %d = %d", i, code)
		}
	}
	if hits != 5 {
		t.Fatalf("hits = %d", hits)
	}
}

func TestRateLimitIgnoresForwardedForWithoutTrustedProxies(t *testing.T) {
	var hits int
	r := gin.New()
	if err := r.SetTrustedProxies(nil); err != nil {
		t.Fatal(err)
	}
	r.POST("/messages", RateLimit(logger.Nop(), Limit{Rate: 0.01, Burst: 1}), func(c *gin.Context) {
		hits++
		c.Status(http.StatusNoContent)
	})

	first := serveForwarded(r, "/messages", "203.0.113.10:1", "198.51.100.1")
	if first.Code != http.StatusNoContent || hits != 1 {
		t.Fatalf("first = %d hits = %d", first.Code, hits)
	}
	second := serveForwarded(r, "/messages", "203.0.113.10:1", "198.51.100.2")
	if second.Code != http.StatusTooManyRequests || hits != 1 {
		t.Fatalf("second = %d hits = %d", second.Code, hits)
	}
}

func serve(r *gin.Engine, path, remote string) *httptest.ResponseRecorder {
	return serveForwarded(r, path, remote, "")
}

func serveForwarded(r *gin.Engine, path, remote, forwardedFor string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, path, nil)
	req.RemoteAddr = remote
	if forwardedFor != "" {
		req.Header.Set("X-Forwarded-For", forwardedFor)
	}
	r.ServeHTTP(w, req)
	return w
}

func decodeRateLimit(t *testing.T, w *httptest.ResponseRecorder) transport.HTTPBody {
	t.Helper()
	var body transport.HTTPBody
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("body = %s: %v", w.Body.String(), err)
	}
	return body
}

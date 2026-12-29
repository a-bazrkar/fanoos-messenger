package database

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/logger"
	gormlogger "gorm.io/gorm/logger"
)

func TestParamsFilterHidesValues(t *testing.T) {
	g := gormLog{}
	sql, params := g.ParamsFilter(context.Background(), "SELECT ?", 1, "x")
	if sql != "SELECT ?" || params != nil {
		t.Fatalf("got %q %#v", sql, params)
	}
}

func TestTraceFastSuccessSilentAtWarn(t *testing.T) {
	var buf bytes.Buffer
	g := gormLog{
		log:   logger.Writer(&buf),
		level: gormlogger.Warn,
		slow:  200 * time.Millisecond,
	}
	g.Trace(context.Background(), time.Now(), func() (string, int64) {
		return "SELECT 1", 1
	}, nil)
	if buf.Len() != 0 {
		t.Fatalf("unexpected log: %s", buf.Bytes())
	}
}

func TestTraceFailedQueryLogsError(t *testing.T) {
	var buf bytes.Buffer
	g := gormLog{
		log:   logger.Writer(&buf),
		level: gormlogger.Error,
		slow:  200 * time.Millisecond,
	}
	g.Trace(context.Background(), time.Now(), func() (string, int64) {
		return "SELECT boom", 0
	}, errors.New("boom"))

	line := strings.TrimSpace(buf.String())
	if line == "" {
		t.Fatal("expected a log line")
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(line), &got); err != nil {
		t.Fatalf("json = %q: %v", line, err)
	}
	if got["level"] != "error" {
		t.Fatalf("level = %v", got["level"])
	}
	if got["message"] != "query failed" {
		t.Fatalf("message = %v", got["message"])
	}
}

func TestDebugOffHidesValuesAndRecordsSource(t *testing.T) {
	var buf bytes.Buffer
	cfg := testConfig(MemoryPath)
	cfg.LogLevel = LogInfo
	cfg.Debug = false
	db, _, err := New(context.Background(), cfg, logger.Writer(&buf))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	const secret = "secret-value-not-in-log"
	if err := db.GORM(context.Background()).Exec(`SELECT ?`, secret).Error; err != nil {
		t.Fatal(err)
	}
	raw := buf.String()
	if strings.Contains(raw, secret) {
		t.Fatalf("log contains query value: %s", raw)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(raw)), &got); err != nil {
		t.Fatalf("json = %q: %v", raw, err)
	}
	source, _ := got["source"].(string)
	if !strings.Contains(source, "gormlog_test.go") {
		t.Fatalf("source = %q", source)
	}
	if strings.Contains(source, "gormlog.go") {
		t.Fatalf("source = %q", source)
	}
}

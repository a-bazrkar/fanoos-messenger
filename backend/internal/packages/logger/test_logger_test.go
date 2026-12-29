package logger

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"strings"
	"testing"
)

func TestCallerPointsAtCallSite(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stderr
	os.Stderr = w
	defer func() { os.Stderr = old }()

	log, err := New(Config{Level: "info", Pretty: false})
	if err != nil {
		t.Fatal(err)
	}
	log.WithLevel(Info).Msg("caller-check")
	_ = w.Close()

	var buf bytes.Buffer
	if _, err := io.Copy(&buf, r); err != nil {
		t.Fatal(err)
	}
	_ = r.Close()

	var line map[string]any
	if err := json.Unmarshal(buf.Bytes(), &line); err != nil {
		t.Fatalf("json = %q: %v", buf.Bytes(), err)
	}
	caller, _ := line["caller"].(string)
	if !strings.Contains(caller, "logger_test.go") {
		t.Fatalf("caller = %q, want logger_test.go", caller)
	}
	if strings.Contains(caller, "logger.go") {
		t.Fatalf("caller = %q, still points at logger.go", caller)
	}
}

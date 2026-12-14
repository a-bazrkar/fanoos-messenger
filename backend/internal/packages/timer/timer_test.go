package timer

import (
	"testing"
	"time"
)

func TestNowIsUTCMillis(t *testing.T) {
	before := time.Now().UTC().UnixMilli()
	got := New().Now()
	after := time.Now().UTC().UnixMilli()
	if got < Millis(before) || got > Millis(after) {
		t.Fatalf("Now() = %d, want %d..%d", got, before, after)
	}
}

func TestMillisAddSubTime(t *testing.T) {
	base := Millis(1_700_000_000_000)
	added := base.Add(1500 * time.Millisecond)
	if added != base+1500 {
		t.Fatalf("Add = %d", added)
	}
	if got := added.Sub(base); got != 1500*time.Millisecond {
		t.Fatalf("Sub = %s", got)
	}
	if got := base.Time(); got.UnixMilli() != int64(base) {
		t.Fatalf("Time = %s", got)
	}
	truncated := base.Add(1500*time.Millisecond + 400*time.Microsecond)
	if truncated != base+1500 {
		t.Fatalf("Add truncated = %d", truncated)
	}
}

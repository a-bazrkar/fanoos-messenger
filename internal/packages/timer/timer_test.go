//nolint:all // test file
package timer

import (
	"testing"
	"time"
)

func TestNowIsUTCMillis(t *testing.T) {
	before := time.Now().UTC().UnixMilli()
	got := New().Now()
	after := time.Now().UTC().UnixMilli()
	if got < before || got > after {
		t.Fatalf("Now() = %d, want %d..%d", got, before, after)
	}
}

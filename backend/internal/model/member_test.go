//nolint:all // test file
package model

import (
	"testing"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
)

func TestIsSilenced(t *testing.T) {
	now := timer.Millis(1_700_000_000_000)
	until := now + 1
	expired := now
	if (MemberGroup{}).Silenced(now) {
		t.Fatal("unsilenced")
	}
	if !(MemberGroup{IsSilenced: true}).Silenced(now) {
		t.Fatal("indefinite")
	}
	if !(MemberGroup{IsSilenced: true, SilencedUntil: &until}).Silenced(now) {
		t.Fatal("future until")
	}
	if (MemberGroup{IsSilenced: true, SilencedUntil: &expired}).Silenced(now) {
		t.Fatal("expired until")
	}
}

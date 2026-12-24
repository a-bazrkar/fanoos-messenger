//nolint:all // test file
package rules

import (
	"testing"

	isemoji "github.com/emoj-info/go-isemoji"
)

func TestIsEmoji(t *testing.T) {
	ok := []string{"👍", "❤️", "👍🏽", "🇺🇸", "👨‍👩‍👧‍👦", "1️⃣"}
	for _, emoji := range ok {
		if !isemoji.IsEmoji(emoji) {
			t.Fatalf("expected valid emoji %q", emoji)
		}
	}

	bad := []string{"", "a", "hello", "👍👍", "👍 ", "12"}
	for _, emoji := range bad {
		if isemoji.IsEmoji(emoji) {
			t.Fatalf("expected invalid emoji %q", emoji)
		}
	}
}

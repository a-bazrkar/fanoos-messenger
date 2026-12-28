package helper

import (
	"strings"
	"unicode/utf8"
)

// OptionalString trims value and returns nil when the result is empty.
func OptionalString(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return &value
}

// TruncateRunes returns value cut to at most max runes, on a rune boundary.
func TruncateRunes(value string, max int) string {
	if max <= 0 || utf8.RuneCountInString(value) <= max {
		return value
	}
	return string([]rune(value)[:max])
}

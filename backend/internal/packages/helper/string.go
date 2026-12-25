package helper

import "strings"

// OptionalString trims value and returns nil when the result is empty.
func OptionalString(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return &value
}

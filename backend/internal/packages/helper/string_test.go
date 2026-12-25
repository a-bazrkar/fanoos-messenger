package helper

import "testing"

func TestOptionalString(t *testing.T) {
	if OptionalString("") != nil {
		t.Fatal("empty string should be nil")
	}
	if OptionalString("   ") != nil {
		t.Fatal("blank string should be nil")
	}
	got := OptionalString("  Pixel  ")
	if got == nil || *got != "Pixel" {
		t.Fatalf("trimmed = %v", got)
	}
}

package password

import "testing"

func TestHashCompare(t *testing.T) {
	hashed, err := Hash("correct-horse")
	if err != nil {
		t.Fatal(err)
	}
	if hashed == "correct-horse" || hashed == "" {
		t.Fatalf("hash = %q", hashed)
	}
	if !Compare(hashed, "correct-horse") {
		t.Fatal("expected match")
	}
	if Compare(hashed, "wrong-horse") {
		t.Fatal("expected mismatch")
	}
}

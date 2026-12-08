//nolint:all // test file
package hashid

import "testing"

func TestRoundTrip(t *testing.T) {
	h, err := New(Config{Salt: "salt", MinLength: 8})
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := h.Encode(42)
	if err != nil {
		t.Fatal(err)
	}
	if len(encoded) < 8 {
		t.Fatalf("encoded %q shorter than min length", encoded)
	}
	id, err := h.Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if id != 42 {
		t.Fatalf("Decode() = %d", id)
	}
}

func TestNewRejectsEmptySalt(t *testing.T) {
	if _, err := New(Config{Salt: "", MinLength: 8}); err == nil {
		t.Fatal("empty salt accepted")
	}
}

func TestEncodeRejectsNonPositive(t *testing.T) {
	h, err := New(Config{Salt: "salt", MinLength: 0})
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []int64{0, -1} {
		if _, err := h.Encode(id); err == nil {
			t.Fatalf("Encode(%d) accepted", id)
		}
	}
}

func TestDecodeRejectsGarbage(t *testing.T) {
	h, err := New(Config{Salt: "salt", MinLength: 8})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.Decode("nope"); err == nil {
		t.Fatal("garbage accepted")
	}
}

package ids

import (
	"encoding/json"
	"errors"
	"os"
	"testing"

	"github.com/speps/go-hashids/v2"
)

func TestMain(m *testing.M) {
	func() {
		defer func() {
			if recover() == nil {
				panic("ids: expected panic before Init")
			}
		}()
		_, _ = User(1).MarshalText()
	}()

	if err := Init("", 10); err == nil {
		panic("ids: empty salt was accepted")
	}
	if err := Init("salt", -1); err == nil {
		panic("ids: negative min length was accepted")
	}
	if err := Init("test-salt", 0); err != nil {
		panic(err)
	}
	if err := Init("test-salt", 10); err == nil {
		panic("ids: second Init was accepted")
	}
	os.Exit(m.Run())
}

func TestRoundTrip(t *testing.T) {
	for _, n := range []User{1, 42, 1 << 40} {
		text, err := n.MarshalText()
		if err != nil || len(text) < 10 {
			t.Fatalf("MarshalText(%d) = %q, %v", n, text, err)
		}
		var back User
		if err := back.UnmarshalParam(string(text)); err != nil {
			t.Fatal(err)
		}
		if back != n {
			t.Fatalf("round trip = %d, want %d", back, n)
		}
		raw, err := json.Marshal(n)
		if err != nil {
			t.Fatal(err)
		}
		var decoded User
		if err := json.Unmarshal(raw, &decoded); err != nil {
			t.Fatal(err)
		}
		if decoded != n {
			t.Fatalf("json round trip = %d, want %d", decoded, n)
		}
	}
}

func TestZeroMarshalsNull(t *testing.T) {
	raw, err := json.Marshal(User(0))
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != "null" {
		t.Fatalf("zero json = %s", raw)
	}
	text, err := User(0).MarshalText()
	if err != nil || len(text) != 0 {
		t.Fatalf("zero text = %q, %v", text, err)
	}
}

func TestRejectDecode(t *testing.T) {
	valid, err := User(7).MarshalText()
	if err != nil {
		t.Fatal(err)
	}
	short := shortHash(t, 7)
	multi, err := hash().EncodeInt64([]int64{1, 2})
	if err != nil {
		t.Fatal(err)
	}
	zeroHash, err := hash().EncodeInt64([]int64{0})
	if err != nil {
		t.Fatal(err)
	}

	cases := []string{
		"",
		"not-a-hashid",
		short,
		multi,
		zeroHash,
		string(valid) + "x",
	}
	for _, text := range cases {
		var id User
		if err := id.UnmarshalParam(text); !errors.Is(err, ErrInvalid) {
			t.Fatalf("UnmarshalParam(%q) = %v", text, err)
		}
	}

	var id User = 7
	if err := json.Unmarshal([]byte("1"), &id); !errors.Is(err, ErrInvalid) || id != 7 {
		t.Fatalf("json number = %v, id = %d", err, id)
	}
	if err := json.Unmarshal([]byte("null"), &id); err != nil || id != 7 {
		t.Fatalf("json null = %v, id = %d", err, id)
	}
	if err := json.Unmarshal([]byte(`""`), &id); !errors.Is(err, ErrInvalid) {
		t.Fatalf("json empty = %v", err)
	}
}

func TestMapKeyRoundTrip(t *testing.T) {
	original := map[User]int{7: 1}
	raw, err := json.Marshal(original)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[User]int
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("round trip %s: %v", raw, err)
	}
	if decoded[7] != 1 || len(decoded) != 1 {
		t.Fatalf("decoded = %#v", decoded)
	}
	if err := json.Unmarshal([]byte(`{"1":1}`), &decoded); !errors.Is(err, ErrInvalid) {
		t.Fatalf("decimal key = %v", err)
	}
}

func TestRejectZeroRequired(t *testing.T) {
	type req struct {
		UserID     User
		ParentID   *Conversation
		MessageIDs []Message
	}
	missing := req{}
	if err := RejectZero(&missing); !errors.Is(err, ErrInvalid) {
		t.Fatalf("missing required = %v", err)
	}
	ok := req{UserID: 1}
	if err := RejectZero(&ok); err != nil {
		t.Fatal(err)
	}
	zeroElem := req{UserID: 1, MessageIDs: []Message{0}}
	if err := RejectZero(&zeroElem); !errors.Is(err, ErrInvalid) {
		t.Fatalf("zero slice element = %v", err)
	}
}

func TestRejectZeroEmbeddedUnexported(t *testing.T) {
	type inner struct {
		User User
	}
	type outer struct {
		inner
	}
	if err := RejectZero(&outer{}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("embedded zero = %v", err)
	}
	if err := RejectZero(&outer{inner: inner{User: 3}}); err != nil {
		t.Fatal(err)
	}
}

func shortHash(t *testing.T, n int64) string {
	t.Helper()
	data := hashids.NewData()
	data.Salt = "test-salt"
	data.MinLength = 0
	h, err := hashids.NewWithData(data)
	if err != nil {
		t.Fatal(err)
	}
	text, err := h.EncodeInt64([]int64{n})
	if err != nil {
		t.Fatal(err)
	}
	if text == "" {
		t.Fatal("empty short hash")
	}
	return text
}

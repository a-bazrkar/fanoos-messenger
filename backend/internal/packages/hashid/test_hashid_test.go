package hashid

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
	"unicode"

	"github.com/speps/go-hashids/v2"
)

type testKind struct{}
type testID = ID[testKind]

type otherKind struct{}
type otherID = ID[otherKind]

// hashidsDefaultAlphabet matches github.com/speps/go-hashids/v2 default.
const hashidsDefaultAlphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890"

func testConfig(salt string, minLength int) Config {
	return Config{Salt: salt, MinLength: minLength, Alphabet: hashidsDefaultAlphabet}
}

func TestMain(m *testing.M) {
	func() {
		defer func() {
			if recover() == nil {
				panic("hashid: expected panic before Init")
			}
		}()
		_, _ = testID(1).MarshalText()
	}()

	if err := Init(Config{Salt: "", MinLength: 10, Alphabet: hashidsDefaultAlphabet}); err == nil {
		panic("hashid: empty salt was accepted")
	}
	if err := Init(Config{Salt: "salt", MinLength: -1, Alphabet: hashidsDefaultAlphabet}); err == nil {
		panic("hashid: negative min length was accepted")
	}
	if err := Init(Config{Salt: "salt", MinLength: 10, Alphabet: ""}); err == nil {
		panic("hashid: empty alphabet was accepted")
	}
	if err := Init(testConfig("test-salt", 0)); err != nil {
		panic(err)
	}
	if err := Init(testConfig("test-salt", 10)); err == nil {
		panic("hashid: second Init was accepted")
	}
	os.Exit(m.Run())
}

func TestRoundTrip(t *testing.T) {
	for _, n := range []testID{1, 42, 1 << 40} {
		text, err := n.MarshalText()
		if err != nil || len(text) < 10 {
			t.Fatalf("MarshalText(%d) = %q, %v", n, text, err)
		}
		var back testID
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
		var decoded testID
		if err := json.Unmarshal(raw, &decoded); err != nil {
			t.Fatal(err)
		}
		if decoded != n {
			t.Fatalf("json round trip = %d, want %d", decoded, n)
		}
	}
}

func TestZeroMarshalsNull(t *testing.T) {
	raw, err := json.Marshal(testID(0))
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != "null" {
		t.Fatalf("zero json = %s", raw)
	}
	text, err := testID(0).MarshalText()
	if err != nil || len(text) != 0 {
		t.Fatalf("zero text = %q, %v", text, err)
	}
}

func TestRejectDecode(t *testing.T) {
	valid, err := testID(7).MarshalText()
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
		var id testID
		if err := id.UnmarshalParam(text); !errors.Is(err, ErrInvalid) {
			t.Fatalf("UnmarshalParam(%q) = %v", text, err)
		}
	}

	if _, err := testID(-1).MarshalText(); !errors.Is(err, ErrInvalid) {
		t.Fatalf("MarshalText(-1) = %v", err)
	}

	var id testID = 7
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

func TestAlphabetMatchesHashidsDefault(t *testing.T) {
	ours, err := newHashID(testConfig("alphabet-salt", 10))
	if err != nil {
		t.Fatal(err)
	}
	data := hashids.NewData()
	data.Salt = "alphabet-salt"
	data.MinLength = 10
	def, err := hashids.NewWithData(data)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []int64{1, 42, 1 << 20} {
		got, err := ours.EncodeInt64([]int64{n})
		if err != nil {
			t.Fatal(err)
		}
		want, err := def.EncodeInt64([]int64{n})
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Fatalf("n=%d: got %q want %q", n, got, want)
		}
	}
}

func TestCustomAlphabetRoundTrip(t *testing.T) {
	alphabet := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ-_"
	h, err := newHashID(Config{Salt: "custom-salt", MinLength: 10, Alphabet: alphabet})
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []int64{1, 99, 1 << 30} {
		text, err := h.EncodeInt64([]int64{n})
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range text {
			if !strings.ContainsRune(alphabet, r) {
				t.Fatalf("encoded %q uses %q outside alphabet", text, r)
			}
		}
		nums, err := h.DecodeInt64WithError(text)
		if err != nil || len(nums) != 1 || nums[0] != n {
			t.Fatalf("round trip %d via %q: %v %v", n, text, nums, err)
		}
	}
}

func TestAlphabetRejected(t *testing.T) {
	base := Config{Salt: "salt", MinLength: 10}
	cases := []struct {
		name     string
		alphabet string
	}{
		{name: "empty", alphabet: ""},
		{name: "fewer than 16", alphabet: "abcdefghijklmno"},
		{name: "duplicates", alphabet: "aaaaaaaaaaaaaaaa"},
		{name: "space", alphabet: hashidsDefaultAlphabet + " "},
		{name: "slash", alphabet: hashidsDefaultAlphabet + "/"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			cfg := base
			cfg.Alphabet = tt.alphabet
			if _, err := newHashID(cfg); err == nil {
				t.Fatal("accepted")
			}
		})
	}
}

func TestMapKeyRoundTrip(t *testing.T) {
	original := map[testID]int{7: 1}
	raw, err := json.Marshal(original)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[testID]int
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
		UserID     testID
		ParentID   *otherID
		MessageIDs []otherID
	}
	missing := req{}
	if err := RejectZero(&missing); !errors.Is(err, ErrInvalid) {
		t.Fatalf("missing required = %v", err)
	}
	ok := req{UserID: 1}
	if err := RejectZero(&ok); err != nil {
		t.Fatal(err)
	}
	zeroElem := req{UserID: 1, MessageIDs: []otherID{0}}
	if err := RejectZero(&zeroElem); !errors.Is(err, ErrInvalid) {
		t.Fatalf("zero slice element = %v", err)
	}
}

func TestRejectZeroEmbeddedUnexported(t *testing.T) {
	type inner struct {
		User testID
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
	data.Alphabet = hashidsDefaultAlphabet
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
	for _, r := range text {
		if r > unicode.MaxASCII {
			t.Fatalf("non-ascii in short hash %q", text)
		}
	}
	return text
}

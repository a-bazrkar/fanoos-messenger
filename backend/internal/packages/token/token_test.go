package token

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/hashid"
	"github.com/golang-jwt/jwt/v5"
)

func TestMain(m *testing.M) {
	if err := hashid.Init(hashid.Config{
		Salt:      "token-test-salt",
		MinLength: 10,
		Alphabet:  "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890",
	}); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}

func TestSignParseRoundTrip(t *testing.T) {
	signer := testSigner(t)
	raw, expires, err := signer.Sign(int64(7))
	if err != nil {
		t.Fatal(err)
	}
	if !expires.After(time.Now()) {
		t.Fatalf("expires = %s", expires)
	}
	got, err := signer.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if got != 7 {
		t.Fatalf("user = %d", got)
	}
	parser := jwt.NewParser()
	claims := &jwt.RegisteredClaims{}
	if _, _, err := parser.ParseUnverified(raw, claims); err != nil {
		t.Fatal(err)
	}
	if claims.Subject == "7" || claims.Subject == "" {
		t.Fatalf("subject = %q", claims.Subject)
	}
}

func TestParseRejectsDecimalAndInvalidSubject(t *testing.T) {
	signer := testSigner(t)
	for _, subject := range []string{"42", "not-a-hashid"} {
		raw := signedSubject(t, subject)
		if _, err := signer.Parse(raw); err == nil || !strings.Contains(err.Error(), "subject") {
			t.Fatalf("subject %q err = %v", subject, err)
		}
	}
}

func TestValidate(t *testing.T) {
	secret := strings.Repeat("k", 32)
	cases := []Config{
		{Secret: "short", Issuer: "love", AccessTTL: time.Minute},
		{Secret: secret, Issuer: "", AccessTTL: time.Minute},
		{Secret: secret, Issuer: "love", AccessTTL: 0},
	}
	for _, cfg := range cases {
		if err := cfg.Validate(); err == nil {
			t.Fatalf("Validate(%+v) accepted", cfg)
		}
	}
	if err := (Config{Secret: secret, Issuer: "love", AccessTTL: time.Minute}).Validate(); err != nil {
		t.Fatal(err)
	}
}

func testSigner(t *testing.T) *Signer {
	t.Helper()
	cfg := Config{Secret: strings.Repeat("k", 32), Issuer: "love", AccessTTL: time.Minute}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	signer, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return signer
}

func signedSubject(t *testing.T, subject string) string {
	t.Helper()
	now := time.Now()
	claims := jwt.RegisteredClaims{
		Subject:   subject,
		Issuer:    "love",
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(time.Minute)),
	}
	raw, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(strings.Repeat("k", 32)))
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

package token

import (
	"errors"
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
	raw, expires, err := signer.Sign(int64(7), int64(11), int64(13))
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
	if got.UserID != 7 || got.SessionID != 11 || got.DeviceID != 13 {
		t.Fatalf("access = %+v", got)
	}
	if got.ExpiresAt.IsZero() {
		t.Fatal("missing expiry")
	}
	parser := jwt.NewParser()
	claims := &accessClaims{}
	if _, _, err := parser.ParseUnverified(raw, claims); err != nil {
		t.Fatal(err)
	}
	if claims.Subject == "7" || claims.Subject == "" {
		t.Fatalf("subject = %q", claims.Subject)
	}
	if claims.ID == "11" || claims.ID == "" {
		t.Fatalf("jti = %q", claims.ID)
	}
	if claims.Device == "13" || claims.Device == "" {
		t.Fatalf("did = %q", claims.Device)
	}
}

func TestParseRejectsDecimalAndInvalidSubject(t *testing.T) {
	signer := testSigner(t)
	for _, subject := range []string{"42", "not-a-hashid"} {
		raw := signedSubject(t, subject, "also-not")
		if _, err := signer.Parse(raw); err == nil || !errors.Is(err, ErrInvalid) {
			t.Fatalf("subject %q err = %v", subject, err)
		}
	}
}

func TestParseExpired(t *testing.T) {
	signer := testSigner(t)
	now := time.Now()
	sub, err := hashid.ID[subjectKind](7).MarshalText()
	if err != nil {
		t.Fatal(err)
	}
	jti, err := hashid.ID[sessionKind](11).MarshalText()
	if err != nil {
		t.Fatal(err)
	}
	did, err := hashid.ID[deviceKind](13).MarshalText()
	if err != nil {
		t.Fatal(err)
	}
	claims := accessClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   string(sub),
			ID:        string(jti),
			Issuer:    "love",
			IssuedAt:  jwt.NewNumericDate(now.Add(-2 * time.Minute)),
			ExpiresAt: jwt.NewNumericDate(now.Add(-time.Minute)),
		},
		Device: string(did),
	}
	raw, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(strings.Repeat("k", 32)))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := signer.Parse(raw); !errors.Is(err, ErrExpired) {
		t.Fatalf("expired err = %v", err)
	}
}

func TestValidate(t *testing.T) {
	secret := strings.Repeat("k", 32)
	cases := []Config{
		{Secret: "short", Issuer: "love", AccessTTL: time.Minute, RefreshTTL: time.Hour},
		{Secret: secret, Issuer: "", AccessTTL: time.Minute, RefreshTTL: time.Hour},
		{Secret: secret, Issuer: "love", AccessTTL: 0, RefreshTTL: time.Hour},
		{Secret: secret, Issuer: "love", AccessTTL: time.Minute, RefreshTTL: 0},
	}
	for _, cfg := range cases {
		if err := cfg.Validate(); err == nil {
			t.Fatalf("Validate(%+v) accepted", cfg)
		}
	}
	if err := (Config{Secret: secret, Issuer: "love", AccessTTL: time.Minute, RefreshTTL: time.Hour}).Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestHashRefresh(t *testing.T) {
	plain, hash, err := NewRefresh()
	if err != nil {
		t.Fatal(err)
	}
	if HashRefresh(plain) != hash {
		t.Fatal("hash mismatch")
	}
}

func testSigner(t *testing.T) *Signer {
	t.Helper()
	cfg := Config{Secret: strings.Repeat("k", 32), Issuer: "love", AccessTTL: time.Minute, RefreshTTL: time.Hour}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	signer, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return signer
}

func signedSubject(t *testing.T, subject, jti string) string {
	t.Helper()
	now := time.Now()
	claims := jwt.RegisteredClaims{
		Subject:   subject,
		ID:        jti,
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

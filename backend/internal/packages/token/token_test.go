package token

import (
	"encoding/base64"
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
	raw, expires, err := signer.Sign(int64(7), int64(11))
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
	if got.UserID != 7 || got.SessionID != 11 {
		t.Fatalf("access = %+v", got)
	}
	if got.ExpiresAt.IsZero() {
		t.Fatal("missing expiry")
	}
	parser := jwt.NewParser()
	claims := &accessClaims{}
	tok, _, err := parser.ParseUnverified(raw, claims)
	if err != nil {
		t.Fatal(err)
	}
	if claims.Subject == "7" || claims.Subject == "" {
		t.Fatalf("subject = %q", claims.Subject)
	}
	if claims.Session == "11" || claims.Session == "" {
		t.Fatalf("sid = %q", claims.Session)
	}
	if kid, _ := tok.Header["kid"].(string); kid != "test" {
		t.Fatalf("kid = %q", kid)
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
	sid, err := hashid.ID[sessionKind](11).MarshalText()
	if err != nil {
		t.Fatal(err)
	}
	claims := accessClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   string(sub),
			Issuer:    "love",
			IssuedAt:  jwt.NewNumericDate(now.Add(-2 * time.Minute)),
			ExpiresAt: jwt.NewNumericDate(now.Add(-time.Minute)),
		},
		Session: string(sid),
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tok.Header["kid"] = "test"
	raw, err := tok.SignedString(testSecretBytes())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := signer.Parse(raw); !errors.Is(err, ErrExpired) {
		t.Fatalf("expired err = %v", err)
	}
}

func TestValidate(t *testing.T) {
	secret := testSecret()
	valid := Config{
		Keys: "test:" + secret, ActiveKID: "test", Issuer: "love",
		AccessTTL: time.Minute, RefreshTTL: time.Hour,
	}
	cases := []Config{
		{Keys: "test:c2hvcnQ=", ActiveKID: "test", Issuer: "love", AccessTTL: time.Minute, RefreshTTL: time.Hour},
		{Keys: valid.Keys, ActiveKID: "test", Issuer: "", AccessTTL: time.Minute, RefreshTTL: time.Hour},
		{Keys: valid.Keys, ActiveKID: "test", Issuer: "love", AccessTTL: 0, RefreshTTL: time.Hour},
		{Keys: valid.Keys, ActiveKID: "test", Issuer: "love", AccessTTL: time.Minute, RefreshTTL: 0},
		{Keys: valid.Keys, ActiveKID: "test", Issuer: "love", AccessTTL: time.Minute, RefreshTTL: time.Hour, RefreshReuseGrace: -time.Second},
		{Keys: "", ActiveKID: "test", Issuer: "love", AccessTTL: time.Minute, RefreshTTL: time.Hour},
		{Keys: valid.Keys, ActiveKID: "", Issuer: "love", AccessTTL: time.Minute, RefreshTTL: time.Hour},
		{Keys: valid.Keys, ActiveKID: "missing", Issuer: "love", AccessTTL: time.Minute, RefreshTTL: time.Hour},
		{Keys: "bad kid:" + secret, ActiveKID: "bad kid", Issuer: "love", AccessTTL: time.Minute, RefreshTTL: time.Hour},
		{Keys: "a:" + secret + ",a:" + secret, ActiveKID: "a", Issuer: "love", AccessTTL: time.Minute, RefreshTTL: time.Hour},
		{Keys: "test:not-base64", ActiveKID: "test", Issuer: "love", AccessTTL: time.Minute, RefreshTTL: time.Hour},
	}
	for _, cfg := range cases {
		if err := cfg.Validate(); err == nil {
			t.Fatalf("Validate(%+v) accepted", cfg)
		}
	}
	if err := valid.Validate(); err != nil {
		t.Fatal(err)
	}
	if err := (Config{
		Keys: valid.Keys, ActiveKID: "test", Issuer: "love",
		AccessTTL: time.Minute, RefreshTTL: time.Hour, RefreshReuseGrace: 0,
	}).Validate(); err != nil {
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

func TestKeyRotationKeepsOldKidUntilRemoved(t *testing.T) {
	keyA := testSecret()
	keyB := base64.StdEncoding.EncodeToString([]byte(strings.Repeat("b", 32)))
	signerA := mustSigner(t, Config{
		Keys: "a:" + keyA, ActiveKID: "a", Issuer: "love",
		AccessTTL: time.Minute, RefreshTTL: time.Hour,
	})
	raw, _, err := signerA.Sign(7, 11)
	if err != nil {
		t.Fatal(err)
	}

	both := mustSigner(t, Config{
		Keys: "a:" + keyA + ",b:" + keyB, ActiveKID: "b", Issuer: "love",
		AccessTTL: time.Minute, RefreshTTL: time.Hour,
	})
	if _, err := both.Parse(raw); err != nil {
		t.Fatalf("old kid while A remains: %v", err)
	}

	onlyB := mustSigner(t, Config{
		Keys: "b:" + keyB, ActiveKID: "b", Issuer: "love",
		AccessTTL: time.Minute, RefreshTTL: time.Hour,
	})
	if _, err := onlyB.Parse(raw); !errors.Is(err, ErrInvalid) {
		t.Fatalf("removed kid err = %v", err)
	}
}

func TestParseRejectsUnknownAndMissingKID(t *testing.T) {
	signer := testSigner(t)
	unknown := signedWithKID(t, "other", testSecretBytes())
	if _, err := signer.Parse(unknown); !errors.Is(err, ErrInvalid) {
		t.Fatalf("unknown kid err = %v", err)
	}
	missing := signedWithKID(t, "", testSecretBytes())
	if _, err := signer.Parse(missing); !errors.Is(err, ErrInvalid) {
		t.Fatalf("missing kid err = %v", err)
	}
}

func TestParseRejectsNoneAndHS512(t *testing.T) {
	signer := testSigner(t)
	none := signedWithMethod(t, jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType)
	if _, err := signer.Parse(none); !errors.Is(err, ErrInvalid) {
		t.Fatalf("alg none err = %v", err)
	}
	hs512 := signedWithMethod(t, jwt.SigningMethodHS512, testSecretBytes())
	if _, err := signer.Parse(hs512); !errors.Is(err, ErrInvalid) {
		t.Fatalf("hs512 err = %v", err)
	}
}

func testSigner(t *testing.T) *Signer {
	t.Helper()
	return mustSigner(t, Config{
		Keys: "test:" + testSecret(), ActiveKID: "test", Issuer: "love",
		AccessTTL: time.Minute, RefreshTTL: time.Hour, RefreshReuseGrace: 10 * time.Second,
	})
}

func mustSigner(t *testing.T, cfg Config) *Signer {
	t.Helper()
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	signer, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return signer
}

func testSecret() string {
	return base64.StdEncoding.EncodeToString(testSecretBytes())
}

func testSecretBytes() []byte {
	return []byte(strings.Repeat("k", 32))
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
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tok.Header["kid"] = "test"
	raw, err := tok.SignedString(testSecretBytes())
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func signedWithKID(t *testing.T, kid string, secret []byte) string {
	t.Helper()
	now := time.Now()
	sub, err := hashid.ID[subjectKind](7).MarshalText()
	if err != nil {
		t.Fatal(err)
	}
	sid, err := hashid.ID[sessionKind](11).MarshalText()
	if err != nil {
		t.Fatal(err)
	}
	claims := accessClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   string(sub),
			Issuer:    "love",
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Minute)),
		},
		Session: string(sid),
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	if kid != "" {
		tok.Header["kid"] = kid
	}
	raw, err := tok.SignedString(secret)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func signedWithMethod(t *testing.T, method jwt.SigningMethod, key any) string {
	t.Helper()
	now := time.Now()
	sub, err := hashid.ID[subjectKind](7).MarshalText()
	if err != nil {
		t.Fatal(err)
	}
	sid, err := hashid.ID[sessionKind](11).MarshalText()
	if err != nil {
		t.Fatal(err)
	}
	claims := accessClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   string(sub),
			Issuer:    "love",
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Minute)),
		},
		Session: string(sid),
	}
	tok := jwt.NewWithClaims(method, claims)
	tok.Header["kid"] = "test"
	raw, err := tok.SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

package token

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/hashid"
	"github.com/golang-jwt/jwt/v5"
)

type subjectKind struct{}
type subjectID = hashid.ID[subjectKind]

// Signer issues and checks HMAC access tokens.
type Signer struct {
	secret    []byte
	issuer    string
	accessTTL time.Duration
}

func New(cfg Config) (*Signer, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &Signer{
		secret:    []byte(cfg.Secret),
		issuer:    cfg.Issuer,
		accessTTL: cfg.AccessTTL,
	}, nil
}

// Sign returns an access token for userID and the time it expires.
func (s *Signer) Sign(userID int64) (string, time.Time, error) {
	sub, err := subjectID(userID).MarshalText()
	if err != nil {
		return "", time.Time{}, fmt.Errorf("token: subject: %w", err)
	}
	now := time.Now()
	expiresAt := now.Add(s.accessTTL)
	claims := jwt.RegisteredClaims{
		Subject:   string(sub),
		Issuer:    s.issuer,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(expiresAt),
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.secret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("token: sign: %w", err)
	}
	return signed, expiresAt, nil
}

// Parse checks the signature, issuer, and expiry, and returns the user id.
func (s *Signer) Parse(raw string) (int64, error) {
	parsed, err := jwt.ParseWithClaims(raw, &jwt.RegisteredClaims{}, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("token: unexpected signing method")
		}
		return s.secret, nil
	}, jwt.WithIssuer(s.issuer), jwt.WithExpirationRequired())
	if err != nil {
		return 0, fmt.Errorf("token: parse: %w", err)
	}
	claims, ok := parsed.Claims.(*jwt.RegisteredClaims)
	if !ok || !parsed.Valid {
		return 0, fmt.Errorf("token: invalid claims")
	}
	var userID subjectID
	if err := userID.UnmarshalParam(claims.Subject); err != nil {
		return 0, fmt.Errorf("token: subject: %w", err)
	}
	return userID.Int64(), nil
}

// NewRefresh returns a random refresh token and the SHA-256 hex stored in tokens.token_hash.
func NewRefresh() (plain string, hash string, err error) {
	var raw [32]byte
	if _, err = rand.Read(raw[:]); err != nil {
		return "", "", fmt.Errorf("token: refresh: %w", err)
	}
	plain = hex.EncodeToString(raw[:])
	sum := sha256.Sum256([]byte(plain))
	return plain, hex.EncodeToString(sum[:]), nil
}

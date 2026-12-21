package token

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/hashid"
	"github.com/golang-jwt/jwt/v5"
)

// ErrExpired is a signed token whose expiry has passed.
var ErrExpired = errors.New("token: expired")

// ErrInvalid is a token that failed signature, issuer, or claim checks.
var ErrInvalid = errors.New("token: invalid")

type subjectKind struct{}
type subjectID = hashid.ID[subjectKind]

type sessionKind struct{}
type sessionID = hashid.ID[sessionKind]

type deviceKind struct{}
type deviceID = hashid.ID[deviceKind]

// Access is a parsed access token.
type Access struct {
	UserID    int64
	SessionID int64
	DeviceID  int64
	ExpiresAt time.Time
}

type accessClaims struct {
	jwt.RegisteredClaims
	Device string `json:"did"`
}

// Signer issues and checks HMAC access tokens.
type Signer struct {
	secret     []byte
	issuer     string
	accessTTL  time.Duration
	refreshTTL time.Duration
}

func New(cfg Config) (*Signer, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &Signer{
		secret:     []byte(cfg.Secret),
		issuer:     cfg.Issuer,
		accessTTL:  cfg.AccessTTL,
		refreshTTL: cfg.RefreshTTL,
	}, nil
}

// RefreshTTL is the configured refresh-token lifetime.
func (s *Signer) RefreshTTL() time.Duration {
	return s.refreshTTL
}

// Sign returns an access token for userID, sessionID, and deviceID, and the time it expires.
func (s *Signer) Sign(userID, sessionIDRaw, deviceIDRaw int64) (string, time.Time, error) {
	sub, err := subjectID(userID).MarshalText()
	if err != nil {
		return "", time.Time{}, fmt.Errorf("token: subject: %w", err)
	}
	jti, err := sessionID(sessionIDRaw).MarshalText()
	if err != nil {
		return "", time.Time{}, fmt.Errorf("token: session: %w", err)
	}
	did, err := deviceID(deviceIDRaw).MarshalText()
	if err != nil {
		return "", time.Time{}, fmt.Errorf("token: device: %w", err)
	}
	now := time.Now()
	expiresAt := now.Add(s.accessTTL)
	claims := accessClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   string(sub),
			ID:        string(jti),
			Issuer:    s.issuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
		Device: string(did),
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.secret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("token: sign: %w", err)
	}
	return signed, expiresAt, nil
}

// Parse checks the signature, issuer, and expiry, and returns the access claims.
func (s *Signer) Parse(raw string) (Access, error) {
	parsed, err := jwt.ParseWithClaims(raw, &accessClaims{}, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("token: unexpected signing method")
		}
		return s.secret, nil
	}, jwt.WithIssuer(s.issuer), jwt.WithExpirationRequired())
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return Access{}, fmt.Errorf("%w: %w", ErrExpired, err)
		}
		return Access{}, fmt.Errorf("%w: %w", ErrInvalid, err)
	}
	claims, ok := parsed.Claims.(*accessClaims)
	if !ok || !parsed.Valid {
		return Access{}, ErrInvalid
	}
	var userID subjectID
	if err := userID.UnmarshalParam(claims.Subject); err != nil {
		return Access{}, fmt.Errorf("%w: subject: %w", ErrInvalid, err)
	}
	var sid sessionID
	if err := sid.UnmarshalParam(claims.ID); err != nil {
		return Access{}, fmt.Errorf("%w: session: %w", ErrInvalid, err)
	}
	var did deviceID
	if err := did.UnmarshalParam(claims.Device); err != nil {
		return Access{}, fmt.Errorf("%w: device: %w", ErrInvalid, err)
	}
	expiresAt := time.Time{}
	if claims.ExpiresAt != nil {
		expiresAt = claims.ExpiresAt.Time
	}
	return Access{
		UserID:    userID.Int64(),
		SessionID: sid.Int64(),
		DeviceID:  did.Int64(),
		ExpiresAt: expiresAt,
	}, nil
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

// HashRefresh returns the SHA-256 hex of a presented refresh token.
func HashRefresh(plain string) string {
	sum := sha256.Sum256([]byte(plain))
	return hex.EncodeToString(sum[:])
}

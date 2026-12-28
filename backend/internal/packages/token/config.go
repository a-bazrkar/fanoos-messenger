package token

import (
	"encoding/base64"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

var kidPattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// Config controls access-token signing. Callers fill it; this package does not read the environment.
type Config struct {
	Keys              string
	ActiveKID         string
	Issuer            string
	AccessTTL         time.Duration
	RefreshTTL        time.Duration
	RefreshReuseGrace time.Duration
}

// Validate rejects settings that would make tokens unsafe or unusable.
func (c Config) Validate() error {
	_, err := c.parseAndValidate()
	return err
}

func (c Config) parseAndValidate() (map[string][]byte, error) {
	keys, err := parseKeys(c.Keys)
	if err != nil {
		return nil, err
	}
	if c.ActiveKID == "" {
		return nil, errors.New("token: ActiveKID is required")
	}
	if !kidPattern.MatchString(c.ActiveKID) {
		return nil, fmt.Errorf("token: ActiveKID %q is invalid", c.ActiveKID)
	}
	if _, ok := keys[c.ActiveKID]; !ok {
		return nil, fmt.Errorf("token: ActiveKID %q is not in Keys", c.ActiveKID)
	}
	if c.Issuer == "" {
		return nil, errors.New("token: Issuer is required")
	}
	if c.AccessTTL <= 0 {
		return nil, errors.New("token: AccessTTL must be positive")
	}
	if c.RefreshTTL <= 0 {
		return nil, errors.New("token: RefreshTTL must be positive")
	}
	if c.RefreshReuseGrace < 0 {
		return nil, errors.New("token: RefreshReuseGrace must not be negative")
	}
	return keys, nil
}

func parseKeys(raw string) (map[string][]byte, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, errors.New("token: Keys is required")
	}
	keys := make(map[string][]byte)
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			return nil, errors.New("token: Keys contains an empty pair")
		}
		kid, secret, ok := strings.Cut(part, ":")
		if !ok {
			return nil, fmt.Errorf("token: key %q must be kid:secret", part)
		}
		kid = strings.TrimSpace(kid)
		secret = strings.TrimSpace(secret)
		if kid == "" {
			return nil, errors.New("token: kid is required")
		}
		if !kidPattern.MatchString(kid) {
			return nil, fmt.Errorf("token: kid %q is invalid", kid)
		}
		if _, exists := keys[kid]; exists {
			return nil, fmt.Errorf("token: duplicate kid %q", kid)
		}
		decoded, err := base64.StdEncoding.DecodeString(secret)
		if err != nil {
			return nil, fmt.Errorf("token: key %q secret must be base64", kid)
		}
		if len(decoded) < 32 {
			return nil, fmt.Errorf("token: key %q secret must be at least 32 bytes", kid)
		}
		keys[kid] = decoded
	}
	return keys, nil
}

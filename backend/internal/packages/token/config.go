package token

import (
	"errors"
	"time"
)

// Config controls access-token signing. Callers fill it; this package does not read the environment.
type Config struct {
	Secret     string
	Issuer     string
	AccessTTL  time.Duration
	RefreshTTL time.Duration
}

// Validate rejects settings that would make tokens unsafe or unusable.
func (c Config) Validate() error {
	if len(c.Secret) < 32 {
		return errors.New("token: Secret must be at least 32 bytes")
	}
	if c.Issuer == "" {
		return errors.New("token: Issuer is required")
	}
	if c.AccessTTL <= 0 {
		return errors.New("token: AccessTTL must be positive")
	}
	if c.RefreshTTL <= 0 {
		return errors.New("token: RefreshTTL must be positive")
	}
	return nil
}

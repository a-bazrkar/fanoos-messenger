package cache

import (
	"errors"
	"time"
)

// Config is lookup-cache size and expiry. Callers fill it; this package does not read the environment.
type Config struct {
	MaxSize int
	TTL     time.Duration // 0 = no expiry
}

// Validate rejects a zero MaxSize (unbounded) and a negative TTL.
func (c Config) Validate() error {
	if c.MaxSize <= 0 {
		return errors.New("cache: MaxSize must be > 0")
	}
	if c.TTL < 0 {
		return errors.New("cache: TTL must be >= 0")
	}
	return nil
}

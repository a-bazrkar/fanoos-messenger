package subscription

import "errors"

// Config controls per-connection subscription limits. Callers fill it; this package does not read the environment.
type Config struct {
	MaxPerConn int
}

// Validate rejects a zero or negative MaxPerConn.
func (c Config) Validate() error {
	if c.MaxPerConn <= 0 {
		return errors.New("subscription: MaxPerConn must be > 0")
	}
	return nil
}

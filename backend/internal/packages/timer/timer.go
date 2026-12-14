package timer

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"time"
)

// Millis is a Unix timestamp in milliseconds (since 1970 UTC).
type Millis int64

// Add returns m shifted by d, truncated to milliseconds.
func (m Millis) Add(d time.Duration) Millis {
	return m + Millis(d.Milliseconds())
}

// Sub returns the duration from o to m.
func (m Millis) Sub(o Millis) time.Duration {
	return time.Duration(m-o) * time.Millisecond
}

// Time returns the instant for m.
func (m Millis) Time() time.Time {
	return time.UnixMilli(int64(m))
}

// Value stores the raw millisecond count in SQLite.
func (m Millis) Value() (driver.Value, error) {
	return int64(m), nil
}

// Scan reads an integer column into the timestamp.
func (m *Millis) Scan(src any) error {
	if m == nil {
		return errors.New("timer: scan into nil")
	}
	if src == nil {
		*m = 0
		return nil
	}
	switch v := src.(type) {
	case int64:
		*m = Millis(v)
	case int32:
		*m = Millis(v)
	case int:
		*m = Millis(v)
	case uint64:
		*m = Millis(v)
	default:
		return fmt.Errorf("timer: cannot scan %T", src)
	}
	return nil
}

// Timer stamps SQLite INTEGER columns. Now returns UTC unix milliseconds.
type Timer struct{}

func New() *Timer {
	return &Timer{}
}

func (t *Timer) Now() Millis {
	return Millis(time.Now().UTC().UnixMilli())
}

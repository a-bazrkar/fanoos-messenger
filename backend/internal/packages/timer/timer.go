package timer

import (
	"time"
)

// Millis is a Unix timestamp in milliseconds (since 1970 UTC).
type Millis int64

// Add returns m shifted by d, truncated to milliseconds.
func (m Millis) Add(d time.Duration) Millis {
	return m + Millis(d.Milliseconds())
}

// Sub returns the duration from o to m.
// Very large differences saturate at the time.Duration limits via time.Time.Sub.
func (m Millis) Sub(o Millis) time.Duration {
	return m.Time().Sub(o.Time())
}

// Time returns the instant for m.
func (m Millis) Time() time.Time {
	return time.UnixMilli(int64(m))
}

// Timer is the application clock. It returns and converts Millis timestamps.
type Timer struct{}

func New() *Timer {
	return &Timer{}
}

// FromTime converts t to Millis, truncating below a millisecond.
// The zero time.Time does not become 0, so convert only times that are set.
func (*Timer) FromTime(t time.Time) Millis {
	return Millis(t.UnixMilli())
}

func (t *Timer) Now() Millis {
	return t.FromTime(time.Now())
}

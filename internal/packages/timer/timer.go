package timer

import "time"

// Timer stamps SQLite INTEGER columns. Now returns UTC unix milliseconds.
type Timer struct{}

func New() *Timer {
	return &Timer{}
}

func (t *Timer) Now() int64 {
	return time.Now().UTC().UnixMilli()
}

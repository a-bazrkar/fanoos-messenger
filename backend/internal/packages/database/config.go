package database

import "time"

// Config selects the SQLite file and pool. Callers fill it; this package does not read the environment.
type Config struct {
	Path          string
	MaxOpenConns  int
	MaxIdleConns  int
	BusyTimeout   time.Duration
	SlowThreshold time.Duration // queries slower than this are logged; required
	LogLevel      LogLevel      // LogLevel is used when Debug is off.
	Debug         bool          // Debug logs every query with its values. Do not use with real user data.
}

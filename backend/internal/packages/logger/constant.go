package logger

// Level is a log severity. Callers pass these to WithLevel.
type Level string

const (
	Debug Level = "debug"
	Info  Level = "info"
	Warn  Level = "warn"
	Error Level = "error"
)

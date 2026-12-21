package constant

import "time"

const (
	ReadHeaderTimeout = 10 * time.Second
	ShutdownTimeout   = 5 * time.Second
)

const (
	PageDefaultLimit = 50
	PageMaxLimit     = 100
)

const MaxActiveSessions = 10

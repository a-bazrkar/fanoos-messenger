package constant

import "time"

const (
	ReadHeaderTimeout = 10 * time.Second
	ShutdownTimeout   = 5 * time.Second
)

const (
	SessionDenyPruneInterval = time.Minute
	SessionDenyPruneSlack    = time.Minute
)

const (
	PageDefaultLimit = 50
	PageMaxLimit     = 100
)

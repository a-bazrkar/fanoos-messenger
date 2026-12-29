package constant

import "time"

const (
	ReadHeaderTimeout = 10 * time.Second
	ShutdownTimeout   = 5 * time.Second
)

const (
	RevokedSlack = time.Minute
)

const (
	MembersCacheMaxSize = 10000
	MembersCacheTTL     = 30 * time.Minute
)

const (
	PageDefaultLimit = 50
	PageMaxLimit     = 100
)

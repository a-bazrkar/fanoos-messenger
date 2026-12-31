package constant

import "time"

const RevokedSlack = time.Minute

type RefreshReuseAction int

const (
	RefreshReuseGrace RefreshReuseAction = iota
	RefreshReuseReject
	RefreshReuseRevoke
)

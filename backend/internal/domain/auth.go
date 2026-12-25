package domain

import "github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"

// IssuedSession is the token row written for register, login, or refresh.
type IssuedSession struct {
	SessionID id.RefreshToken
	DeviceID  id.Device
	Plain     string
	Evicted   []id.Device
}

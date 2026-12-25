package domain

import "github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"

// IssuedSession is the session and refresh token written for register, login, or refresh.
type IssuedSession struct {
	SessionID id.Session
	TokenID   id.RefreshToken
	Plain     string
	Revoked   []id.Session
}

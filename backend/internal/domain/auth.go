package domain

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
)

// IssuedSession is the session and refresh token written for register, login, or refresh.
type IssuedSession struct {
	SessionID id.Session
	Plain     string
	Revoked   []id.Session
}

// SessionRotation is the conditional refresh-hash write for one session.
type SessionRotation struct {
	SessionID  id.Session
	OldHash    string
	NewHash    string
	ExpiresAt  timer.Millis
	RotatedAt  timer.Millis
	LastSeenAt timer.Millis
	UserAgent  *string
	IP         *string
	Country    *string
	City       *string
	SetIP      bool
	SetCountry bool
	SetCity    bool
}

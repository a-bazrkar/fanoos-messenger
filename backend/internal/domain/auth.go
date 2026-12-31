package domain

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
)

// IssuedSession is the session and refresh token written for register, login, or refresh.
type IssuedSession struct {
	SessionID id.Session
	Plain     string
	Revoked   *id.Session
}

// SessionTokenRotation is the conditional refresh-hash write for one session token.
type SessionTokenRotation struct {
	SessionID id.Session
	OldHash   string
	NewHash   string
	ExpiresAt timer.Millis
	RotatedAt timer.Millis
}

// SessionActivity updates last-seen and optional location fields on a session.
type SessionActivity struct {
	SessionID  id.Session
	LastSeenAt timer.Millis
	UserAgent  *string
	IP         *string
	Country    *string
	City       *string
	SetIP      bool
	SetCountry bool
	SetCity    bool
}

// LocationMetadata is the policy-filtered IP, country, and city snapshot written on session rows and logs.
type LocationMetadata struct {
	IP      *string
	Country *string
	City    *string
}

// ExpiredSession is an unrevoked session whose refresh token has expired.
type ExpiredSession struct {
	Session   model.UserSession
	TokenHash string
	ExpiresAt timer.Millis
}

// RefreshResult is the outcome of rotating a live session or handling a refresh replay.
type RefreshResult struct {
	User    model.User
	Session model.UserSession
	Plain   string
	Reused  bool
	Revoked *id.Session
}

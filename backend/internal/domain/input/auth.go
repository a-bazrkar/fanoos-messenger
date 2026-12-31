package input

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
)

// Client is the device and network metadata stored with a session.
type Client struct {
	SessionKey string
	Name       string
	UserAgent  string
	Platform   string
	AppVersion string
	IP         string
}

// Register creates an account and the first session.
type Register struct {
	Username    string
	Email       string
	Password    string
	DisplayName string
	Client
}

// Login starts a session for an existing account.
type Login struct {
	Login    string // username or email
	Password string
	Client
}

// Refresh rotates a refresh token.
type Refresh struct {
	RefreshToken string
	UserAgent    string
	IP           string
}

// ChangePassword updates the password and revokes other sessions.
type ChangePassword struct {
	UserID          id.User
	SessionID       id.Session
	CurrentPassword string
	NewPassword     string
}

// LogoutSession revokes one session.
type LogoutSession struct {
	UserID    id.User
	SessionID id.Session
	TargetID  id.Session
}

// Authenticate checks a presented access token.
type Authenticate struct {
	AccessToken string
}

// ListLoginSessions lists active sessions after verifying credentials.
type ListLoginSessions struct {
	Login    string
	Password string
}

// LogoutLoginSession revokes one session after verifying credentials.
type LogoutLoginSession struct {
	Login    string
	Password string
	TargetID id.Session
}

// UpdateSettings patches the authenticated user's settings.
type UpdateSettings struct {
	UserID                   id.User
	PresenceMode             *constant.PresenceMode
	PresenceVisibility       *constant.Visibility
	LastSeenVisibility       *constant.Visibility
	WhoCanMessage            *constant.WhoCanMessage
	WhoCanSendFriendRequests *constant.WhoCanSendFriendRequests
	WhoCanAddToGroups        *constant.WhoCanAddToGroups
}

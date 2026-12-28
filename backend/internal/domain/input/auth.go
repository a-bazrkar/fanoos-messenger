package input

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
)

// Register creates an account and the first session.
type Register struct {
	Username        string
	Email           string
	Password        string
	DisplayName     string
	InstallationKey string
	Name            string
	UserAgent       string
	Platform        string
	AppVersion      string
	IP              string
}

// Login starts a session for an existing account.
type Login struct {
	Login           string // username or email
	Password        string
	InstallationKey string
	Name            string
	UserAgent       string
	Platform        string
	AppVersion      string
	IP              string
}

// Refresh rotates a refresh token.
type Refresh struct {
	RefreshToken string
	UserAgent    string
	IP           string
}

// Logout revokes the current session.
type Logout struct {
	UserID    id.User
	SessionID id.Session
}

// LogoutAll revokes every session for the user.
type LogoutAll struct {
	UserID id.User
}

// Me loads the authenticated account.
type Me struct {
	UserID id.User
}

// ChangePassword updates the password and revokes other sessions.
type ChangePassword struct {
	UserID          id.User
	SessionID       id.Session
	CurrentPassword string
	NewPassword     string
}

// ListSessions lists active sessions for the user.
type ListSessions struct {
	UserID    id.User
	SessionID id.Session
}

// LogoutSession revokes one session.
type LogoutSession struct {
	UserID    id.User
	SessionID id.Session
	TargetID  id.Session
}

// LogoutOtherSessions revokes every session except the current one.
type LogoutOtherSessions struct {
	UserID    id.User
	SessionID id.Session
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

// GetSettings loads the authenticated user's settings.
type GetSettings struct {
	UserID id.User
}

// UpdateSettings patches the authenticated user's settings.
type UpdateSettings struct {
	UserID              id.User
	PresenceMode        *constant.PresenceMode
	PresenceVisibility  *constant.Visibility
	LastSeenVisibility  *constant.Visibility
	WhoCanMessage       *constant.WhoCanMessage
	WhoCanFriendRequest *constant.WhoCanFriendRequest
	WhoCanAddToGroups   *constant.WhoCanAddToGroups
}

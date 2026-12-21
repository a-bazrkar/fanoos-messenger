package input

import "github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"

// Register creates an account and the first session.
type Register struct {
	Username    string
	Email       string
	Password    string
	DisplayName string
	DeviceID    string
	DeviceName  string
	UserAgent   string
	IP          string
}

// Login starts a session for an existing account.
type Login struct {
	Login      string
	Password   string
	DeviceID   string
	DeviceName string
	UserAgent  string
	IP         string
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
	SessionID id.RefreshToken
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
	SessionID       id.RefreshToken
	CurrentPassword string
	NewPassword     string
}

// ListSessions lists active sessions for the user.
type ListSessions struct {
	UserID   id.User
	DeviceID id.Device
}

// LogoutSession revokes one other session.
type LogoutSession struct {
	UserID   id.User
	DeviceID id.Device
	TargetID id.Device
}

// LogoutOtherSessions revokes every session except the current one.
type LogoutOtherSessions struct {
	UserID    id.User
	SessionID id.RefreshToken
}

// Authenticate checks a presented access token.
type Authenticate struct {
	AccessToken string
}

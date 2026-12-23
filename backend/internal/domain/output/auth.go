package output

import (
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
)

// Auth is a successful register, login, or refresh.
type Auth struct {
	AccessToken  string
	RefreshToken string
	ExpiresAt    time.Time
	User         model.User
	SessionID    id.RefreshToken
	Status       string
	LastSeenAt   *timer.Millis
}

// Account is the authenticated user's own profile plus live presence.
type Account struct {
	User       model.User
	Status     string
	LastSeenAt *timer.Millis
}

// Session is one device that still has an active refresh token.
type Session struct {
	Device  model.UserDevice
	Current bool
}

// Identity is a verified access token.
type Identity struct {
	UserID    id.User
	SessionID id.RefreshToken
	DeviceID  id.Device
	ExpiresAt time.Time
}

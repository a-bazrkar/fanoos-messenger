package output

import (
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
)

// Auth is a successful register, login, or refresh.
type Auth struct {
	AccessToken  string
	RefreshToken string
	ExpiresAt    time.Time
	User         model.User
	SessionID    id.RefreshToken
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

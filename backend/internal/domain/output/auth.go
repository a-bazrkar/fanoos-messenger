package output

import (
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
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
	SessionID    id.Session
	Status       constant.PresenceMode
	LastSeenAt   *timer.Millis
}

// Account is the authenticated user's own profile plus live presence.
type Account struct {
	User       model.User
	Status     constant.PresenceMode
	LastSeenAt *timer.Millis
}

// Session is one active client session.
type Session struct {
	Session model.UserSession
	Current bool
}

// SessionCountLimitItem is one active session listed when login hits the session cap.
type SessionCountLimitItem struct {
	ID         id.Session   `json:"id"`
	Name       *string      `json:"name"`
	LastSeenAt timer.Millis `json:"last_seen_at"`
	CreatedAt  timer.Millis `json:"created_at"`
}

// Identity is a verified access token.
type Identity struct {
	UserID    id.User
	SessionID id.Session
	ExpiresAt time.Time
}

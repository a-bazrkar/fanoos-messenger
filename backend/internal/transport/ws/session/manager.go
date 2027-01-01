package session

import (
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/websocket"
)

// Manager tracks live websocket sessions through the hub.
type Manager struct {
	hub *websocket.Hub
}

// NewManager returns a session manager backed by hub.
func NewManager(hub *websocket.Hub) *Manager {
	return &Manager{hub: hub}
}

// Disconnect closes every open socket for user.
func (m *Manager) Disconnect(user id.User) {
	m.hub.KickUser(websocket.UserID(user))
}

// DisconnectSession closes every open socket for user on session.
func (m *Manager) DisconnectSession(user id.User, session id.Session) {
	m.hub.KickSession(websocket.UserID(user), websocket.SessionID(session.Int64()))
}

// IsOnline reports whether user has at least one open socket on this process.
func (m *Manager) IsOnline(user id.User) bool {
	return m.hub.IsOnline(websocket.UserID(user))
}

// ConnCount returns how many open sockets this process holds for user.
func (m *Manager) ConnCount(user id.User) int {
	return m.hub.UserConnCount(websocket.UserID(user))
}

// HasConn reports whether connID is currently open for user on this process.
func (m *Manager) HasConn(user id.User, connID string) bool {
	return m.hub.HasConn(websocket.UserID(user), connID)
}

// CheckOnlineStatus reports whether each user is online.
func (m *Manager) CheckOnlineStatus(users []id.User) map[id.User]bool {
	statuses := make(map[id.User]bool)
	for _, user := range users {
		statuses[user] = m.IsOnline(user)
	}
	return statuses
}

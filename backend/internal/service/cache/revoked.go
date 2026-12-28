package cache

import (
	"sync"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
)

// Revoked is an in-memory set of recently revoked session ids.
type Revoked struct {
	mu sync.RWMutex
	m  map[id.Session]timer.Millis
}

// NewRevoked returns an empty revoked-session set.
func NewRevoked() *Revoked {
	return &Revoked{m: map[id.Session]timer.Millis{}}
}

// Add records ids as revoked at at.
func (c *Revoked) Add(ids []id.Session, at timer.Millis) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, sessionID := range ids {
		c.m[sessionID] = at
	}
}

// Has reports whether sessionID is in the deny set.
func (c *Revoked) Has(sessionID id.Session) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	_, ok := c.m[sessionID]
	return ok
}

// Prune drops entries revoked before before.
func (c *Revoked) Prune(before timer.Millis) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for sessionID, at := range c.m {
		if at < before {
			delete(c.m, sessionID)
		}
	}
}

// Rebuild replaces the set with rows revoked at each row's revoked_at.
func (c *Revoked) Rebuild(rows []model.UserSession) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m = make(map[id.Session]timer.Millis, len(rows))
	for _, row := range rows {
		c.m[row.ID] = *row.RevokedAt
	}
}

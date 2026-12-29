package cache

import (
	"time"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/model"
	pkgcache "github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/cache"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
)

// Revoked is an in-memory set of recently revoked session ids.
type Revoked struct {
	set       *pkgcache.Set[id.Session]
	accessTTL time.Duration
	now       func() timer.Millis
}

// NewRevoked returns an empty revoked-session set.
func NewRevoked(accessTTL time.Duration, now func() timer.Millis) *Revoked {
	return &Revoked{set: pkgcache.NewSet[id.Session](), accessTTL: accessTTL, now: now}
}

// Add records ids as revoked at at.
func (c *Revoked) Add(ids []id.Session, at timer.Millis) {
	ttl := at.Add(c.accessTTL + constant.RevokedSlack).Sub(c.now())
	if ttl <= 0 {
		return
	}
	for _, sessionID := range ids {
		c.set.Add(sessionID, ttl)
	}
}

// Has reports whether sessionID is in the deny set.
func (c *Revoked) Has(sessionID id.Session) bool {
	return c.set.Has(sessionID)
}

// Rebuild adds each row at its RevokedAt.
func (c *Revoked) Rebuild(rows []model.UserSession) {
	for _, row := range rows {
		c.Add([]id.Session{row.ID}, *row.RevokedAt)
	}
}

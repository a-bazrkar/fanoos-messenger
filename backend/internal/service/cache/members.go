package cache

import (
	"context"
	"slices"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/constant"
	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
	pkgcache "github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/cache"
)

// MemberRepository loads the active member user ids of a conversation.
type MemberRepository interface {
	ActiveUserIDs(ctx context.Context, conv id.Conversation) ([]id.User, error)
}

// Members caches active conversation members for a single process.
// Call Invalidate after the commit that changes membership, never inside a transaction.
// Never call Get inside a transaction.
//
// TODO(multi-instance): broadcast invalidations over the bus
type Members struct {
	cache *pkgcache.Cache[id.Conversation, []id.User]
	repo  MemberRepository
}

// NewMembers returns a member cache backed by repo.
func NewMembers(repo MemberRepository) *Members {
	m := &Members{repo: repo}
	m.cache = pkgcache.New(pkgcache.Options[id.Conversation, []id.User]{
		MaxSize: constant.MembersCacheMaxSize,
		TTL:     constant.MembersCacheTTL,
		Load: func(ctx context.Context, conv id.Conversation) ([]id.User, error) {
			users, err := m.repo.ActiveUserIDs(ctx, conv)
			if err != nil {
				return nil, err
			}
			return slices.Clone(users), nil
		},
		ShouldStore: func(users []id.User) bool { return len(users) > 0 },
	})
	return m
}

// Get returns the active member user ids for conv.
// The returned slice is a clone. An empty list is not stored.
func (c *Members) Get(ctx context.Context, conv id.Conversation) ([]id.User, error) {
	users, err := c.cache.Get(ctx, conv)
	if err != nil {
		return nil, err
	}
	return slices.Clone(users), nil
}

// Invalidate drops the cached member list for conv.
func (c *Members) Invalidate(conv id.Conversation) {
	c.cache.Delete(conv)
}

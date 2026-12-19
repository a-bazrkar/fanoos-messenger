package cache

import (
	"context"
	"slices"
	"sync"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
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
// and add a short expiry.
type Members struct {
	mu   sync.RWMutex
	m    map[id.Conversation][]id.User
	repo MemberRepository
}

// NewMembers returns an empty member cache backed by repo.
func NewMembers(repo MemberRepository) *Members {
	return &Members{
		m:    map[id.Conversation][]id.User{},
		repo: repo,
	}
}

// Get returns the active member user ids for conv.
// The returned slice is a clone. An empty list is not stored.
func (c *Members) Get(ctx context.Context, conv id.Conversation) ([]id.User, error) {
	c.mu.RLock()
	if users, ok := c.m[conv]; ok {
		cloned := slices.Clone(users)
		c.mu.RUnlock()
		return cloned, nil
	}
	c.mu.RUnlock()

	c.mu.Lock()
	defer c.mu.Unlock()
	if users, ok := c.m[conv]; ok {
		return slices.Clone(users), nil
	}
	users, err := c.repo.ActiveUserIDs(ctx, conv)
	if err != nil {
		return nil, err
	}
	if len(users) == 0 {
		return slices.Clone(users), nil
	}
	c.m[conv] = slices.Clone(users)
	return slices.Clone(users), nil
}

// Invalidate drops the cached member list for conv.
func (c *Members) Invalidate(conv id.Conversation) {
	c.mu.Lock()
	delete(c.m, conv)
	c.mu.Unlock()
}

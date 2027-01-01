package cache

import (
	"errors"
	"sync"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
)

// ErrPresenceSubLimit reports that a connection exceeded its maximum watched user count.
var ErrPresenceSubLimit = errors.New("presence subscription limit exceeded")

const presenceShardCount = 64

// Presence tracks live per-connection presence subscriptions for a single process.
// Subscriptions are active state (never evicted by LRU or TTL) and are removed on disconnect.
//
// Lock order: connShard.mu -> targetShard.mu, connShard.mu -> isAlive.
// Subscribers only takes targetShard.mu.RLock and never touches connShard.
//
// TODO(multi-instance): fan out presence events and subscriptions across instances over the bus.
type Presence struct {
	maxPerConn int
	conns      [presenceShardCount]presenceConnShard
	targets    [presenceShardCount]presenceTargetShard
}

type presenceConnShard struct {
	mu     sync.Mutex
	byConn map[string]*presenceConnEntry
}

type presenceConnEntry struct {
	viewer  id.User
	targets map[id.User]struct{}
}

type presenceTargetShard struct {
	mu       sync.RWMutex
	byTarget map[id.User]map[string]id.User
}

// NewPresence returns a sharded presence subscription registry with a per-connection target cap.
func NewPresence(maxPerConn int) *Presence {
	if maxPerConn <= 0 {
		panic("cache: maxPerConn must be > 0")
	}
	p := &Presence{maxPerConn: maxPerConn}
	for i := range presenceShardCount {
		p.conns[i].byConn = make(map[string]*presenceConnEntry)
		p.targets[i].byTarget = make(map[id.User]map[string]id.User)
	}
	return p
}

// MaxPerConn returns the maximum number of targets a single connection may watch.
func (p *Presence) MaxPerConn() int {
	return p.maxPerConn
}

// Subscribe adds targets to connID's watch list and returns the connection's active watch count.
// Duplicate, zero, and self targets are ignored. If isAlive is non-nil and returns false while
// holding the connection shard lock, Subscribe is a no-op so a late handler cannot leak state
// after a concurrent disconnect.
func (p *Presence) Subscribe(connID string, viewer id.User, targets []id.User, isAlive func() bool) (int, error) {
	if connID == "" || viewer == 0 {
		return 0, nil
	}
	if len(targets) > p.maxPerConn {
		return 0, ErrPresenceSubLimit
	}

	cs := p.connShard(connID)
	cs.mu.Lock()
	defer cs.mu.Unlock()

	if isAlive != nil && !isAlive() {
		return 0, nil
	}

	entry := cs.byConn[connID]
	currentCount := 0
	if entry != nil {
		currentCount = len(entry.targets)
	}

	var toAdd []id.User
	var batchSeen map[id.User]struct{}
	if len(targets) > 1 {
		batchSeen = make(map[id.User]struct{}, len(targets))
	}
	for _, target := range targets {
		if target == 0 || target == viewer {
			continue
		}
		if entry != nil {
			if _, exists := entry.targets[target]; exists {
				continue
			}
		}
		if batchSeen != nil {
			if _, dup := batchSeen[target]; dup {
				continue
			}
			batchSeen[target] = struct{}{}
		}
		toAdd = append(toAdd, target)
	}

	if len(toAdd) == 0 {
		return currentCount, nil
	}
	if currentCount+len(toAdd) > p.maxPerConn {
		return 0, ErrPresenceSubLimit
	}

	if entry == nil {
		entry = &presenceConnEntry{
			viewer:  viewer,
			targets: make(map[id.User]struct{}, len(toAdd)),
		}
		cs.byConn[connID] = entry
	}
	for _, target := range toAdd {
		entry.targets[target] = struct{}{}
		ts := p.targetShard(target)
		ts.mu.Lock()
		subs := ts.byTarget[target]
		if subs == nil {
			subs = make(map[string]id.User, 1)
			ts.byTarget[target] = subs
		}
		subs[connID] = viewer
		ts.mu.Unlock()
	}

	return len(entry.targets), nil
}

// Unsubscribe removes targets from connID's watch list and returns the remaining watch count.
func (p *Presence) Unsubscribe(connID string, targets []id.User) (int, error) {
	if connID == "" {
		return 0, nil
	}
	if len(targets) > p.maxPerConn {
		return 0, ErrPresenceSubLimit
	}

	cs := p.connShard(connID)
	cs.mu.Lock()
	defer cs.mu.Unlock()

	entry := cs.byConn[connID]
	if entry == nil {
		return 0, nil
	}

	for _, target := range targets {
		if _, ok := entry.targets[target]; !ok {
			continue
		}
		delete(entry.targets, target)
		p.removeTargetConn(target, connID)
	}
	if len(entry.targets) == 0 {
		delete(cs.byConn, connID)
		return 0, nil
	}
	return len(entry.targets), nil
}

// UnsubscribeConn removes every subscription held by connID.
func (p *Presence) UnsubscribeConn(connID string) {
	if connID == "" {
		return
	}

	cs := p.connShard(connID)
	cs.mu.Lock()
	defer cs.mu.Unlock()

	entry := cs.byConn[connID]
	if entry == nil {
		return
	}
	delete(cs.byConn, connID)

	for target := range entry.targets {
		p.removeTargetConn(target, connID)
	}
}

// Subscribers returns the distinct viewer user ids watching target.
func (p *Presence) Subscribers(target id.User) []id.User {
	if target == 0 {
		return nil
	}

	ts := p.targetShard(target)
	ts.mu.RLock()
	defer ts.mu.RUnlock()

	subs := ts.byTarget[target]
	if len(subs) == 0 {
		return nil
	}
	if len(subs) == 1 {
		for _, viewer := range subs {
			return []id.User{viewer}
		}
	}

	seen := make(map[id.User]struct{}, len(subs))
	out := make([]id.User, 0, len(subs))
	for _, viewer := range subs {
		if _, dup := seen[viewer]; dup {
			continue
		}
		seen[viewer] = struct{}{}
		out = append(out, viewer)
	}
	return out
}

// ConnTargetCount returns how many targets connID is currently watching.
func (p *Presence) ConnTargetCount(connID string) int {
	if connID == "" {
		return 0
	}
	cs := p.connShard(connID)
	cs.mu.Lock()
	defer cs.mu.Unlock()
	if entry := cs.byConn[connID]; entry != nil {
		return len(entry.targets)
	}
	return 0
}

// ConnCount returns the total number of connections with at least one active subscription.
func (p *Presence) ConnCount() int {
	total := 0
	for i := range presenceShardCount {
		p.conns[i].mu.Lock()
		total += len(p.conns[i].byConn)
		p.conns[i].mu.Unlock()
	}
	return total
}

// TargetCount returns the total number of targets with at least one active subscriber.
func (p *Presence) TargetCount() int {
	total := 0
	for i := range presenceShardCount {
		p.targets[i].mu.RLock()
		total += len(p.targets[i].byTarget)
		p.targets[i].mu.RUnlock()
	}
	return total
}

func (p *Presence) removeTargetConn(target id.User, connID string) {
	ts := p.targetShard(target)
	ts.mu.Lock()
	if subs := ts.byTarget[target]; subs != nil {
		delete(subs, connID)
		if len(subs) == 0 {
			delete(ts.byTarget, target)
		}
	}
	ts.mu.Unlock()
}

func (p *Presence) connShard(connID string) *presenceConnShard {
	const (
		offset64 = 14695981039346656037
		prime64  = 1099511628211
	)
	var h uint64 = offset64
	for i := 0; i < len(connID); i++ {
		h ^= uint64(connID[i])
		h *= prime64
	}
	return &p.conns[h&(presenceShardCount-1)]
}

func (p *Presence) targetShard(target id.User) *presenceTargetShard {
	h := uint64(target) * 0x9e3779b97f4a7c15
	return &p.targets[(h>>58)&(presenceShardCount-1)]
}

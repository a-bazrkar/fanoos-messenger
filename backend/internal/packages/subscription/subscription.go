package subscription

import (
	"errors"
	"sync"
)

// ErrLimit reports that a connection would exceed its maximum watched target count.
var ErrLimit = errors.New("subscription: limit exceeded")

// ErrStale reports that metadata changed concurrently while the caller was resolving it.
var ErrStale = errors.New("subscription: stale version")

// Item pairs a watched target with its resolved metadata for a connection.
type Item[K comparable, M any] struct {
	Target K
	Meta   M
}

// Transition describes one connection's metadata before and after an update.
type Transition[K comparable, M any] struct {
	Conn   string
	Viewer K
	Old    M
	New    M
}

type connEntry[K comparable] struct {
	viewer  K
	targets map[K]struct{}
}

type edge[K comparable, M any] struct {
	viewer K
	meta   M
}

// Registry tracks live per-connection subscriptions with typed per-edge metadata.
// It is single-process in-memory state guarded by one sync.RWMutex.
//
// TODO(multi-instance): fan out events and metadata updates over a pub/sub bus.
type Registry[K comparable, M any] struct {
	mu         sync.RWMutex
	maxPerConn int
	version    uint64
	byConn     map[string]*connEntry[K]
	byTarget   map[K]map[string]edge[K, M]
}

// New returns an empty registry capped at maxPerConn watched targets per connection.
func New[K comparable, M any](maxPerConn int) *Registry[K, M] {
	return &Registry[K, M]{
		maxPerConn: maxPerConn,
		byConn:     make(map[string]*connEntry[K]),
		byTarget:   make(map[K]map[string]edge[K, M]),
	}
}

// MaxPerConn returns the maximum number of targets a single connection may watch.
func (r *Registry[K, M]) MaxPerConn() int {
	return r.maxPerConn
}

// Version returns the current metadata version for optimistic concurrency with Subscribe.
func (r *Registry[K, M]) Version() uint64 {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.version
}

// Subscribe incrementally adds items to conn's watch list and refreshes metadata for targets
// conn is already watching. Duplicate targets and target == viewer are skipped.
// alive runs while holding the mutex; if it returns false, Subscribe is a no-op.
// If metadata changed since version was read, Subscribe returns ErrStale without mutating state.
// If adding new targets would exceed maxPerConn, Subscribe returns ErrLimit without mutating state.
func (r *Registry[K, M]) Subscribe(conn string, viewer K, items []Item[K, M], version uint64, alive func() bool) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if !alive() {
		return 0, nil
	}
	if r.version != version {
		return 0, ErrStale
	}

	ce := r.byConn[conn]
	current := 0
	if ce != nil {
		current = len(ce.targets)
	}

	var toAdd []Item[K, M]
	var toRefresh []Item[K, M]
	var batchSeen map[K]struct{}
	if len(items) > 1 {
		batchSeen = make(map[K]struct{}, len(items))
	}
	for _, item := range items {
		if item.Target == viewer {
			continue
		}
		if batchSeen != nil {
			if _, dup := batchSeen[item.Target]; dup {
				continue
			}
			batchSeen[item.Target] = struct{}{}
		}
		if ce != nil {
			if _, exists := ce.targets[item.Target]; exists {
				toRefresh = append(toRefresh, item)
				continue
			}
		}
		toAdd = append(toAdd, item)
	}

	if current+len(toAdd) > r.maxPerConn {
		return 0, ErrLimit
	}

	if len(toAdd) > 0 && ce == nil {
		ce = &connEntry[K]{
			viewer:  viewer,
			targets: make(map[K]struct{}, len(toAdd)),
		}
		r.byConn[conn] = ce
	}
	for _, item := range toAdd {
		ce.targets[item.Target] = struct{}{}
		conns := r.byTarget[item.Target]
		if conns == nil {
			conns = make(map[string]edge[K, M], 1)
			r.byTarget[item.Target] = conns
		}
		conns[conn] = edge[K, M]{viewer: viewer, meta: item.Meta}
	}
	for _, item := range toRefresh {
		if conns := r.byTarget[item.Target]; conns != nil {
			conns[conn] = edge[K, M]{viewer: viewer, meta: item.Meta}
		}
	}

	return current + len(toAdd), nil
}

// Replace sets conn's watch list to items, dropping targets that are not in the new set
// and adding or refreshing the rest. Duplicate targets and target == viewer are skipped.
// alive runs while holding the mutex; if it returns false, Replace is a no-op.
// If metadata changed since version was read, Replace returns ErrStale without mutating state.
// If the resulting set would exceed maxPerConn, Replace returns ErrLimit without mutating state.
// An empty item list clears conn's watch list.
func (r *Registry[K, M]) Replace(conn string, viewer K, items []Item[K, M], version uint64, alive func() bool) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if !alive() {
		return 0, nil
	}
	if r.version != version {
		return 0, ErrStale
	}

	normalized := make([]Item[K, M], 0, len(items))
	wanted := make(map[K]struct{}, len(items))
	for _, item := range items {
		if item.Target == viewer {
			continue
		}
		if _, dup := wanted[item.Target]; dup {
			continue
		}
		wanted[item.Target] = struct{}{}
		normalized = append(normalized, item)
	}
	if len(normalized) > r.maxPerConn {
		return 0, ErrLimit
	}
	if len(normalized) == 0 {
		if ce := r.byConn[conn]; ce != nil {
			delete(r.byConn, conn)
			for target := range ce.targets {
				r.removeTargetConnLocked(target, conn)
			}
		}
		return 0, nil
	}

	ce := r.byConn[conn]
	if ce != nil {
		for target := range ce.targets {
			if _, keep := wanted[target]; keep {
				continue
			}
			delete(ce.targets, target)
			r.removeTargetConnLocked(target, conn)
		}
	} else {
		ce = &connEntry[K]{
			viewer:  viewer,
			targets: make(map[K]struct{}, len(normalized)),
		}
		r.byConn[conn] = ce
	}

	for _, item := range normalized {
		ce.targets[item.Target] = struct{}{}
		conns := r.byTarget[item.Target]
		if conns == nil {
			conns = make(map[string]edge[K, M], 1)
			r.byTarget[item.Target] = conns
		}
		conns[conn] = edge[K, M]{viewer: viewer, meta: item.Meta}
	}
	return len(ce.targets), nil
}

// Unsubscribe removes targets from conn's watch list and returns the remaining watched count.
func (r *Registry[K, M]) Unsubscribe(conn string, targets []K) int {
	r.mu.Lock()
	defer r.mu.Unlock()

	ce := r.byConn[conn]
	if ce == nil {
		return 0
	}

	for _, target := range targets {
		if _, ok := ce.targets[target]; !ok {
			continue
		}
		delete(ce.targets, target)
		r.removeTargetConnLocked(target, conn)
	}
	if len(ce.targets) == 0 {
		delete(r.byConn, conn)
		return 0
	}
	return len(ce.targets)
}

// UnsubscribeConn removes every subscription held by conn.
func (r *Registry[K, M]) UnsubscribeConn(conn string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	ce := r.byConn[conn]
	if ce == nil {
		return
	}
	delete(r.byConn, conn)

	for target := range ce.targets {
		r.removeTargetConnLocked(target, conn)
	}
}

// ListConn returns all targets currently watched by conn.
func (r *Registry[K, M]) ListConn(conn string) []K {
	r.mu.RLock()
	defer r.mu.RUnlock()

	ce := r.byConn[conn]
	if ce == nil || len(ce.targets) == 0 {
		return []K{}
	}
	out := make([]K, 0, len(ce.targets))
	for target := range ce.targets {
		out = append(out, target)
	}
	return out
}

// MatchingConns returns connection ids watching target whose metadata satisfies match.
// A nil match selects every connection watching target.
func (r *Registry[K, M]) MatchingConns(target K, match func(M) bool) []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	conns := r.byTarget[target]
	if len(conns) == 0 {
		return nil
	}
	out := make([]string, 0, len(conns))
	for connID, e := range conns {
		if match == nil || match(e.meta) {
			out = append(out, connID)
		}
	}
	return out
}

// BumpAndTargetViewers atomically bumps the metadata version and returns the distinct
// viewers currently watching target. Any concurrent Subscribe with an older version
// will observe ErrStale and re-resolve from the database.
func (r *Registry[K, M]) BumpAndTargetViewers(target K) []K {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.version++
	conns := r.byTarget[target]
	if len(conns) == 0 {
		return nil
	}
	seen := make(map[K]struct{}, len(conns))
	out := make([]K, 0, len(conns))
	for _, e := range conns {
		if _, dup := seen[e.viewer]; dup {
			continue
		}
		seen[e.viewer] = struct{}{}
		out = append(out, e.viewer)
	}
	return out
}

// BumpAndHasPair atomically bumps the metadata version and reports whether any connection
// owned by viewer is currently watching target.
func (r *Registry[K, M]) BumpAndHasPair(target, viewer K) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.version++
	for _, e := range r.byTarget[target] {
		if e.viewer == viewer {
			return true
		}
	}
	return false
}

// UpdateTarget bumps the version and updates metadata for every connection watching target.
// It returns the before/after transition for each updated connection.
func (r *Registry[K, M]) UpdateTarget(target K, fn func(viewer K, old M) M) []Transition[K, M] {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.version++
	conns := r.byTarget[target]
	if len(conns) == 0 {
		return nil
	}
	out := make([]Transition[K, M], 0, len(conns))
	for connID, e := range conns {
		next := fn(e.viewer, e.meta)
		conns[connID] = edge[K, M]{viewer: e.viewer, meta: next}
		out = append(out, Transition[K, M]{
			Conn:   connID,
			Viewer: e.viewer,
			Old:    e.meta,
			New:    next,
		})
	}
	return out
}

// UpdatePair bumps the version and updates metadata for every connection owned by viewer
// that is watching target. It returns the before/after transition for each updated connection.
func (r *Registry[K, M]) UpdatePair(target, viewer K, fn func(old M) M) []Transition[K, M] {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.version++
	conns := r.byTarget[target]
	if len(conns) == 0 {
		return nil
	}
	var out []Transition[K, M]
	for connID, e := range conns {
		if e.viewer != viewer {
			continue
		}
		next := fn(e.meta)
		conns[connID] = edge[K, M]{viewer: e.viewer, meta: next}
		out = append(out, Transition[K, M]{
			Conn:   connID,
			Viewer: e.viewer,
			Old:    e.meta,
			New:    next,
		})
	}
	return out
}

func (r *Registry[K, M]) removeTargetConnLocked(target K, conn string) {
	conns := r.byTarget[target]
	if conns == nil {
		return
	}
	delete(conns, conn)
	if len(conns) == 0 {
		delete(r.byTarget, target)
	}
}

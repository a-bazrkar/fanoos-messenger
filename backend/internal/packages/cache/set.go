package cache

import (
	"time"

	"github.com/maypok86/otter/v2"
)

// Set is an unbounded expiring set. It must never be size-bounded because callers rely on no eviction.
// Entries leave only by expiry.
type Set[K comparable] struct {
	store *otter.Cache[K, time.Duration]
}

// NewSet returns an unbounded set whose entries expire after the ttl passed to Add.
func NewSet[K comparable]() *Set[K] {
	return &Set[K]{
		store: otter.Must(&otter.Options[K, time.Duration]{
			ExpiryCalculator: otter.ExpiryCreatingFunc(func(entry otter.Entry[K, time.Duration]) time.Duration {
				return entry.Value
			}),
		}),
	}
}

// Add records key until ttl elapses.
func (s *Set[K]) Add(key K, ttl time.Duration) {
	s.store.Set(key, ttl)
}

// Has reports whether key is present and unexpired.
func (s *Set[K]) Has(key K) bool {
	_, ok := s.store.GetIfPresent(key)
	return ok
}

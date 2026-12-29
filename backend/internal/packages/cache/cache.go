package cache

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/maypok86/otter/v2"
	"golang.org/x/sync/singleflight"
)

// Options configures a lookup cache.
type Options[K comparable, V any] struct {
	MaxSize     int
	TTL         time.Duration // expire after write, 0 = no expiry
	Load        func(context.Context, K) (V, error)
	ShouldStore func(V) bool // nil = always store
}

// Cache is a size-bounded lookup cache. Get loads on miss; Delete invalidates.
type Cache[K comparable, V any] struct {
	store       *otter.Cache[K, V]
	load        func(context.Context, K) (V, error)
	shouldStore func(V) bool
	group       singleflight.Group
	gen         atomic.Uint64
}

// New returns a lookup cache using Otter for storage, size, and TTL.
func New[K comparable, V any](o Options[K, V]) *Cache[K, V] {
	opts := &otter.Options[K, V]{MaximumSize: o.MaxSize}
	if o.TTL > 0 {
		opts.ExpiryCalculator = otter.ExpiryWriting[K, V](o.TTL)
	}
	return &Cache[K, V]{
		store:       otter.Must(opts),
		load:        o.Load,
		shouldStore: o.ShouldStore,
	}
}

// Get returns the cached value for key, loading it on a miss.
func (c *Cache[K, V]) Get(ctx context.Context, key K) (V, error) {
	if v, ok := c.store.GetIfPresent(key); ok {
		return v, nil
	}
	v, err, _ := c.group.Do(fmt.Sprint(key), func() (any, error) {
		if v, ok := c.store.GetIfPresent(key); ok {
			return v, nil
		}
		gen := c.gen.Load()
		val, err := c.load(context.WithoutCancel(ctx), key)
		if err != nil {
			return val, err
		}
		if c.shouldStore != nil && !c.shouldStore(val) {
			return val, nil
		}
		if c.gen.Load() != gen {
			return val, nil
		}
		c.store.Set(key, val)
		if c.gen.Load() != gen {
			c.store.Invalidate(key)
		}
		return val, nil
	})
	if err != nil {
		var zero V
		return zero, err
	}
	return v.(V), nil
}

// Delete drops key and bumps the generation so an in-flight load is not stored.
func (c *Cache[K, V]) Delete(key K) {
	c.gen.Add(1)
	c.store.Invalidate(key)
}

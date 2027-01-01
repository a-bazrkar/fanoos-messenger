//nolint:all // test file
package subscription

import (
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
)

type testAccess struct {
	presence bool
	lastSeen bool
	blocked  bool
}

func alwaysAlive() bool { return true }

func TestSubscribeUnsubscribeListAndRefresh(t *testing.T) {
	r := New[int64, testAccess](10)
	all := testAccess{presence: true, lastSeen: true}

	count, err := r.Subscribe("conn-1", 1, []Item[int64, testAccess]{
		{Target: 2, Meta: all},
		{Target: 3, Meta: all},
		{Target: 2, Meta: all}, // duplicate
		{Target: 1, Meta: all}, // self
	}, r.Version(), alwaysAlive)
	if err != nil || count != 2 {
		t.Fatalf("subscribe count=%d err=%v", count, err)
	}

	// Incremental add + refresh metadata for existing target 3.
	hidden := testAccess{presence: false, lastSeen: false}
	count, err = r.Subscribe("conn-1", 1, []Item[int64, testAccess]{
		{Target: 3, Meta: hidden},
		{Target: 4, Meta: all},
	}, r.Version(), alwaysAlive)
	if err != nil || count != 3 {
		t.Fatalf("second subscribe count=%d err=%v", count, err)
	}

	list := r.ListConn("conn-1")
	slices.Sort(list)
	if !slices.Equal(list, []int64{2, 3, 4}) {
		t.Fatalf("list = %v, want [2 3 4]", list)
	}

	// Target 3 is still watched (appears when match == nil), but filtered out when matching presence.
	if got := r.MatchingConns(3, nil); !slices.Equal(got, []string{"conn-1"}) {
		t.Fatalf("all watchers of 3 = %v, want [conn-1]", got)
	}
	if got := r.MatchingConns(3, func(a testAccess) bool { return a.presence }); len(got) != 0 {
		t.Fatalf("presence watchers of 3 = %v, want empty", got)
	}

	// Unsubscribe subset + unknown target.
	if rem := r.Unsubscribe("conn-1", []int64{2, 999}); rem != 2 {
		t.Fatalf("remaining = %d, want 2", rem)
	}
	if rem := r.Unsubscribe("conn-1", []int64{3, 4}); rem != 0 {
		t.Fatalf("remaining = %d, want 0", rem)
	}
	if len(r.byConn) != 0 || len(r.byTarget) != 0 {
		t.Fatalf("leaked maps byConn=%d byTarget=%d", len(r.byConn), len(r.byTarget))
	}
}

func TestPerConnIsolationAndUpdates(t *testing.T) {
	r := New[int64, testAccess](10)
	all := testAccess{presence: true, lastSeen: true}

	if _, err := r.Subscribe("tab-1", 10, []Item[int64, testAccess]{{Target: 100, Meta: all}}, r.Version(), alwaysAlive); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Subscribe("tab-2", 10, []Item[int64, testAccess]{{Target: 100, Meta: all}, {Target: 200, Meta: all}}, r.Version(), alwaysAlive); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Subscribe("other-1", 20, []Item[int64, testAccess]{{Target: 100, Meta: all}}, r.Version(), alwaysAlive); err != nil {
		t.Fatal(err)
	}

	// UpdatePair updates both tabs of viewer 10 watching 100, leaves viewer 20 untouched.
	trs := r.UpdatePair(100, 10, func(testAccess) testAccess {
		return testAccess{blocked: true}
	})
	if len(trs) != 2 {
		t.Fatalf("pair transitions = %d, want 2", len(trs))
	}
	if got := r.MatchingConns(100, func(a testAccess) bool { return a.presence }); !slices.Equal(got, []string{"other-1"}) {
		t.Fatalf("presence watchers of 100 = %v, want [other-1]", got)
	}
	// Viewer 10's tabs remain in the watch list even with zero access flags.
	if got := r.MatchingConns(100, nil); len(got) != 3 {
		t.Fatalf("total watchers of 100 = %v, want 3", got)
	}

	// UpdateTarget updates all watchers of 100.
	trs = r.UpdateTarget(100, func(viewer int64, old testAccess) testAccess {
		if viewer == 20 {
			return testAccess{presence: false, lastSeen: true}
		}
		return old
	})
	if len(trs) != 3 {
		t.Fatalf("target transitions = %d, want 3", len(trs))
	}
	if got := r.MatchingConns(100, func(a testAccess) bool { return a.lastSeen }); !slices.Equal(got, []string{"other-1"}) {
		t.Fatalf("lastSeen watchers of 100 = %v, want [other-1]", got)
	}

	r.UnsubscribeConn("tab-1")
	r.UnsubscribeConn("tab-2")
	r.UnsubscribeConn("other-1")
	if len(r.byConn) != 0 || len(r.byTarget) != 0 {
		t.Fatalf("leaked maps byConn=%d byTarget=%d", len(r.byConn), len(r.byTarget))
	}
}

func TestReplaceKeepsDropsAddsAndClears(t *testing.T) {
	r := New[int64, testAccess](3)
	all := testAccess{presence: true, lastSeen: true}
	hidden := testAccess{presence: false, lastSeen: false}

	if _, err := r.Subscribe("conn-1", 1, []Item[int64, testAccess]{
		{Target: 2, Meta: all},
		{Target: 3, Meta: all},
	}, r.Version(), alwaysAlive); err != nil {
		t.Fatal(err)
	}

	count, err := r.Replace("conn-1", 1, []Item[int64, testAccess]{
		{Target: 3, Meta: hidden},
		{Target: 4, Meta: all},
		{Target: 3, Meta: hidden},
		{Target: 1, Meta: all},
	}, r.Version(), alwaysAlive)
	if err != nil || count != 2 {
		t.Fatalf("replace count=%d err=%v", count, err)
	}
	list := r.ListConn("conn-1")
	slices.Sort(list)
	if !slices.Equal(list, []int64{3, 4}) {
		t.Fatalf("list = %v, want [3 4]", list)
	}
	if got := r.MatchingConns(2, nil); len(got) != 0 {
		t.Fatalf("dropped target still watched: %v", got)
	}
	if got := r.MatchingConns(3, func(a testAccess) bool { return a.presence }); len(got) != 0 {
		t.Fatalf("kept target metadata was not refreshed: %v", got)
	}

	if _, err := r.Replace("conn-1", 1, []Item[int64, testAccess]{
		{Target: 5, Meta: all},
		{Target: 6, Meta: all},
		{Target: 7, Meta: all},
		{Target: 8, Meta: all},
	}, r.Version(), alwaysAlive); !errors.Is(err, ErrLimit) {
		t.Fatalf("over-cap replace err = %v, want ErrLimit", err)
	}
	list = r.ListConn("conn-1")
	slices.Sort(list)
	if !slices.Equal(list, []int64{3, 4}) {
		t.Fatalf("over-cap replace mutated state: %v", list)
	}

	staleVer := r.Version()
	_ = r.BumpAndTargetViewers(3)
	if _, err := r.Replace("conn-1", 1, []Item[int64, testAccess]{{Target: 9, Meta: all}}, staleVer, alwaysAlive); !errors.Is(err, ErrStale) {
		t.Fatalf("stale replace err = %v, want ErrStale", err)
	}

	if count, err := r.Replace("dead", 1, []Item[int64, testAccess]{{Target: 9, Meta: all}}, r.Version(), func() bool { return false }); err != nil || count != 0 {
		t.Fatalf("dead replace count=%d err=%v", count, err)
	}

	count, err = r.Replace("conn-1", 1, nil, r.Version(), alwaysAlive)
	if err != nil || count != 0 {
		t.Fatalf("empty replace count=%d err=%v", count, err)
	}
	if len(r.ListConn("conn-1")) != 0 || len(r.byConn) != 0 || len(r.byTarget) != 0 {
		t.Fatalf("empty replace leaked state byConn=%d byTarget=%d", len(r.byConn), len(r.byTarget))
	}
}

func TestVersionStaleLimitAndDeadConn(t *testing.T) {
	r := New[int64, testAccess](2)
	all := testAccess{presence: true}

	// Stale version fails without mutating state.
	staleVer := r.Version()
	_ = r.BumpAndTargetViewers(10)
	if _, err := r.Subscribe("c1", 1, []Item[int64, testAccess]{{Target: 10, Meta: all}}, staleVer, alwaysAlive); !errors.Is(err, ErrStale) {
		t.Fatalf("stale err = %v, want ErrStale", err)
	}
	if len(r.byConn) != 0 {
		t.Fatalf("stale subscribe mutated state")
	}

	// Alive == false is a no-op.
	if count, err := r.Subscribe("dead", 1, []Item[int64, testAccess]{{Target: 10, Meta: all}}, r.Version(), func() bool { return false }); err != nil || count != 0 {
		t.Fatalf("dead subscribe count=%d err=%v", count, err)
	}
	if len(r.byConn) != 0 {
		t.Fatalf("dead subscribe mutated state")
	}

	// Limit exceeded mutates nothing.
	if count, err := r.Subscribe("c1", 1, []Item[int64, testAccess]{{Target: 10, Meta: all}}, r.Version(), alwaysAlive); err != nil || count != 1 {
		t.Fatalf("first count=%d err=%v", count, err)
	}
	if _, err := r.Subscribe("c1", 1, []Item[int64, testAccess]{{Target: 11, Meta: all}, {Target: 12, Meta: all}}, r.Version(), alwaysAlive); !errors.Is(err, ErrLimit) {
		t.Fatalf("over-cap err = %v, want ErrLimit", err)
	}
	if got := r.ListConn("c1"); !slices.Equal(got, []int64{10}) {
		t.Fatalf("over-cap mutated state: %v", got)
	}
}

func TestConcurrentSubscribeUpdateAndDisconnectStress(t *testing.T) {
	r := New[int64, testAccess](50)
	const workers = 32
	var wg sync.WaitGroup

	for w := range workers {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			connID := fmt.Sprintf("conn-%d", w)
			viewer := int64(w + 1)
			items := make([]Item[int64, testAccess], 10)
			for i := range items {
				items[i] = Item[int64, testAccess]{
					Target: int64(100 + (w+i)%20),
					Meta:   testAccess{presence: true, lastSeen: true},
				}
			}
			for range 20 {
				ver := r.Version()
				_, _ = r.Subscribe(connID, viewer, items, ver, alwaysAlive)
				_ = r.MatchingConns(items[0].Target, func(a testAccess) bool { return a.presence })
				_ = r.UpdateTarget(items[0].Target, func(_ int64, old testAccess) testAccess {
					old.presence = !old.presence
					return old
				})
				_ = r.ListConn(connID)
				_ = r.Unsubscribe(connID, []int64{items[0].Target, items[1].Target})
				r.UnsubscribeConn(connID)
			}
		}(w)
	}
	wg.Wait()

	if len(r.byConn) != 0 || len(r.byTarget) != 0 {
		t.Fatalf("leaked maps after stress byConn=%d byTarget=%d", len(r.byConn), len(r.byTarget))
	}
}

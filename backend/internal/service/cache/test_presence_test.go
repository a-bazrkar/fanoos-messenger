//nolint:all // test file
package cache

import (
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/global/id"
)

func TestPresenceSubscribeUnsubscribeAndDedup(t *testing.T) {
	p := NewPresence(10)

	count, err := p.Subscribe("conn-1", id.User(1), []id.User{2, 3, 2, 1, 0}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("count = %d, want 2", count)
	}

	// Incremental add + re-subscribing to existing target is idempotent.
	count, err = p.Subscribe("conn-1", id.User(1), []id.User{3, 4}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if count != 3 {
		t.Fatalf("count = %d, want 3", count)
	}

	for _, target := range []id.User{2, 3, 4} {
		subs := p.Subscribers(target)
		if !slices.Equal(subs, []id.User{1}) {
			t.Fatalf("subscribers(%d) = %v, want [1]", target, subs)
		}
	}
	if got := p.Subscribers(1); len(got) != 0 {
		t.Fatalf("self was subscribed: %v", got)
	}

	// Unsubscribe subset + unknown id.
	count, err = p.Unsubscribe("conn-1", []id.User{2, 999})
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("remaining = %d, want 2", count)
	}
	if got := p.Subscribers(2); len(got) != 0 {
		t.Fatalf("target 2 still had subscribers: %v", got)
	}

	// Unsubscribe remaining targets removes conn and target entries completely.
	count, err = p.Unsubscribe("conn-1", []id.User{3, 4})
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("remaining = %d, want 0", count)
	}
	if p.ConnCount() != 0 || p.TargetCount() != 0 {
		t.Fatalf("leaked entries conns=%d targets=%d", p.ConnCount(), p.TargetCount())
	}
}

func TestPresenceMultiConnIsolation(t *testing.T) {
	p := NewPresence(10)

	if _, err := p.Subscribe("tab-1", id.User(10), []id.User{100, 101}, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Subscribe("tab-2", id.User(10), []id.User{100, 102}, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Subscribe("other-1", id.User(20), []id.User{100}, nil); err != nil {
		t.Fatal(err)
	}

	// Two tabs of user 10 watching target 100 deduplicate to one viewer id.
	subs := p.Subscribers(100)
	slices.Sort(subs)
	if !slices.Equal(subs, []id.User{10, 20}) {
		t.Fatalf("subscribers(100) = %v, want [10 20]", subs)
	}

	// Disconnecting tab-1 drops 101, keeps tab-2's watches on 100 and 102.
	p.UnsubscribeConn("tab-1")
	if got := p.Subscribers(101); len(got) != 0 {
		t.Fatalf("target 101 after tab-1 close = %v", got)
	}
	subs = p.Subscribers(100)
	slices.Sort(subs)
	if !slices.Equal(subs, []id.User{10, 20}) {
		t.Fatalf("subscribers(100) after tab-1 close = %v", subs)
	}
	if got := p.Subscribers(102); !slices.Equal(got, []id.User{10}) {
		t.Fatalf("subscribers(102) after tab-1 close = %v", got)
	}

	p.UnsubscribeConn("tab-2")
	p.UnsubscribeConn("other-1")
	if p.ConnCount() != 0 || p.TargetCount() != 0 {
		t.Fatalf("leaked entries conns=%d targets=%d", p.ConnCount(), p.TargetCount())
	}
}

func TestPresenceCapEnforcement(t *testing.T) {
	p := NewPresence(3)

	if count, err := p.Subscribe("conn-1", id.User(1), []id.User{10, 11}, nil); err != nil || count != 2 {
		t.Fatalf("first subscribe count=%d err=%v", count, err)
	}
	// Adding 2 new targets would reach 4 > 3: must reject atomically without mutating.
	if _, err := p.Subscribe("conn-1", id.User(1), []id.User{12, 13}, nil); !errors.Is(err, ErrPresenceSubLimit) {
		t.Fatalf("over-cap err = %v, want ErrPresenceSubLimit", err)
	}
	if p.ConnTargetCount("conn-1") != 2 {
		t.Fatalf("count mutated after rejected batch: %d", p.ConnTargetCount("conn-1"))
	}

	// Reaching cap exactly succeeds.
	if count, err := p.Subscribe("conn-1", id.User(1), []id.User{12}, nil); err != nil || count != 3 {
		t.Fatalf("at-cap count=%d err=%v", count, err)
	}
	// Re-subscribing to existing targets at cap is still allowed.
	if count, err := p.Subscribe("conn-1", id.User(1), []id.User{10, 11, 12}, nil); err != nil || count != 3 {
		t.Fatalf("idempotent at-cap count=%d err=%v", count, err)
	}
	// Oversized single batch is rejected on both Subscribe and Unsubscribe.
	if _, err := p.Subscribe("conn-1", id.User(1), []id.User{10, 10, 10, 10}, nil); !errors.Is(err, ErrPresenceSubLimit) {
		t.Fatalf("oversized subscribe batch err = %v", err)
	}
	if _, err := p.Unsubscribe("conn-1", []id.User{10, 10, 10, 10}); !errors.Is(err, ErrPresenceSubLimit) {
		t.Fatalf("oversized unsubscribe batch err = %v", err)
	}
}

func TestPresenceLateSubscribeWhenDeadIsNoOp(t *testing.T) {
	p := NewPresence(10)

	count, err := p.Subscribe("dead-conn", id.User(1), []id.User{2, 3}, func() bool { return false })
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("count = %d, want 0", count)
	}
	if p.ConnCount() != 0 || p.TargetCount() != 0 {
		t.Fatalf("dead conn leaked conns=%d targets=%d", p.ConnCount(), p.TargetCount())
	}
}

func TestPresenceConcurrentOperationsLeaveNoLeaks(t *testing.T) {
	p := NewPresence(50)
	const workers = 32
	const targetsPerWorker = 20

	var wg sync.WaitGroup
	for w := range workers {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			connID := fmt.Sprintf("conn-%d", w)
			viewer := id.User(w + 1)
			targets := make([]id.User, targetsPerWorker)
			for i := range targets {
				targets[i] = id.User(100 + (w+i)%30)
			}
			for range 25 {
				_, _ = p.Subscribe(connID, viewer, targets[:10], func() bool { return true })
				_ = p.Subscribers(targets[0])
				_, _ = p.Subscribe(connID, viewer, targets[10:], func() bool { return true })
				_, _ = p.Unsubscribe(connID, targets[:5])
				_ = p.Subscribers(targets[15])
				p.UnsubscribeConn(connID)
			}
		}(w)
	}
	wg.Wait()

	if p.ConnCount() != 0 || p.TargetCount() != 0 {
		t.Fatalf("leaked entries after concurrent run conns=%d targets=%d", p.ConnCount(), p.TargetCount())
	}
}

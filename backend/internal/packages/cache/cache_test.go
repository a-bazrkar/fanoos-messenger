package cache

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestGetCoalescesConcurrentMisses(t *testing.T) {
	var loads atomic.Int32
	c := New(Options[int, int]{
		MaxSize: 100,
		Load: func(context.Context, int) (int, error) {
			loads.Add(1)
			time.Sleep(20 * time.Millisecond)
			return 7, nil
		},
	})
	var wg sync.WaitGroup
	for range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v, err := c.Get(context.Background(), 1)
			if err != nil || v != 7 {
				t.Errorf("get = %d, %v", v, err)
			}
		}()
	}
	wg.Wait()
	if loads.Load() != 1 {
		t.Fatalf("loads = %d, want 1", loads.Load())
	}
}

func TestLoadErrorNotStored(t *testing.T) {
	var loads atomic.Int32
	c := New(Options[int, int]{
		MaxSize: 10,
		Load: func(context.Context, int) (int, error) {
			loads.Add(1)
			return 0, errors.New("boom")
		},
	})
	if _, err := c.Get(context.Background(), 1); err == nil {
		t.Fatal("expected error")
	}
	if _, err := c.Get(context.Background(), 1); err == nil {
		t.Fatal("expected error")
	}
	if loads.Load() != 2 {
		t.Fatalf("loads = %d, want 2", loads.Load())
	}
}

func TestShouldStoreFalseNotStored(t *testing.T) {
	var loads atomic.Int32
	c := New(Options[int, int]{
		MaxSize: 10,
		Load: func(context.Context, int) (int, error) {
			loads.Add(1)
			return 0, nil
		},
		ShouldStore: func(int) bool { return false },
	})
	if v, err := c.Get(context.Background(), 1); err != nil || v != 0 {
		t.Fatalf("get = %d, %v", v, err)
	}
	if _, err := c.Get(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	if loads.Load() != 2 {
		t.Fatalf("loads = %d, want 2", loads.Load())
	}
}

func TestMaxSizeEvicts(t *testing.T) {
	var loads atomic.Int32
	c := New(Options[int, int]{
		MaxSize: 2,
		Load: func(_ context.Context, k int) (int, error) {
			loads.Add(1)
			return k, nil
		},
	})
	for i := 1; i <= 100; i++ {
		if _, err := c.Get(context.Background(), i); err != nil {
			t.Fatal(err)
		}
	}
	c.store.CleanUp()
	loads.Store(0)
	for i := 1; i <= 100; i++ {
		if _, err := c.Get(context.Background(), i); err != nil {
			t.Fatal(err)
		}
	}
	if loads.Load() < 90 {
		t.Fatalf("loads = %d, want evictions", loads.Load())
	}
}

func TestTTLExpires(t *testing.T) {
	c := New(Options[int, int]{
		MaxSize: 10,
		TTL:     30 * time.Millisecond,
		Load:    func(context.Context, int) (int, error) { return 1, nil },
	})
	if _, err := c.Get(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	var loads atomic.Int32
	c.load = func(context.Context, int) (int, error) {
		loads.Add(1)
		return 1, nil
	}
	waitUntil(t, time.Second, func() bool {
		if _, err := c.Get(context.Background(), 1); err != nil {
			t.Fatal(err)
		}
		return loads.Load() > 0
	})
}

func TestDeleteDuringLoadNotStored(t *testing.T) {
	started := make(chan struct{})
	block := make(chan struct{})
	var loads atomic.Int32
	c := New(Options[int, string]{
		MaxSize: 10,
		Load: func(context.Context, int) (string, error) {
			n := loads.Add(1)
			if n == 1 {
				close(started)
				<-block
			}
			return "v", nil
		},
	})
	done := make(chan struct{})
	go func() {
		defer close(done)
		v, err := c.Get(context.Background(), 1)
		if err != nil || v != "v" {
			t.Errorf("in-flight get = %q, %v", v, err)
		}
	}()
	<-started
	c.Delete(1)
	close(block)
	<-done
	if _, err := c.Get(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	if loads.Load() != 2 {
		t.Fatalf("loads = %d, want 2", loads.Load())
	}
}

func TestCancelledCallerDoesNotFailWaiters(t *testing.T) {
	started := make(chan struct{})
	block := make(chan struct{})
	joined := make(chan struct{})
	var loads atomic.Int32
	c := New(Options[int, string]{
		MaxSize: 10,
		Load: func(ctx context.Context, _ int) (string, error) {
			loads.Add(1)
			close(started)
			<-block
			if err := ctx.Err(); err != nil {
				return "", err
			}
			return "v", nil
		},
	})
	ctx, cancel := context.WithCancel(context.Background())
	first := make(chan error, 1)
	go func() {
		_, err := c.Get(ctx, 1)
		first <- err
	}()
	<-started
	second := make(chan error, 1)
	go func() {
		close(joined)
		v, err := c.Get(context.Background(), 1)
		if err != nil {
			second <- err
			return
		}
		if v != "v" {
			second <- errors.New("empty value")
			return
		}
		second <- nil
	}()
	<-joined
	cancel()
	close(block)
	if err := <-first; err != nil {
		t.Fatalf("first get = %v", err)
	}
	if err := <-second; err != nil {
		t.Fatalf("second get = %v", err)
	}
	if loads.Load() != 1 {
		t.Fatalf("loads = %d, want 1", loads.Load())
	}
}

func waitUntil(t *testing.T, timeout time.Duration, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if ok() {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("timed out")
}

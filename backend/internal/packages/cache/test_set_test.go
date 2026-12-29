package cache

import (
	"testing"
	"time"
)

func TestSetAddHas(t *testing.T) {
	s := NewSet[int]()
	s.Add(1, time.Hour)
	if !s.Has(1) || s.Has(2) {
		t.Fatal("add/has mismatch")
	}
}

func TestSetExpires(t *testing.T) {
	s := NewSet[int]()
	s.Add(1, 30*time.Millisecond)
	if !s.Has(1) {
		t.Fatal("missing after add")
	}
	waitUntil(t, time.Second, func() bool { return !s.Has(1) })
}

func TestSetNoEviction(t *testing.T) {
	s := NewSet[int]()
	const n = 100000
	for i := 0; i < n; i++ {
		s.Add(i, time.Hour)
	}
	for i := 0; i < n; i++ {
		if !s.Has(i) {
			t.Fatalf("missing %d", i)
		}
	}
}

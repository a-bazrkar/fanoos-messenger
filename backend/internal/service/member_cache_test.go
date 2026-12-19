package service

import (
	"context"
	"testing"

	"github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/timer"
)

func TestMembersChangedInvalidatesCache(t *testing.T) {
	env := openHistoryEnv(t)
	now := timer.Millis(1_700_000_000_000)
	ali := env.user(t, "ali", "ali@example.com", now)
	sam := env.user(t, "sam", "sam@example.com", now)
	conv := env.conversation(t, ali.ID, now)
	env.member(t, conv.ID, ali.ID, now)

	got, err := env.svc.cache.Member.Get(context.Background(), conv.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != ali.ID {
		t.Fatalf("before = %v", got)
	}

	env.member(t, conv.ID, sam.ID, now)
	stale, err := env.svc.cache.Member.Get(context.Background(), conv.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(stale) != 1 {
		t.Fatalf("stale = %v", stale)
	}

	env.svc.cache.Member.Invalidate(conv.ID)
	got, err = env.svc.cache.Member.Get(context.Background(), conv.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != ali.ID || got[1] != sam.ID {
		t.Fatalf("after = %v", got)
	}
}

package store

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
)

type fakeClock struct {
	time time.Time
}

func (c *fakeClock) Now() time.Time {
	return c.time
}

func (c *fakeClock) Advance(duration time.Duration) {
	c.time = c.time.Add(duration)
}

func newStore(t *testing.T) (*RedisStore, *fakeClock, *miniredis.Miniredis) {
	t.Helper()

	mr := miniredis.RunT(t)
	s := NewRedisStore(mr.Addr())
	clock := &fakeClock{
		time: time.Unix(1_700_000_000, 0),
	}
	s.now = clock.Now

	return s, clock, mr
}

func TestBurstThenDeny(t *testing.T) {
	store, _, _ := newStore(t)
	ctx := context.Background()

	for i := 4; i >= 0; i-- {
		r, err := store.Take(ctx, "ip", 5, 1, time.Second)
		if err != nil || !r.Allowed || r.Remaining != float64(i) {
			t.Fatalf("tokens remaining: %v, err: %v", r.Remaining, err)
		}
	}
	if r, _ := store.Take(ctx, "ip", 5, 1, time.Second); r.Allowed {
		t.Fatal("6th request should be denied")
	}
}

func TestRefill(t *testing.T) {
	store, clock, _ := newStore(t)
	ctx := context.Background()

	for range 5 {
		store.Take(ctx, "ip", 5, 1, time.Second)
	}

	clock.Advance(999 * time.Millisecond)
	if r, _ := store.Take(ctx, "ip", 5, 1, time.Second); r.Allowed {
		t.Fatal("no token should exist before refill interval")
	}

	clock.Advance(1 * time.Millisecond)
	if r, _ := store.Take(ctx, "ip", 5, 1, time.Second); !r.Allowed {
		t.Fatal("one token should have refilled")
	}

	clock.Advance(time.Hour)
	if r, _ := store.Take(ctx, "ip", 5, 1, time.Second); r.Remaining != 4 {
		t.Fatalf("want 4, got %v", r.Remaining)
	}
}

func TestRecoverScriptFlush(t *testing.T) {
	store, _, _ := newStore(t)
	ctx := context.Background()

	store.Take(ctx, "ip", 5, 1, time.Second)
	store.client.ScriptFlush(ctx)
	if _, err := store.Take(ctx, "ip", 5, 1, time.Second); err != nil {
		t.Fatalf("should fall back to EVAL: %v", err)
	}
}

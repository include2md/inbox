package redis

import (
	"context"
	"testing"

	goredis "github.com/redis/go-redis/v9"
	"github.com/alicebob/miniredis/v2"
)

func TestUnreadCounterOps(t *testing.T) {
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("start miniredis: %v", err)
	}
	defer mr.Close()

	client := goredis.NewClient(&goredis.Options{Addr: mr.Addr()})
	defer client.Close()

	c := NewUnread(client)
	ctx := context.Background()

	v, err := c.Get(ctx, "u1")
	if err != nil || v != 0 {
		t.Fatalf("expected zero, got v=%d err=%v", v, err)
	}
	if _, err := c.Incr(ctx, "u1"); err != nil {
		t.Fatalf("incr: %v", err)
	}
	if _, err := c.Decr(ctx, "u1"); err != nil {
		t.Fatalf("decr: %v", err)
	}
	if err := c.Set(ctx, "u1", 3); err != nil {
		t.Fatalf("set: %v", err)
	}
	v, err = c.Get(ctx, "u1")
	if err != nil || v != 3 {
		t.Fatalf("expected three, got v=%d err=%v", v, err)
	}
}

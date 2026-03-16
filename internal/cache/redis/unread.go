package redis

import (
	"context"
	"fmt"

	goredis "github.com/redis/go-redis/v9"
)

type Unread struct {
	client *goredis.Client
}

func NewUnread(client *goredis.Client) *Unread {
	return &Unread{client: client}
}

func key(userID string) string {
	return fmt.Sprintf("inbox:unread:%s", userID)
}

func (u *Unread) Get(ctx context.Context, userID string) (int64, error) {
	v, err := u.client.Get(ctx, key(userID)).Int64()
	if err == goredis.Nil {
		return 0, nil
	}
	return v, err
}

func (u *Unread) Incr(ctx context.Context, userID string) (int64, error) {
	return u.client.Incr(ctx, key(userID)).Result()
}

func (u *Unread) Decr(ctx context.Context, userID string) (int64, error) {
	return u.client.Decr(ctx, key(userID)).Result()
}

func (u *Unread) Set(ctx context.Context, userID string, value int64) error {
	return u.client.Set(ctx, key(userID), value, 0).Err()
}

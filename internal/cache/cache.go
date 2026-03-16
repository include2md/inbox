package cache

import "context"

type UnreadCache interface {
	Get(ctx context.Context, userID string) (int64, error)
	Incr(ctx context.Context, userID string) (int64, error)
	Decr(ctx context.Context, userID string) (int64, error)
	Set(ctx context.Context, userID string, value int64) error
}

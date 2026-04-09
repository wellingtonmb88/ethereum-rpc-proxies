package cache

import "context"

type CacheRepository interface {
	Set(ctx context.Context, key string, value string, expirationSeconds int) error
	Get(ctx context.Context, key string) (string, error)
}

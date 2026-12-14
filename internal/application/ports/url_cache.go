package ports

import (
	"context"
	"time"

	"github.com/phamvlap/shortly-api/internal/domain/url"
)

type CacheResult int

const (
	CacheHit CacheResult = iota
	CacheMiss
	CacheNotFoundSentinel
)

type URLCache interface {
	Get(ctx context.Context, shortCode string) (*url.URL, CacheResult, error)
	Set(ctx context.Context, shortCode string, entity *url.URL, ttl time.Duration) error
	SetNotFound(ctx context.Context, shortCode string, ttl time.Duration) error
	Delete(ctx context.Context, shortCode string) error
	Close()
}

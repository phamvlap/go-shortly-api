package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/dgraph-io/ristretto/v2"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/domain/url"
	"github.com/redis/go-redis/v9"
)

const (
	urlCacheKeyPrefix       = "url:"
	notFoundSentinel        = "__NULL__"
	defaultL1MaxCost        = 1000
	defaultL1NumCounters    = 10 * defaultL1MaxCost
	defaultL1BufferItems    = 64
	defaultL1NotFoundMaxTTL = 30 * time.Second
)

type l1Entry struct {
	entity url.URL
	isNil  bool
}

type MultiTierURLCache struct {
	redisClient *redis.Client
	l1Cache     *ristretto.Cache[string, l1Entry]
	l1TTL       time.Duration
}

var _ ports.URLCache = (*MultiTierURLCache)(nil)

func NewMultiTierURLCache(client *redis.Client, l1TTL time.Duration) (*MultiTierURLCache, error) {
	l1Cache, err := ristretto.NewCache(&ristretto.Config[string, l1Entry]{
		NumCounters:        defaultL1NumCounters,
		MaxCost:            defaultL1MaxCost,
		BufferItems:        defaultL1BufferItems,
		IgnoreInternalCost: true,
	})
	if err != nil {
		return nil, fmt.Errorf("init ristretto L1 URL cache: %w", err)
	}

	return &MultiTierURLCache{
		redisClient: client,
		l1Cache:     l1Cache,
		l1TTL:       l1TTL,
	}, nil
}

func (c *MultiTierURLCache) Close() {
	if c.l1Cache != nil {
		c.l1Cache.Close()
	}
}

func (c *MultiTierURLCache) Get(ctx context.Context, shortCode string) (*url.URL, ports.CacheResult, error) {
	// Check L1 cache first
	if entry, found := c.l1Cache.Get(shortCode); found {
		if entry.isNil {
			return nil, ports.CacheNotFoundSentinel, nil
		}
		entityCopy := entry.entity
		return &entityCopy, ports.CacheHit, nil
	}

	if c.redisClient == nil {
		return nil, ports.CacheMiss, nil
	}

	// If not found in L1 cache or expired, check Redis (L2 cache)
	key := urlCacheKey(shortCode)
	result, err := c.redisClient.Get(ctx, key).Result()
	if err != nil {
		if !errors.Is(err, redis.Nil) {
			slog.WarnContext(ctx, "redis L2 URL cache get failed", "short_code", shortCode, "error", err)
		}
		return nil, ports.CacheMiss, nil
	}

	// If the result is the notFoundSentinel, promote to L1 with capped TTL
	if result == notFoundSentinel {
		ttl := c.effectiveL1TTLFromRedis(ctx, key, defaultL1NotFoundMaxTTL)
		c.setL1(shortCode, l1Entry{isNil: true}, ttl)
		return nil, ports.CacheNotFoundSentinel, nil
	}

	var urlEntity url.URL
	if err := json.Unmarshal([]byte(result), &urlEntity); err != nil {
		slog.WarnContext(ctx, "corrupt URL entry in redis cache, evicting", "short_code", shortCode, "error", err)
		if delErr := c.redisClient.Del(ctx, key).Err(); delErr != nil {
			slog.WarnContext(ctx, "failed to delete corrupt URL entry from redis cache", "short_code", shortCode, "error", delErr)
		}
		return nil, ports.CacheMiss, nil
	}

	// Populate the L1 cache with the result from Redis
	ttl := c.effectiveL1TTLFromRedis(ctx, key, c.l1TTL)
	c.setL1(shortCode, l1Entry{entity: urlEntity}, ttl)

	entityCopy := urlEntity
	return &entityCopy, ports.CacheHit, nil
}

func (c *MultiTierURLCache) Set(ctx context.Context, shortCode string, entity *url.URL, ttl time.Duration) error {
	if entity == nil {
		return nil
	}

	// Set in L1 cache with capped TTL
	c.setL1(shortCode, l1Entry{entity: *entity}, c.capL1TTL(ttl))

	if c.redisClient == nil {
		return nil
	}

	// Set in Redis (L2 cache)
	key := urlCacheKey(shortCode)

	data, err := json.Marshal(entity)
	if err != nil {
		return err
	}

	return c.redisClient.Set(ctx, key, data, ttl).Err()
}

func (c *MultiTierURLCache) SetNotFound(ctx context.Context, shortCode string, ttl time.Duration) error {
	// Set in L1 cache as a nil entry with capped TTL
	c.setL1(shortCode, l1Entry{isNil: true}, c.capL1TTL(ttl))

	if c.redisClient == nil {
		return nil
	}

	// Set in Redis (L2 cache) with the notFoundSentinel
	key := urlCacheKey(shortCode)
	return c.redisClient.Set(ctx, key, notFoundSentinel, ttl).Err()
}

func (c *MultiTierURLCache) Delete(ctx context.Context, shortCode string) error {
	// Delete from L1 cache and flush immediately for low-QPS invalidations
	c.l1Cache.Del(shortCode)
	c.l1Cache.Wait()

	if c.redisClient == nil {
		return nil
	}

	// Delete from Redis (L2 cache)
	key := urlCacheKey(shortCode)
	return c.redisClient.Del(ctx, key).Err()
}

func urlCacheKey(shortCode string) string {
	return urlCacheKeyPrefix + shortCode
}

func (c *MultiTierURLCache) setL1(shortCode string, entry l1Entry, ttl time.Duration) {
	if ttl <= 0 {
		return
	}
	c.l1Cache.SetWithTTL(shortCode, entry, 1, ttl)
}

// capL1TTL clamps ttl to the configured L1 upper bound (c.l1TTL), preserving
// shorter TTLs (e.g., negative-cache sentinels or soon-to-expire URLs) and
// returning 0 for non-positive durations so expired entries are not cached.
func (c *MultiTierURLCache) capL1TTL(ttl time.Duration) time.Duration {
	if ttl <= 0 {
		return 0
	}
	if c.l1TTL > 0 && ttl > c.l1TTL {
		return c.l1TTL
	}
	return ttl
}

// effectiveL1TTLFromRedis queries the key's remaining TTL in Redis via PTTL and
// caps it with c.l1TTL so promoted L1 entries do not outlive their L2 expiration.
// If PTTL fails or the key has no positive TTL, it falls back to capL1TTL(fallback).
func (c *MultiTierURLCache) effectiveL1TTLFromRedis(ctx context.Context, key string, fallback time.Duration) time.Duration {
	pttl, err := c.redisClient.PTTL(ctx, key).Result()
	if err != nil || pttl <= 0 {
		return c.capL1TTL(fallback)
	}
	return c.capL1TTL(pttl)
}

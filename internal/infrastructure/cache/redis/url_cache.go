package redis

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"time"

	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/domain/url"
	"github.com/redis/go-redis/v9"
)

const (
	urlCacheKeyPrefix = "url:"
	notFoundSentinel  = "__NULL__"
)

type l1Entry struct {
	entity    *url.URL
	isNil     bool
	expiresAt time.Time
}

type MultiTierURLCache struct {
	redisClient *redis.Client
	l1Mutex     sync.RWMutex
	l1Cache     map[string]l1Entry
	l1TTL       time.Duration
}

func NewMultiTierURLCache(client *redis.Client, l1TTL time.Duration) *MultiTierURLCache {
	cache := &MultiTierURLCache{
		redisClient: client,
		l1Cache:     make(map[string]l1Entry),
		l1TTL:       l1TTL,
	}

	// Start a goroutine to periodically clean up expired entries in the L1 cache
	go func() {
		ticker := time.NewTicker(30 * time.Second)

		for range ticker.C {
			now := time.Now()
			cache.l1Mutex.Lock()
			for key, entry := range cache.l1Cache {
				if entry.expiresAt.Before(now) {
					delete(cache.l1Cache, key)
				}
			}
			cache.l1Mutex.Unlock()
		}
	}()

	return cache
}

func (c *MultiTierURLCache) Get(ctx context.Context, shortCode string) (*url.URL, ports.CacheResult, error) {
	now := time.Now()

	// Check L1 cache first
	c.l1Mutex.RLock()
	entry, found := c.l1Cache[shortCode]
	c.l1Mutex.RUnlock()

	if found && entry.expiresAt.After(now) {
		if entry.isNil {
			return nil, ports.CacheNotFoundSentinel, nil
		}
		return entry.entity, ports.CacheHit, nil
	}

	// If not found in L1 cache or expired, check Redis (L2 cache)
	key := urlCacheKeyPrefix + shortCode
	result, err := c.redisClient.Get(ctx, key).Result()

	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, ports.CacheMiss, nil
		}
		return nil, ports.CacheMiss, nil
	}

	// If the result is the notFoundSentinel, treat it as a cache miss for a non-existent URL
	if result == notFoundSentinel {
		c.setL1(shortCode, nil, true, c.l1TTL)
		return nil, ports.CacheNotFoundSentinel, nil
	}

	var urlEntity url.URL
	if err := json.Unmarshal([]byte(result), &urlEntity); err != nil {
		return nil, ports.CacheMiss, err
	}

	// Populate the L1 cache with the result from Redis
	c.setL1(shortCode, &urlEntity, false, c.l1TTL)

	return &urlEntity, ports.CacheHit, nil
}

func (c *MultiTierURLCache) Set(ctx context.Context, shortCode string, entity *url.URL, ttl time.Duration) error {
	// Set in L1 cache
	c.setL1(shortCode, entity, false, ttl)

	// Set in Redis (L2 cache)
	key := urlCacheKeyPrefix + shortCode

	data, err := json.Marshal(entity)
	if err != nil {
		return err
	}

	return c.redisClient.Set(ctx, key, data, ttl).Err()
}

func (c *MultiTierURLCache) SetNotFound(ctx context.Context, shortCode string, ttl time.Duration) error {
	// Set in L1 cache as a nil entry
	c.setL1(shortCode, nil, true, ttl)

	// Set in Redis (L2 cache) with the notFoundSentinel
	key := urlCacheKeyPrefix + shortCode
	return c.redisClient.Set(ctx, key, notFoundSentinel, ttl).Err()
}

func (c *MultiTierURLCache) Delete(ctx context.Context, shortCode string) error {
	// Delete from L1 cache
	c.l1Mutex.Lock()
	delete(c.l1Cache, shortCode)
	c.l1Mutex.Unlock()

	// Delete from Redis (L2 cache)
	key := urlCacheKeyPrefix + shortCode
	return c.redisClient.Del(ctx, key).Err()
}

func (c *MultiTierURLCache) setL1(shortCode string, entity *url.URL, isNil bool, ttl time.Duration) {
	c.l1Mutex.Lock()
	defer c.l1Mutex.Unlock()

	c.l1Cache[shortCode] = l1Entry{
		entity:    entity,
		isNil:     isNil,
		expiresAt: time.Now().Add(ttl),
	}
}

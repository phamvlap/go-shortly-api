package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/dgraph-io/ristretto/v2"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/domain/url"
	"github.com/redis/go-redis/v9"
)

const (
	urlCacheKeyPrefix       = "url:"
	urlInvalidateChannel    = "shortly:cache:url:invalidate"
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

// MultiTierURLCache implements a two-tier URL cache composed of a local
// in-memory Ristretto L1 cache in front of a shared Redis L2 cache, with
// Redis Pub/Sub fan-out to evict L1 entries across API replicas on mutation.
type MultiTierURLCache struct {
	redisClient *redis.Client
	l1Cache     *ristretto.Cache[string, l1Entry]
	l1TTL       time.Duration

	subMu     sync.Mutex
	subCancel context.CancelFunc
	pubsub    *redis.PubSub
	subWG     sync.WaitGroup
}

var _ ports.URLCache = (*MultiTierURLCache)(nil)

// NewMultiTierURLCache constructs a MultiTierURLCache with a bounded Ristretto
// L1 cache capped at l1TTL. Passing a nil client runs L1-only (useful in tests).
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

// StartInvalidationSubscriber subscribes to the Redis Pub/Sub invalidation
// channel and starts a background goroutine that evicts incoming short codes
// from this node's local L1 cache. It is a safe no-op when redisClient is nil
// or when the subscriber has already been started.
func (c *MultiTierURLCache) StartInvalidationSubscriber(ctx context.Context) error {
	if c.redisClient == nil {
		return nil
	}

	c.subMu.Lock()
	defer c.subMu.Unlock()

	if c.pubsub != nil {
		return nil
	}

	subCtx, cancel := context.WithCancel(ctx)
	pubsub := c.redisClient.Subscribe(subCtx, urlInvalidateChannel)

	// Wait for Redis to confirm the subscription before returning so callers
	// know invalidation messages will be received immediately.
	if _, err := pubsub.Receive(subCtx); err != nil {
		_ = pubsub.Close()
		cancel()
		return fmt.Errorf("subscribe url cache invalidation channel: %w", err)
	}

	c.subCancel = cancel
	c.pubsub = pubsub
	c.subWG.Add(1)
	go c.runInvalidationLoop(subCtx, pubsub)

	return nil
}

// runInvalidationLoop listens for published short codes on pubsub and evicts
// each one from the local Ristretto L1 cache until ctx is canceled or the
// subscription channel closes.
func (c *MultiTierURLCache) runInvalidationLoop(ctx context.Context, pubsub *redis.PubSub) {
	defer c.subWG.Done()

	ch := pubsub.Channel()
	for {
		select {
		case <-ctx.Done():
			return
		case msg, ok := <-ch:
			if !ok {
				return
			}
			if msg == nil || msg.Payload == "" {
				continue
			}
			c.l1Cache.Del(msg.Payload)
			c.l1Cache.Wait()
		}
	}
}

// Close stops the Redis Pub/Sub invalidation subscriber (waiting for its
// goroutine to exit cleanly) and closes the local Ristretto L1 cache.
func (c *MultiTierURLCache) Close() {
	c.subMu.Lock()
	cancel := c.subCancel
	pubsub := c.pubsub
	c.subCancel = nil
	c.pubsub = nil
	c.subMu.Unlock()

	if cancel != nil {
		cancel()
	}
	if pubsub != nil {
		_ = pubsub.Close()
	}
	c.subWG.Wait()

	if c.l1Cache != nil {
		c.l1Cache.Close()
	}
}

// Get looks up shortCode in L1 first, falling back to Redis L2 on a miss and
// promoting L2 hits (or negative-cache sentinels) into L1 with a PTTL-capped TTL.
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

// Set stores entity in local L1 (capped at l1TTL) and Redis L2 for ttl.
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

// SetNotFound caches a negative-lookup sentinel in both L1 and Redis L2 to
// shield Postgres from repeated misses on unknown, disabled, or expired codes.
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

// Delete synchronously evicts shortCode from local L1, deletes the key from
// Redis L2, and broadcasts an invalidation message on Redis Pub/Sub (best-effort)
// so peer API replicas evict their own L1 caches immediately.
func (c *MultiTierURLCache) Delete(ctx context.Context, shortCode string) error {
	// Delete from L1 cache and flush immediately for low-QPS invalidations
	c.l1Cache.Del(shortCode)
	c.l1Cache.Wait()

	if c.redisClient == nil {
		return nil
	}

	// Delete from Redis (L2 cache)
	key := urlCacheKey(shortCode)
	if err := c.redisClient.Del(ctx, key).Err(); err != nil {
		return err
	}

	// Broadcast invalidation to peer replicas (best-effort; do not fail L2 delete)
	if err := c.redisClient.Publish(ctx, urlInvalidateChannel, shortCode).Err(); err != nil {
		slog.WarnContext(ctx, "failed to publish URL cache invalidation", "short_code", shortCode, "error", err)
	}

	return nil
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

package redis

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/domain/url"
	goredis "github.com/redis/go-redis/v9"
)

func TestMultiTierURLCache_L1Behavior(t *testing.T) {
	t.Run("sets and gets URL with capped L1 TTL and copy isolation", func(t *testing.T) {
		cache, err := NewMultiTierURLCache(nil, 200*time.Millisecond)
		if err != nil {
			t.Fatalf("NewMultiTierURLCache failed: %v", err)
		}
		defer cache.Close()

		entity := &url.URL{
			ID:          uuid.New(),
			UserID:      uuid.New(),
			ShortCode:   "abc1234",
			OriginalURL: "https://example.com",
			Status:      url.StatusActive,
		}

		if err := cache.Set(context.Background(), "abc1234", entity, 24*time.Hour); err != nil {
			t.Fatalf("Set failed: %v", err)
		}
		cache.l1Cache.Wait()

		// Verify L1 TTL was capped to l1TTL (<= 200ms), not 24h
		ttl, ok := cache.l1Cache.GetTTL("abc1234")
		if !ok {
			t.Fatal("expected TTL to be present in L1")
		}
		if ttl > 200*time.Millisecond {
			t.Fatalf("expected L1 TTL <= 200ms, got %v", ttl)
		}

		got, res, err := cache.Get(context.Background(), "abc1234")
		if err != nil {
			t.Fatalf("Get failed: %v", err)
		}
		if res != ports.CacheHit || got == nil || got.OriginalURL != "https://example.com" {
			t.Fatalf("expected CacheHit with https://example.com, got (%v, %+v)", res, got)
		}

		// Mutating returned pointer must not mutate cached entry
		got.OriginalURL = "https://mutated.example.com"
		gotAgain, _, _ := cache.Get(context.Background(), "abc1234")
		if gotAgain.OriginalURL != "https://example.com" {
			t.Fatalf("cached entry was mutated via returned pointer: got %q", gotAgain.OriginalURL)
		}
	})

	t.Run("SetNotFound caches sentinel with capped TTL", func(t *testing.T) {
		cache, err := NewMultiTierURLCache(nil, 1*time.Minute)
		if err != nil {
			t.Fatalf("NewMultiTierURLCache failed: %v", err)
		}
		defer cache.Close()

		if err := cache.SetNotFound(context.Background(), "missing1", 30*time.Second); err != nil {
			t.Fatalf("SetNotFound failed: %v", err)
		}
		cache.l1Cache.Wait()

		ttl, ok := cache.l1Cache.GetTTL("missing1")
		if !ok {
			t.Fatal("expected TTL to be present in L1")
		}
		if ttl > 30*time.Second {
			t.Fatalf("expected L1 TTL <= 30s, got %v", ttl)
		}

		got, res, err := cache.Get(context.Background(), "missing1")
		if err != nil {
			t.Fatalf("Get failed: %v", err)
		}
		if res != ports.CacheNotFoundSentinel || got != nil {
			t.Fatalf("expected CacheNotFoundSentinel, got (%v, %+v)", res, got)
		}
	})

	t.Run("Delete immediately evicts entry from L1", func(t *testing.T) {
		cache, err := NewMultiTierURLCache(nil, 1*time.Minute)
		if err != nil {
			t.Fatalf("NewMultiTierURLCache failed: %v", err)
		}
		defer cache.Close()

		entity := &url.URL{
			ID:          uuid.New(),
			ShortCode:   "del1234",
			OriginalURL: "https://example.com/delete-me",
			Status:      url.StatusActive,
		}
		if err := cache.Set(context.Background(), "del1234", entity, 1*time.Hour); err != nil {
			t.Fatalf("Set failed: %v", err)
		}
		cache.l1Cache.Wait()

		if err := cache.Delete(context.Background(), "del1234"); err != nil {
			t.Fatalf("Delete failed: %v", err)
		}

		got, res, err := cache.Get(context.Background(), "del1234")
		if err != nil {
			t.Fatalf("Get failed: %v", err)
		}
		if res != ports.CacheMiss || got != nil {
			t.Fatalf("expected CacheMiss after Delete, got (%v, %+v)", res, got)
		}
	})

	t.Run("Set with nil entity or non-positive TTL is a safe no-op", func(t *testing.T) {
		cache, err := NewMultiTierURLCache(nil, time.Minute)
		if err != nil {
			t.Fatalf("NewMultiTierURLCache failed: %v", err)
		}
		defer cache.Close()

		if err := cache.Set(context.Background(), "nil1", nil, time.Minute); err != nil {
			t.Fatalf("expected nil error for nil entity, got %v", err)
		}
		if err := cache.Set(context.Background(), "zero1", &url.URL{ShortCode: "zero1"}, 0); err != nil {
			t.Fatalf("expected nil error for zero TTL, got %v", err)
		}
		cache.l1Cache.Wait()

		if _, res, _ := cache.Get(context.Background(), "nil1"); res != ports.CacheMiss {
			t.Fatalf("expected CacheMiss for nil1, got %v", res)
		}
		if _, res, _ := cache.Get(context.Background(), "zero1"); res != ports.CacheMiss {
			t.Fatalf("expected CacheMiss for zero1, got %v", res)
		}
	})
}

func TestMultiTierURLCache_L2RedisBehavior(t *testing.T) {
	newTestCache := func(t *testing.T, l1TTL time.Duration) (*miniredis.Miniredis, *goredis.Client, *MultiTierURLCache) {
		t.Helper()
		mr := miniredis.RunT(t)
		client := goredis.NewClient(&goredis.Options{Addr: mr.Addr()})
		t.Cleanup(func() { _ = client.Close() })

		cache, err := NewMultiTierURLCache(client, l1TTL)
		if err != nil {
			t.Fatalf("NewMultiTierURLCache failed: %v", err)
		}
		t.Cleanup(cache.Close)
		return mr, client, cache
	}

	t.Run("L1 miss promotes L2 hit into L1 with PTTL-capped TTL", func(t *testing.T) {
		mr, _, cache := newTestCache(t, 5*time.Minute)
		entity := &url.URL{
			ID:          uuid.New(),
			UserID:      uuid.New(),
			ShortCode:   "l2hit1",
			OriginalURL: "https://l2.example.com",
			Status:      url.StatusActive,
		}
		raw, _ := json.Marshal(entity)
		_ = mr.Set("url:l2hit1", string(raw))
		mr.SetTTL("url:l2hit1", 10*time.Second)

		got, res, err := cache.Get(context.Background(), "l2hit1")
		if err != nil || res != ports.CacheHit || got == nil || got.OriginalURL != "https://l2.example.com" {
			t.Fatalf("got (%+v, %v, %v), want L2 CacheHit", got, res, err)
		}
		cache.l1Cache.Wait()

		ttl, ok := cache.l1Cache.GetTTL("l2hit1")
		if !ok || ttl > 10*time.Second {
			t.Fatalf("expected L1 promoted TTL <= 10s, got ok=%v ttl=%v", ok, ttl)
		}

		// Subsequent Get should serve from L1 even if Redis key is deleted.
		mr.Del("url:l2hit1")
		gotL1, resL1, err := cache.Get(context.Background(), "l2hit1")
		if err != nil || resL1 != ports.CacheHit || gotL1.OriginalURL != "https://l2.example.com" {
			t.Fatalf("expected L1 hit after promotion, got (%+v, %v, %v)", gotL1, resL1, err)
		}
	})

	t.Run("L2 not-found sentinel promotes to L1", func(t *testing.T) {
		mr, _, cache := newTestCache(t, 5*time.Minute)
		_ = mr.Set("url:nf1", notFoundSentinel) // no TTL -> tests fallback capL1TTL(defaultL1NotFoundMaxTTL)

		got, res, err := cache.Get(context.Background(), "nf1")
		if err != nil || res != ports.CacheNotFoundSentinel || got != nil {
			t.Fatalf("expected CacheNotFoundSentinel, got (%+v, %v, %v)", got, res, err)
		}
		cache.l1Cache.Wait()

		ttl, ok := cache.l1Cache.GetTTL("nf1")
		if !ok || ttl > defaultL1NotFoundMaxTTL {
			t.Fatalf("expected L1 sentinel TTL <= %v, got ok=%v ttl=%v", defaultL1NotFoundMaxTTL, ok, ttl)
		}
	})

	t.Run("L2 miss returns CacheMiss", func(t *testing.T) {
		_, _, cache := newTestCache(t, time.Minute)
		got, res, err := cache.Get(context.Background(), "doesnotexist")
		if err != nil || res != ports.CacheMiss || got != nil {
			t.Fatalf("expected CacheMiss, got (%+v, %v, %v)", got, res, err)
		}
	})

	t.Run("corrupt JSON in Redis is evicted and returns CacheMiss", func(t *testing.T) {
		mr, _, cache := newTestCache(t, time.Minute)
		_ = mr.Set("url:corrupt1", "{not-valid-json")

		got, res, err := cache.Get(context.Background(), "corrupt1")
		if err != nil || res != ports.CacheMiss || got != nil {
			t.Fatalf("expected CacheMiss on corrupt JSON, got (%+v, %v, %v)", got, res, err)
		}
		if mr.Exists("url:corrupt1") {
			t.Fatal("expected corrupt key to be evicted from Redis")
		}
	})

	t.Run("Set, SetNotFound, and Delete synchronize both L1 and L2", func(t *testing.T) {
		mr, _, cache := newTestCache(t, time.Minute)
		entity := &url.URL{ID: uuid.New(), ShortCode: "sync1", OriginalURL: "https://sync.example.com", Status: url.StatusActive}

		if err := cache.Set(context.Background(), "sync1", entity, time.Hour); err != nil {
			t.Fatalf("Set failed: %v", err)
		}
		if !mr.Exists("url:sync1") {
			t.Fatal("expected url:sync1 in Redis")
		}

		if err := cache.Delete(context.Background(), "sync1"); err != nil {
			t.Fatalf("Delete failed: %v", err)
		}
		if mr.Exists("url:sync1") {
			t.Fatal("expected url:sync1 deleted from Redis")
		}

		if err := cache.SetNotFound(context.Background(), "miss99", 30*time.Second); err != nil {
			t.Fatalf("SetNotFound failed: %v", err)
		}
		val, err := mr.Get("url:miss99")
		if err != nil || val != notFoundSentinel {
			t.Fatalf("expected sentinel in Redis, got (%q, %v)", val, err)
		}
	})

	t.Run("Redis unavailable: Get degrades to CacheMiss, Set/SetNotFound/Delete return error", func(t *testing.T) {
		mr, _, cache := newTestCache(t, time.Minute)
		mr.Close()

		got, res, err := cache.Get(context.Background(), "down1")
		if err != nil || res != ports.CacheMiss || got != nil {
			t.Fatalf("expected graceful CacheMiss on Redis failure, got (%+v, %v, %v)", got, res, err)
		}
		if err := cache.Set(context.Background(), "down2", &url.URL{ShortCode: "down2"}, time.Minute); err == nil {
			t.Fatal("expected Set error when Redis is down")
		}
		if err := cache.SetNotFound(context.Background(), "down3", time.Minute); err == nil {
			t.Fatal("expected SetNotFound error when Redis is down")
		}
		if err := cache.Delete(context.Background(), "down2"); err == nil {
			t.Fatal("expected Delete error when Redis is down")
		}
	})
}

func TestMultiTierURLCache_CrossNodePubSubInvalidation(t *testing.T) {
	t.Run("Delete on replica A evicts L1 cache on replica B via Redis Pub/Sub", func(t *testing.T) {
		mr := miniredis.RunT(t)

		clientA := goredis.NewClient(&goredis.Options{Addr: mr.Addr()})
		t.Cleanup(func() { _ = clientA.Close() })
		clientB := goredis.NewClient(&goredis.Options{Addr: mr.Addr()})
		t.Cleanup(func() { _ = clientB.Close() })

		cacheA, err := NewMultiTierURLCache(clientA, 5*time.Minute)
		if err != nil {
			t.Fatalf("NewMultiTierURLCache A failed: %v", err)
		}
		t.Cleanup(cacheA.Close)

		cacheB, err := NewMultiTierURLCache(clientB, 5*time.Minute)
		if err != nil {
			t.Fatalf("NewMultiTierURLCache B failed: %v", err)
		}
		t.Cleanup(cacheB.Close)

		ctx := context.Background()
		if err := cacheA.StartInvalidationSubscriber(ctx); err != nil {
			t.Fatalf("start subscriber A failed: %v", err)
		}
		if err := cacheB.StartInvalidationSubscriber(ctx); err != nil {
			t.Fatalf("start subscriber B failed: %v", err)
		}

		// Calling StartInvalidationSubscriber twice is an idempotent no-op.
		if err := cacheB.StartInvalidationSubscriber(ctx); err != nil {
			t.Fatalf("second start subscriber B failed: %v", err)
		}

		entity := &url.URL{
			ID:          uuid.New(),
			UserID:      uuid.New(),
			ShortCode:   "shared1",
			OriginalURL: "https://example.com/v1",
			Status:      url.StatusActive,
		}

		// Seed L1 + L2 via replica A, then warm replica B's L1 cache via Get.
		if err := cacheA.Set(ctx, "shared1", entity, time.Hour); err != nil {
			t.Fatalf("Set on A failed: %v", err)
		}
		cacheA.l1Cache.Wait()

		gotB, resB, err := cacheB.Get(ctx, "shared1")
		if err != nil || resB != ports.CacheHit || gotB == nil || gotB.OriginalURL != "https://example.com/v1" {
			t.Fatalf("expected CacheHit on B, got (%+v, %v, %v)", gotB, resB, err)
		}
		cacheB.l1Cache.Wait()

		// Delete on replica A; replica B should evict its local L1 via Pub/Sub.
		if err := cacheA.Delete(ctx, "shared1"); err != nil {
			t.Fatalf("Delete on A failed: %v", err)
		}

		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			if _, res, _ := cacheB.Get(ctx, "shared1"); res == ports.CacheMiss {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}

		t.Fatal("expected replica B L1 cache to be evicted via Redis Pub/Sub within timeout")
	})

	t.Run("StartInvalidationSubscriber is a safe no-op when redisClient is nil", func(t *testing.T) {
		cache, err := NewMultiTierURLCache(nil, time.Minute)
		if err != nil {
			t.Fatalf("NewMultiTierURLCache failed: %v", err)
		}
		defer cache.Close()

		if err := cache.StartInvalidationSubscriber(context.Background()); err != nil {
			t.Fatalf("expected nil error for nil redis client, got %v", err)
		}
	})
}

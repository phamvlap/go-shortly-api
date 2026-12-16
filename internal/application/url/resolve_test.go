package url

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	domainurl "github.com/phamvlap/shortly-api/internal/domain/url"
)

type spyURLCache struct {
	mu             sync.Mutex
	getCalled      bool
	getEntity      *domainurl.URL
	getResult      ports.CacheResult
	getErr         error
	setErr         error
	setNotFoundErr error
	setTTL         time.Duration
	setCalls       int
	notFoundCalls  int
}

func (s *spyURLCache) Get(context.Context, string) (*domainurl.URL, ports.CacheResult, error) {
	s.mu.Lock()
	s.getCalled = true
	entity := s.getEntity
	res := s.getResult
	err := s.getErr
	s.mu.Unlock()
	if err != nil {
		return nil, ports.CacheMiss, err
	}
	if entity != nil {
		return entity, ports.CacheHit, nil
	}
	if res == ports.CacheNotFoundSentinel {
		return nil, ports.CacheNotFoundSentinel, nil
	}
	return nil, ports.CacheMiss, nil
}
func (s *spyURLCache) Set(_ context.Context, _ string, _ *domainurl.URL, ttl time.Duration) error {
	s.mu.Lock()
	s.setCalls++
	s.setTTL = ttl
	err := s.setErr
	s.mu.Unlock()
	return err
}
func (s *spyURLCache) SetNotFound(context.Context, string, time.Duration) error {
	s.mu.Lock()
	s.notFoundCalls++
	err := s.setNotFoundErr
	s.mu.Unlock()
	return err
}
func (s *spyURLCache) Delete(context.Context, string) error { return nil }
func (s *spyURLCache) Close()                               {}

type spyClickTracker struct {
	mu     sync.Mutex
	events []ports.RawClick
}

func (s *spyClickTracker) Track(event ports.RawClick) {
	s.mu.Lock()
	s.events = append(s.events, event)
	s.mu.Unlock()
}

func TestResolveURLUseCase_Execute_RejectsInvalidShortCodes(t *testing.T) {
	invalidCodes := []struct {
		name string
		code string
	}{
		{name: "empty", code: ""},
		{name: "favicon", code: "favicon.ico"},
		{name: "robots", code: "robots.txt"},
		{name: "hyphenated path", code: "wp-admin"},
		{name: "spaces", code: "abc 123"},
		{name: "exceeds max length", code: strings.Repeat("a", domainurl.MaxShortCodeLength+1)},
	}

	for _, tc := range invalidCodes {
		t.Run(tc.name, func(t *testing.T) {
			repoCalled := false
			repo := &stubURLRepository{
				resolveFn: func(context.Context, string) (*domainurl.URL, error) {
					repoCalled = true
					return nil, nil
				},
			}
			cache := &spyURLCache{}
			uc := NewResolveURLUseCase(repo, cache, nil)

			_, err := uc.Execute(context.Background(), ResolveURLInput{ShortCode: tc.code})
			if !errors.Is(err, domainurl.ErrURLNotFound) {
				t.Fatalf("expected ErrURLNotFound for %q, got %v", tc.code, err)
			}
			if cache.getCalled {
				t.Fatalf("expected cache not to be queried for invalid short code %q", tc.code)
			}
			if repoCalled {
				t.Fatalf("expected repository not to be queried for invalid short code %q", tc.code)
			}
		})
	}
}

func TestResolveURLUseCase_Execute_Hardening(t *testing.T) {
	t.Run("degrades gracefully when cache Get and Set fail and populates ClickEvent.URLID", func(t *testing.T) {
		urlID := uuid.New()
		repo := &stubURLRepository{
			resolveFn: func(context.Context, string) (*domainurl.URL, error) {
				return &domainurl.URL{
					ID:          urlID,
					ShortCode:   "abc1234",
					OriginalURL: "https://example.com/ok",
					Status:      domainurl.StatusActive,
				}, nil
			},
		}
		cache := &spyURLCache{
			getErr: errors.New("redis read timeout"),
			setErr: errors.New("redis write timeout"),
		}
		tracker := &spyClickTracker{}
		uc := NewResolveURLUseCase(repo, cache, tracker)

		got, err := uc.Execute(context.Background(), ResolveURLInput{
			ShortCode: "abc1234",
			IPAddress: "127.0.0.1",
			UserAgent: "test-agent",
			Referer:   "https://ref.example.com",
		})
		if err != nil {
			t.Fatalf("expected redirect to succeed despite cache errors, got %v", err)
		}
		if got != "https://example.com/ok" {
			t.Fatalf("expected https://example.com/ok, got %q", got)
		}
		if len(tracker.events) != 1 || tracker.events[0].URLID != urlID || tracker.events[0].EventID == uuid.Nil {
			t.Fatalf("expected RawClick with URLID %s and non-nil EventID, got %+v", urlID, tracker.events)
		}
	})

	t.Run("caps cache TTL to URL ExpiresAt", func(t *testing.T) {
		expiresAt := time.Now().UTC().Add(5 * time.Minute)
		repo := &stubURLRepository{
			resolveFn: func(context.Context, string) (*domainurl.URL, error) {
				return &domainurl.URL{
					ID:          uuid.New(),
					ShortCode:   "soon123",
					OriginalURL: "https://example.com/soon",
					Status:      domainurl.StatusActive,
					ExpiresAt:   &expiresAt,
				}, nil
			},
		}
		cache := &spyURLCache{}
		uc := NewResolveURLUseCase(repo, cache, nil)

		if _, err := uc.Execute(context.Background(), ResolveURLInput{ShortCode: "soon123"}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if cache.setCalls != 1 {
			t.Fatalf("expected 1 cache Set call, got %d", cache.setCalls)
		}
		if cache.setTTL <= 0 || cache.setTTL > 5*time.Minute {
			t.Fatalf("expected cache TTL <= 5m, got %v", cache.setTTL)
		}
	})

	t.Run("caches expired or disabled URL as not-found instead of active", func(t *testing.T) {
		past := time.Now().UTC().Add(-1 * time.Minute)
		for _, tc := range []struct {
			name   string
			entity *domainurl.URL
		}{
			{
				name: "expired",
				entity: &domainurl.URL{
					ID:          uuid.New(),
					ShortCode:   "exp1234",
					OriginalURL: "https://example.com/exp",
					Status:      domainurl.StatusActive,
					ExpiresAt:   &past,
				},
			},
			{
				name: "disabled",
				entity: &domainurl.URL{
					ID:          uuid.New(),
					ShortCode:   "dis1234",
					OriginalURL: "https://example.com/dis",
					Status:      domainurl.StatusDisabled,
				},
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				repo := &stubURLRepository{
					resolveFn: func(context.Context, string) (*domainurl.URL, error) {
						return tc.entity, nil
					},
				}
				cache := &spyURLCache{}
				uc := NewResolveURLUseCase(repo, cache, nil)

				_, err := uc.Execute(context.Background(), ResolveURLInput{ShortCode: tc.entity.ShortCode})
				if !errors.Is(err, domainurl.ErrURLNotFound) {
					t.Fatalf("expected ErrURLNotFound, got %v", err)
				}
				if cache.setCalls != 0 {
					t.Fatalf("expected inactive URL not to be cached as active, got %d Set calls", cache.setCalls)
				}
				if cache.notFoundCalls != 1 {
					t.Fatalf("expected 1 SetNotFound call, got %d", cache.notFoundCalls)
				}
			})
		}
	})

	t.Run("cancelled first caller does not abort coalesced second caller", func(t *testing.T) {
		started := make(chan struct{})
		release := make(chan struct{})
		var startOnce sync.Once

		repo := &stubURLRepository{
			resolveFn: func(ctx context.Context, _ string) (*domainurl.URL, error) {
				startOnce.Do(func() { close(started) })
				select {
				case <-release:
					return &domainurl.URL{
						ID:          uuid.New(),
						ShortCode:   "sf12345",
						OriginalURL: "https://example.com/sf",
						Status:      domainurl.StatusActive,
					}, nil
				case <-ctx.Done():
					return nil, ctx.Err()
				}
			},
		}
		uc := NewResolveURLUseCase(repo, &spyURLCache{}, nil)

		ctx1, cancel1 := context.WithCancel(context.Background())
		err1Ch := make(chan error, 1)
		go func() {
			_, err := uc.Execute(ctx1, ResolveURLInput{ShortCode: "sf12345"})
			err1Ch <- err
		}()

		<-started

		res2Ch := make(chan string, 1)
		err2Ch := make(chan error, 1)
		go func() {
			got, err := uc.Execute(context.Background(), ResolveURLInput{ShortCode: "sf12345"})
			if err != nil {
				err2Ch <- err
				return
			}
			res2Ch <- got
		}()

		// Cancel caller 1 while the DB query is in flight
		cancel1()
		if err := <-err1Ch; !errors.Is(err, context.Canceled) {
			t.Fatalf("expected caller 1 to receive context.Canceled, got %v", err)
		}

		// Release the DB query; caller 2 must still succeed
		close(release)
		select {
		case err := <-err2Ch:
			t.Fatalf("expected caller 2 to succeed, got error: %v", err)
		case got := <-res2Ch:
			if got != "https://example.com/sf" {
				t.Fatalf("expected https://example.com/sf, got %q", got)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("timed out waiting for caller 2")
		}
	})
}

func TestResolveURLUseCase_Execute_CacheHitsAndDBPaths(t *testing.T) {
	t.Run("active cache hit skips DB and tracks full ClickEvent", func(t *testing.T) {
		urlID := uuid.New()
		dbCalled := false
		repo := &stubURLRepository{
			resolveFn: func(context.Context, string) (*domainurl.URL, error) {
				dbCalled = true
				return nil, nil
			},
		}
		cache := &spyURLCache{
			getResult: ports.CacheHit,
			getEntity: &domainurl.URL{
				ID:          urlID,
				ShortCode:   strings.Repeat("A", domainurl.MaxShortCodeLength),
				OriginalURL: "https://cached.example.com",
				Status:      domainurl.StatusActive,
			},
		}
		tracker := &spyClickTracker{}
		uc := NewResolveURLUseCase(repo, cache, tracker)

		got, err := uc.Execute(context.Background(), ResolveURLInput{
			ShortCode: strings.Repeat("A", domainurl.MaxShortCodeLength),
			IPAddress: "203.0.113.5",
			UserAgent: "Mozilla/5.0",
			Referer:   "https://ref.example.org",
		})
		if err != nil || got != "https://cached.example.com" {
			t.Fatalf("got (%q, %v), want cached URL", got, err)
		}
		if dbCalled {
			t.Fatal("expected DB not to be queried on cache hit")
		}
		if len(tracker.events) != 1 {
			t.Fatalf("expected 1 click event, got %d", len(tracker.events))
		}
		ev := tracker.events[0]
		if ev.EventID == uuid.Nil || ev.URLID != urlID || ev.IPAddress != "203.0.113.5" || ev.UserAgent != "Mozilla/5.0" || ev.Referer != "https://ref.example.org" || ev.OccurredAt.IsZero() {
			t.Fatalf("unexpected click event: %+v", ev)
		}
	})

	t.Run("SkipTracking resolves URL without emitting click event", func(t *testing.T) {
		entity := &domainurl.URL{
			ID:          uuid.New(),
			ShortCode:   "skip123",
			OriginalURL: "https://example.com/skip",
			Status:      domainurl.StatusActive,
		}
		tracker := &spyClickTracker{}
		cache := &spyURLCache{getResult: ports.CacheHit, getEntity: entity}
		got, err := NewResolveURLUseCase(&stubURLRepository{}, cache, tracker).Execute(context.Background(), ResolveURLInput{
			ShortCode:    "skip123",
			SkipTracking: true,
		})
		if err != nil || got != "https://example.com/skip" {
			t.Fatalf("got (%q, %v), want resolved URL", got, err)
		}
		if len(tracker.events) != 0 {
			t.Fatalf("expected 0 click events when SkipTracking=true, got %d", len(tracker.events))
		}
	})

	t.Run("cache hit with expired or disabled URL returns ErrURLNotFound without tracking", func(t *testing.T) {
		past := time.Now().UTC().Add(-time.Minute)
		for _, entity := range []*domainurl.URL{
			{ID: uuid.New(), ShortCode: "exp1", OriginalURL: "https://a.com", Status: domainurl.StatusActive, ExpiresAt: &past},
			{ID: uuid.New(), ShortCode: "dis1", OriginalURL: "https://a.com", Status: domainurl.StatusDisabled},
		} {
			tracker := &spyClickTracker{}
			cache := &spyURLCache{getResult: ports.CacheHit, getEntity: entity}
			_, err := NewResolveURLUseCase(&stubURLRepository{}, cache, tracker).Execute(context.Background(), ResolveURLInput{ShortCode: entity.ShortCode})
			if !errors.Is(err, domainurl.ErrURLNotFound) || len(tracker.events) != 0 {
				t.Fatalf("expected ErrURLNotFound and 0 clicks, got err=%v clicks=%d", err, len(tracker.events))
			}
		}
	})

	t.Run("cache not-found sentinel returns ErrURLNotFound without DB query", func(t *testing.T) {
		dbCalled := false
		repo := &stubURLRepository{
			resolveFn: func(context.Context, string) (*domainurl.URL, error) {
				dbCalled = true
				return nil, nil
			},
		}
		cache := &spyURLCache{getResult: ports.CacheNotFoundSentinel}
		_, err := NewResolveURLUseCase(repo, cache, nil).Execute(context.Background(), ResolveURLInput{ShortCode: "missing1"})
		if !errors.Is(err, domainurl.ErrURLNotFound) || dbCalled {
			t.Fatalf("expected ErrURLNotFound without DB call, got err=%v dbCalled=%v", err, dbCalled)
		}
	})

	t.Run("DB ErrURLNotFound populates SetNotFound; unexpected DB error does not", func(t *testing.T) {
		cache := &spyURLCache{setNotFoundErr: errors.New("redis down")}
		repo := &stubURLRepository{
			resolveFn: func(context.Context, string) (*domainurl.URL, error) {
				return nil, domainurl.ErrURLNotFound
			},
		}
		_, err := NewResolveURLUseCase(repo, cache, nil).Execute(context.Background(), ResolveURLInput{ShortCode: "miss2"})
		if !errors.Is(err, domainurl.ErrURLNotFound) || cache.notFoundCalls != 1 {
			t.Fatalf("expected ErrURLNotFound + 1 SetNotFound call, got err=%v calls=%d", err, cache.notFoundCalls)
		}

		dbErr := errors.New("postgres down")
		cache2 := &spyURLCache{}
		repo2 := &stubURLRepository{
			resolveFn: func(context.Context, string) (*domainurl.URL, error) {
				return nil, dbErr
			},
		}
		_, err = NewResolveURLUseCase(repo2, cache2, nil).Execute(context.Background(), ResolveURLInput{ShortCode: "err2"})
		if !errors.Is(err, dbErr) || cache2.notFoundCalls != 0 {
			t.Fatalf("expected %v with 0 SetNotFound calls, got err=%v calls=%d", dbErr, err, cache2.notFoundCalls)
		}
	})

	t.Run("nil cache resolves directly from DB and caps long ExpiresAt TTL to 24h", func(t *testing.T) {
		farFuture := time.Now().UTC().Add(72 * time.Hour)
		repo := &stubURLRepository{
			resolveFn: func(context.Context, string) (*domainurl.URL, error) {
				return &domainurl.URL{
					ID:          uuid.New(),
					ShortCode:   "long123",
					OriginalURL: "https://long.example.com",
					Status:      domainurl.StatusActive,
					ExpiresAt:   &farFuture,
				}, nil
			},
		}

		got, err := NewResolveURLUseCase(repo, nil, nil).Execute(context.Background(), ResolveURLInput{ShortCode: "long123"})
		if err != nil || got != "https://long.example.com" {
			t.Fatalf("expected resolution with nil cache, got (%q, %v)", got, err)
		}

		cache := &spyURLCache{}
		if _, err := NewResolveURLUseCase(repo, cache, nil).Execute(context.Background(), ResolveURLInput{ShortCode: "long123"}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if cache.setTTL != defaultCacheDuration {
			t.Fatalf("expected cache TTL capped to %v, got %v", defaultCacheDuration, cache.setTTL)
		}
	})
}

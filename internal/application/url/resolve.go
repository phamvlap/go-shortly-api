package url

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/domain/url"
	"golang.org/x/sync/singleflight"
)

const (
	defaultCacheDuration            = 24 * time.Hour
	shortLivedNotFoundCacheDuration = 30 * time.Second
	defaultSingleflightTimeout      = 5 * time.Second
	maxShortCodeLength              = 32
)

type ResolveURLInput struct {
	ShortCode    string
	IPAddress    string
	UserAgent    string
	Referer      string
	SkipTracking bool
}

type ResolveURLUseCase struct {
	urlRepository ports.URLRepository
	urlCache      ports.URLCache
	clickTracker  ports.ClickTracker
	sfGroup       singleflight.Group
}

func NewResolveURLUseCase(urlRepository ports.URLRepository, urlCache ports.URLCache, clickTracker ports.ClickTracker) *ResolveURLUseCase {
	return &ResolveURLUseCase{
		urlRepository: urlRepository,
		urlCache:      urlCache,
		clickTracker:  clickTracker,
	}
}

func (uc *ResolveURLUseCase) Execute(ctx context.Context, input ResolveURLInput) (string, error) {
	if !isValidShortCode(input.ShortCode) {
		return "", url.ErrURLNotFound
	}

	// Check the cache first
	if uc.urlCache != nil {
		urlEntity, cacheResult, err := uc.urlCache.Get(ctx, input.ShortCode)
		if err != nil {
			slog.WarnContext(ctx, "URL cache get failed, falling back to database", "short_code", input.ShortCode, "error", err)
		} else {
			if cacheResult == ports.CacheNotFoundSentinel {
				return "", url.ErrURLNotFound
			}

			if cacheResult == ports.CacheHit && urlEntity != nil {
				return uc.handleResolvedURL(ctx, urlEntity, input)
			}
		}
	}

	ch := uc.sfGroup.DoChan(input.ShortCode, func() (any, error) {
		dbCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), defaultSingleflightTimeout)
		defer cancel()

		urlEntity, dbErr := uc.urlRepository.GetByShortCode(dbCtx, input.ShortCode)
		if dbErr != nil {
			if errors.Is(dbErr, url.ErrURLNotFound) {
				// Cache the not found result to prevent future database lookups
				uc.cacheNotFound(dbCtx, input.ShortCode)
			}
			return nil, dbErr
		}

		now := time.Now().UTC()
		if urlEntity.IsExpired(now) || urlEntity.IsDisabled() {
			uc.cacheNotFound(dbCtx, input.ShortCode)
			return nil, url.ErrURLNotFound
		}

		// Cache the resolved URL with TTL capped to ExpiresAt
		if ttl := computeCacheTTL(urlEntity.ExpiresAt, now); ttl > 0 {
			uc.cacheURL(dbCtx, input.ShortCode, urlEntity, ttl)
		}

		return urlEntity, nil
	})

	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case res := <-ch:
		if res.Err != nil {
			return "", res.Err
		}
		return uc.handleResolvedURL(ctx, res.Val.(*url.URL), input)
	}
}

func (uc *ResolveURLUseCase) handleResolvedURL(ctx context.Context, entity *url.URL, input ResolveURLInput) (string, error) {
	now := time.Now().UTC()

	// Check if the URL is expired
	if entity.IsExpired(now) {
		return "", url.ErrURLNotFound
	}

	// Check if the URL is disabled
	if entity.IsDisabled() {
		return "", url.ErrURLNotFound
	}

	// Track the click asynchronously (non-blocking, never errors)
	if uc.clickTracker != nil && !input.SkipTracking {
		eventID, err := uuid.NewV7()
		if err != nil {
			eventID = uuid.New()
		}
		uc.clickTracker.Track(
			ports.RawClick{
				EventID:    eventID,
				URLID:      entity.ID,
				ShortCode:  input.ShortCode,
				IPAddress:  input.IPAddress,
				UserAgent:  input.UserAgent,
				Referer:    input.Referer,
				OccurredAt: now,
			},
		)
	}

	return entity.OriginalURL, nil
}

func (uc *ResolveURLUseCase) cacheURL(ctx context.Context, shortCode string, entity *url.URL, ttl time.Duration) {
	if uc.urlCache == nil {
		return
	}
	if err := uc.urlCache.Set(ctx, shortCode, entity, ttl); err != nil {
		slog.WarnContext(ctx, "failed to cache resolved URL", "short_code", shortCode, "error", err)
	}
}

func (uc *ResolveURLUseCase) cacheNotFound(ctx context.Context, shortCode string) {
	if uc.urlCache == nil {
		return
	}
	if err := uc.urlCache.SetNotFound(ctx, shortCode, shortLivedNotFoundCacheDuration); err != nil {
		slog.WarnContext(ctx, "failed to cache not-found URL sentinel", "short_code", shortCode, "error", err)
	}
}

func computeCacheTTL(expiresAt *time.Time, now time.Time) time.Duration {
	if expiresAt == nil {
		return defaultCacheDuration
	}

	remaining := expiresAt.Sub(now)
	if remaining <= 0 {
		return 0
	}
	if remaining < defaultCacheDuration {
		return remaining
	}
	return defaultCacheDuration
}

func isValidShortCode(code string) bool {
	if len(code) == 0 || len(code) > maxShortCodeLength {
		return false
	}

	for _, c := range code {
		isDigit := c >= '0' && c <= '9'
		isUpper := c >= 'A' && c <= 'Z'
		isLower := c >= 'a' && c <= 'z'
		if !isDigit && !isUpper && !isLower {
			return false
		}
	}

	return true
}

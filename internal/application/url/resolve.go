package url

import (
	"context"
	"errors"
	"time"

	"github.com/golang/groupcache/singleflight"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/domain/url"
)

const (
	defaultCacheDuration            = 24 * time.Hour
	shortLivedNotFoundCacheDuration = 30 * time.Second
	maxShortCodeLength              = 32
)

type ResolveURLInput struct {
	ShortCode string
	IpAddress string
	UserAgent string
	Referer   string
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
	urlEntity, cacheResult, err := uc.urlCache.Get(ctx, input.ShortCode)
	if err != nil {
		return "", err
	}

	if cacheResult == ports.CacheNotFoundSentinel {
		return "", url.ErrURLNotFound
	}

	if cacheResult == ports.CacheHit && urlEntity != nil {
		return uc.handleResolvedURL(urlEntity, input.ShortCode, input.IpAddress, input.UserAgent, input.Referer)
	}

	val, err := uc.sfGroup.Do(input.ShortCode, func() (any, error) {
		urlEntity, dbErr := uc.urlRepository.GetByShortCode(ctx, input.ShortCode)
		if dbErr != nil {
			if errors.Is(dbErr, url.ErrURLNotFound) {
				// Cache the not found result to prevent future database lookups
				cacheErr := uc.urlCache.SetNotFound(ctx, input.ShortCode, shortLivedNotFoundCacheDuration)
				if cacheErr != nil {
					return nil, cacheErr
				}
			}
			return nil, dbErr
		}

		// Cache the resolved URL
		cacheErr := uc.urlCache.Set(ctx, input.ShortCode, urlEntity, defaultCacheDuration)
		if cacheErr != nil {
			return nil, cacheErr
		}
		return urlEntity, nil
	})

	if err != nil {
		return "", err
	}

	return uc.handleResolvedURL(val.(*url.URL), input.ShortCode, input.IpAddress, input.UserAgent, input.Referer)
}

func (uc *ResolveURLUseCase) handleResolvedURL(entity *url.URL, shortCode string, ipAddress string, userAgent string, referer string) (string, error) {
	now := time.Now().UTC()

	// Check if the URL is expired
	if entity.IsExpired(now) {
		return "", url.ErrURLNotFound
	}

	// Check if the URL is disabled
	if entity.IsDisabled() {
		return "", url.ErrURLNotFound
	}

	// Track the click asynchronously
	if uc.clickTracker != nil {
		uc.clickTracker.Track(
			ports.ClickEvent{
				ShortCode: shortCode,
				IPAddress: ipAddress,
				UserAgent: userAgent,
				Referer:   referer,
				Timestamp: now,
			},
		)
	}

	return entity.OriginalURL, nil
}

func isValidShortCode(code string) bool {
	if len(code) == 0 || len(code) > maxShortCodeLength {
		return false
	}

	for i := range len(code) {
		c := code[i]
		isDigit := c >= '0' && c <= '9'
		isUpper := c >= 'A' && c <= 'Z'
		isLower := c >= 'a' && c <= 'z'
		if !isDigit && !isUpper && !isLower {
			return false
		}
	}

	return true
}

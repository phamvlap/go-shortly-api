package ports

import (
	"context"

	"github.com/phamvlap/shortly-api/internal/domain/url"
)

type URLRepository interface {
	Save(ctx context.Context, entity *url.URL) error
}

package analytics

import (
	"context"

	"github.com/google/uuid"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	domainanalytics "github.com/phamvlap/shortly-api/internal/domain/analytics"
)

type GetOverviewInput struct {
	UserID uuid.UUID
	URLID  uuid.UUID
}

type GetOverviewUseCase struct {
	urlRepository   ports.URLRepository
	clickRepository ports.ClickRepository
}

func NewGetOverviewUseCase(
	urlRepository ports.URLRepository,
	clickRepository ports.ClickRepository,
) *GetOverviewUseCase {
	return &GetOverviewUseCase{
		urlRepository:   urlRepository,
		clickRepository: clickRepository,
	}
}

func (uc *GetOverviewUseCase) Execute(ctx context.Context, input GetOverviewInput) (*domainanalytics.Overview, error) {
	if _, err := uc.urlRepository.GetByID(ctx, input.UserID, input.URLID); err != nil {
		return nil, err
	}

	return uc.clickRepository.GetOverview(ctx, input.URLID)
}

package tag

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	apperrors "github.com/phamvlap/shortly-api/internal/application/errors"
	"github.com/phamvlap/shortly-api/internal/application/ports"
	"github.com/phamvlap/shortly-api/internal/application/validate"
	"github.com/phamvlap/shortly-api/internal/domain/tag"
)

type GetOrCreateTagInput struct {
	UserID uuid.UUID `json:"user_id" validate:"required,uuid"`
	Name   string    `json:"name"`
}

type GetOrCreateTagUseCase struct {
	tagRepository ports.TagRepository
}

func NewGetOrCreateTagUseCase(tagRepository ports.TagRepository) *GetOrCreateTagUseCase {
	return &GetOrCreateTagUseCase{
		tagRepository: tagRepository,
	}
}

func (uc *GetOrCreateTagUseCase) Execute(ctx context.Context, input GetOrCreateTagInput) (*tag.Tag, bool, error) {
	if err := validate.Struct(input); err != nil {
		return nil, false, err
	}

	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, false, apperrors.ValidationError(
			"invalid tag name",
			tag.ErrInvalidTagName,
			apperrors.FieldError{
				Field:   "name",
				Message: "is required",
			},
		)
	}
	if utf8.RuneCountInString(name) > tag.MaxNameLength {
		return nil, false, apperrors.ValidationError(
			"invalid tag name",
			tag.ErrInvalidTagName,
			apperrors.FieldError{
				Field:   "name",
				Message: fmt.Sprintf("must not exceed %d characters", tag.MaxNameLength),
			},
		)
	}

	return uc.tagRepository.GetOrCreate(ctx, input.UserID, name)
}

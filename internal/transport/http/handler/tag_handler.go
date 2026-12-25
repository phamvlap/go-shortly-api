package handler

import (
	"github.com/gofiber/fiber/v3"
	apptag "github.com/phamvlap/shortly-api/internal/application/tag"
	"github.com/phamvlap/shortly-api/internal/transport/http/middleware"
	"github.com/phamvlap/shortly-api/internal/transport/http/request"
	"github.com/phamvlap/shortly-api/internal/transport/http/response"
	"github.com/phamvlap/shortly-api/pkg/pagination"
)

type listTagsQueryParams struct {
	pagination.PageNumberParams
	HasURLs bool `query:"has_urls"`
}

type TagHandler struct {
	getOrCreateTagUseCase *apptag.GetOrCreateTagUseCase
	listTagsUseCase       *apptag.ListTagsUseCase
}

func NewTagHandler(
	getOrCreateTagUseCase *apptag.GetOrCreateTagUseCase,
	listTagsUseCase *apptag.ListTagsUseCase,
) *TagHandler {
	return &TagHandler{
		getOrCreateTagUseCase: getOrCreateTagUseCase,
		listTagsUseCase:       listTagsUseCase,
	}
}

// @Summary		Create or get a tag
// @Description	Create a new tag for the authenticated user, or return the existing tag if a case-insensitive match already exists
// @Tags			Tag
// @Security		BearerAuth
// @Accept			json
// @Produce		json
// @Param			createTagRequest	body		request.CreateTagRequest	true	"Create Tag Request"
// @Success		200					{object}	response.TagResponse
// @Success		201					{object}	response.TagResponse
// @Failure		400					{object}	response.ErrorResponse
// @Failure		401					{object}	response.ErrorResponse
// @Failure		500					{object}	response.ErrorResponse
// @Router			/api/v1/tags [post]
func (h *TagHandler) CreateTag(c fiber.Ctx) error {
	var body request.CreateTagRequest
	if err := c.Bind().Body(&body); err != nil {
		return err
	}

	principal, err := middleware.PrincipalFrom(c)
	if err != nil {
		return err
	}

	entity, created, err := h.getOrCreateTagUseCase.Execute(c.Context(), apptag.GetOrCreateTagInput{
		UserID: principal.UserID,
		Name:   body.Name,
	})
	if err != nil {
		return err
	}

	status := fiber.StatusOK
	if created {
		status = fiber.StatusCreated
	}

	return c.Status(status).JSON(response.ToTagResponse(entity))
}

// @Summary		List tags
// @Description	List tags for the authenticated user with page-number pagination and optional has_urls filter
// @Tags			Tag
// @Security		BearerAuth
// @Produce		json
// @Param			page		query		int		false	"Page number"						default(1)
// @Param			page_size	query		int		false	"Page size"							default(10)
// @Param			has_urls	query		bool	false	"Only return tags linked to URLs"	default(false)
// @Success		200			{object}	response.PaginatedListTagResponse
// @Failure		400			{object}	response.ErrorResponse
// @Failure		401			{object}	response.ErrorResponse
// @Failure		500			{object}	response.ErrorResponse
// @Router			/api/v1/tags [get]
func (h *TagHandler) ListTags(c fiber.Ctx) error {
	var params listTagsQueryParams
	if err := c.Bind().Query(&params); err != nil {
		return err
	}

	params.Sanitize()

	principal, err := middleware.PrincipalFrom(c)
	if err != nil {
		return err
	}

	tags, total, err := h.listTagsUseCase.Execute(c.Context(), apptag.ListTagsInput{
		UserID:      principal.UserID,
		HasURLsOnly: params.HasURLs,
		Page:        params.Page,
		PageSize:    params.PageSize,
	})
	if err != nil {
		return err
	}

	items := make([]*response.TagResponse, len(tags))
	for i, entity := range tags {
		items[i] = response.ToTagResponse(entity)
	}

	pageResponse := pagination.BuildPageNumberResponse(items, total, params.PageNumberParams, c.OriginalURL())

	return c.Status(fiber.StatusOK).JSON(pageResponse)
}

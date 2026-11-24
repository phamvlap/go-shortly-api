package handler

import (
	"github.com/gofiber/fiber/v3"
	appurl "github.com/phamvlap/shortly-api/internal/application/url"
	"github.com/phamvlap/shortly-api/internal/transport/http/middleware"
	"github.com/phamvlap/shortly-api/internal/transport/http/request"
	"github.com/phamvlap/shortly-api/internal/transport/http/response"
	"github.com/phamvlap/shortly-api/pkg/pagination"
)

type URLHandler struct {
	createURLUseCase *appurl.CreateURLUseCase
	listURLsUseCase  *appurl.ListURLsUseCase
}

func NewURLHandler(createURLUseCase *appurl.CreateURLUseCase, listURLsUseCase *appurl.ListURLsUseCase) *URLHandler {
	return &URLHandler{
		createURLUseCase: createURLUseCase,
		listURLsUseCase:  listURLsUseCase,
	}
}

// @Summary Create a new short URL
// @Description Create a new short URL for the authenticated user
// @Tags URL
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param createURLRequest body request.CreateURLRequest true "Create URL Request"
// @Success 201 {object} response.CreateURLResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/v1/urls [post]
func (h *URLHandler) CreateURL(c fiber.Ctx) error {
	var body request.CreateURLRequest

	if err := c.Bind().Body(&body); err != nil {
		return err
	}

	principal, err := middleware.PrincipalFrom(c)
	if err != nil {
		return err
	}

	urlEntity, err := h.createURLUseCase.Execute(c.Context(), &appurl.CreateURLInput{
		UserID:      principal.UserID,
		OriginalURL: body.OriginalURL,
	})

	if err != nil {
		return err
	}

	shortURL := c.BaseURL() + "/" + urlEntity.ShortCode

	return c.Status(fiber.StatusCreated).JSON(response.ToCreateURLResponse(urlEntity, shortURL))
}

// @Summary List short URLs
// @Description List short URLs for the authenticated user with pagination
// @Tags URL
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(10)
// @Success 200 {object} response.PaginatedListURLResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/v1/urls [get]
func (h *URLHandler) ListURLs(c fiber.Ctx) error {
	var params pagination.PageNumberParams
	if err := c.Bind().Query(&params); err != nil {
		return err
	}

	params.Sanitize()

	principal, err := middleware.PrincipalFrom(c)
	if err != nil {
		return err
	}

	urls, total, err := h.listURLsUseCase.Execute(c.Context(), appurl.ListURLsInput{
		UserID:   principal.UserID,
		Page:     params.Page,
		PageSize: params.PageSize,
	})

	if err != nil {
		return err
	}

	items := make([]*response.ListURLResponse, len(urls))
	for i, urlEntity := range urls {
		shortURL := c.BaseURL() + "/" + urlEntity.ShortCode
		items[i] = response.ToListURLResponse(urlEntity, shortURL)
	}

	pageResponse := pagination.BuildPageNumberResponse(items, total, params, c.OriginalURL())

	return c.Status(fiber.StatusOK).JSON(pageResponse)
}

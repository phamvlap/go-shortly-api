package handler

import (
	"errors"
	"log/slog"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/utils/v2"
	"github.com/google/uuid"
	appurl "github.com/phamvlap/shortly-api/internal/application/url"
	"github.com/phamvlap/shortly-api/internal/domain/url"
	"github.com/phamvlap/shortly-api/internal/transport/http/middleware"
	"github.com/phamvlap/shortly-api/internal/transport/http/request"
	"github.com/phamvlap/shortly-api/internal/transport/http/response"
	"github.com/phamvlap/shortly-api/pkg/pagination"
)

type URLHandler struct {
	baseURL              string
	createURLUseCase     *appurl.CreateURLUseCase
	listURLsUseCase      *appurl.ListURLsUseCase
	getURLDetailsUseCase *appurl.GetURLDetailsUseCase
	deleteURLUseCase     *appurl.DeleteURLUseCase
	resolveURLUseCase    *appurl.ResolveURLUseCase
}

func NewURLHandler(
	baseURL string,
	createURLUseCase *appurl.CreateURLUseCase,
	listURLsUseCase *appurl.ListURLsUseCase,
	getURLDetailsUseCase *appurl.GetURLDetailsUseCase,
	deleteURLUseCase *appurl.DeleteURLUseCase,
	resolveURLUseCase *appurl.ResolveURLUseCase,
) *URLHandler {
	return &URLHandler{
		baseURL:              strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		createURLUseCase:     createURLUseCase,
		listURLsUseCase:      listURLsUseCase,
		getURLDetailsUseCase: getURLDetailsUseCase,
		deleteURLUseCase:     deleteURLUseCase,
		resolveURLUseCase:    resolveURLUseCase,
	}
}

func (h *URLHandler) buildShortURL(shortCode string) string {
	return h.baseURL + "/" + shortCode
}

// @Summary		Create a new short URL
// @Description	Create a new short URL for the authenticated user
// @Tags			URL
// @Security		BearerAuth
// @Accept			json
// @Produce		json
// @Param			createURLRequest	body		request.CreateURLRequest	true	"Create URL Request"
// @Success		201					{object}	response.CreateURLResponse
// @Failure		400					{object}	response.ErrorResponse
// @Failure		401					{object}	response.ErrorResponse
// @Failure		500					{object}	response.ErrorResponse
// @Router			/api/v1/urls [post]
func (h *URLHandler) CreateURL(c fiber.Ctx) error {
	var body request.CreateURLRequest

	if err := c.Bind().Body(&body); err != nil {
		return err
	}

	principal, err := middleware.PrincipalFrom(c)
	if err != nil {
		return err
	}

	urlEntity, err := h.createURLUseCase.Execute(c.Context(), appurl.CreateURLInput{
		UserID:      principal.UserID,
		OriginalURL: body.OriginalURL,
	})

	if err != nil {
		return err
	}

	shortURL := h.buildShortURL(urlEntity.ShortCode)

	return c.Status(fiber.StatusCreated).JSON(response.ToCreateURLResponse(urlEntity, shortURL))
}

// @Summary		List short URLs
// @Description	List short URLs for the authenticated user with pagination
// @Tags			URL
// @Security		BearerAuth
// @Produce		json
// @Param			page		query		int	false	"Page number"	default(1)
// @Param			page_size	query		int	false	"Page size"		default(10)
// @Success		200			{object}	response.PaginatedListURLResponse
// @Failure		400			{object}	response.ErrorResponse
// @Failure		401			{object}	response.ErrorResponse
// @Failure		500			{object}	response.ErrorResponse
// @Router			/api/v1/urls [get]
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
		shortURL := h.buildShortURL(urlEntity.ShortCode)
		items[i] = response.ToListURLResponse(urlEntity, shortURL)
	}

	pageResponse := pagination.BuildPageNumberResponse(items, total, params, c.OriginalURL())

	return c.Status(fiber.StatusOK).JSON(pageResponse)
}

// @Summary		Get URL details
// @Description	Get details of a specific short URL for the authenticated user
// @Tags			URL
// @Security		BearerAuth
// @Produce		json
// @Param			id	path		string	true	"URL ID"
// @Success		200	{object}	response.GetURLDetailsResponse
// @Failure		400	{object}	response.ErrorResponse
// @Failure		401	{object}	response.ErrorResponse
// @Failure		404	{object}	response.ErrorResponse
// @Failure		500	{object}	response.ErrorResponse
// @Router			/api/v1/urls/{id} [get]
func (h *URLHandler) GetURLDetails(c fiber.Ctx) error {
	urlIDParam := c.Params("id")
	urlID, err := uuid.Parse(urlIDParam)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid URL ID")
	}

	principal, err := middleware.PrincipalFrom(c)
	if err != nil {
		return err
	}

	urlEntity, err := h.getURLDetailsUseCase.Execute(c.Context(), appurl.GetURLDetailsInput{
		UserID: principal.UserID,
		URLID:  urlID,
	})

	if err != nil {
		return err
	}

	shortURL := h.buildShortURL(urlEntity.ShortCode)
	return c.Status(fiber.StatusOK).JSON(response.ToGetURLDetailsResponse(urlEntity, shortURL))
}

// @Summary		Delete a short URL
// @Description	Delete a specific short URL for the authenticated user
// @Tags			URL
// @Security		BearerAuth
// @Produce		json
// @Param			id	path	string	true	"URL ID"
// @Success		204	"No Content"
// @Failure		400	{object}	response.ErrorResponse
// @Failure		401	{object}	response.ErrorResponse
// @Failure		404	{object}	response.ErrorResponse
// @Failure		500	{object}	response.ErrorResponse
// @Router			/api/v1/urls/{id} [delete]
func (h *URLHandler) DeleteURL(c fiber.Ctx) error {
	urlIDParam := c.Params("id")
	urlID, err := uuid.Parse(urlIDParam)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid URL ID")
	}

	principal, err := middleware.PrincipalFrom(c)
	if err != nil {
		return err
	}

	err = h.deleteURLUseCase.Execute(c.Context(), appurl.DeleteURLInput{
		UserID: principal.UserID,
		URLID:  urlID,
	})

	if err != nil {
		return err
	}

	return c.SendStatus(fiber.StatusNoContent)
}

// @Summary		Resolve a short URL
// @Description	Redirect to the original URL for a given short code
// @Tags			URL
// @Param			code	path	string	true	"Short code"
// @Success		302		"Redirect to original URL"
// @Failure		400		{string}	string	"Short code is required"
// @Failure		404		{string}	string	"URL not found or has expired"
// @Failure		500		{string}	string	"Internal server error"
// @Router			/{code} [get]
func (h *URLHandler) ResolveURL(c fiber.Ctx) error {
	shortCode := c.Params("code")
	if shortCode == "" {
		return fiber.NewError(fiber.StatusBadRequest, "Short code is required")
	}

	originalURL, err := h.resolveURLUseCase.Execute(c.Context(), appurl.ResolveURLInput{
		ShortCode:    shortCode,
		IPAddress:    utils.CopyString(c.IP()),
		UserAgent:    string(c.Request().Header.UserAgent()),
		Referer:      string(c.Request().Header.Referer()),
		SkipTracking: shouldSkipClickTracking(c),
	})

	if err != nil {
		if errors.Is(err, url.ErrURLNotFound) {
			return c.Status(fiber.StatusNotFound).SendString("URL not found or has expired")
		}
		slog.ErrorContext(
			c.Context(),
			"failed to resolve short URL",
			"method", c.Method(),
			"path", c.Path(),
			"short_code", shortCode,
			"error", err,
		)
		return c.Status(fiber.StatusInternalServerError).SendString("Internal server error")
	}

	// Set Cache-Control header to no-store to prevent caching of the redirect response
	// Each request to the short URL should be processed individually to ensure accurate tracking and resolution.
	c.Set("Cache-Control", "no-store")

	return c.Redirect().Status(fiber.StatusFound).To(originalURL)
}

func shouldSkipClickTracking(c fiber.Ctx) bool {
	if c.Method() == fiber.MethodHead {
		return true
	}
	if strings.Contains(strings.ToLower(c.Get("Purpose")), "prefetch") {
		return true
	}
	if strings.Contains(strings.ToLower(c.Get("Sec-Purpose")), "prefetch") {
		return true
	}
	return false
}

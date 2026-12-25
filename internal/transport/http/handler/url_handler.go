package handler

import (
	"errors"
	"log/slog"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	apperrors "github.com/phamvlap/shortly-api/internal/application/errors"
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
	updateURLUseCase     *appurl.UpdateURLUseCase
	deleteURLUseCase     *appurl.DeleteURLUseCase
	resolveURLUseCase    *appurl.ResolveURLUseCase
}

func NewURLHandler(
	baseURL string,
	createURLUseCase *appurl.CreateURLUseCase,
	listURLsUseCase *appurl.ListURLsUseCase,
	getURLDetailsUseCase *appurl.GetURLDetailsUseCase,
	updateURLUseCase *appurl.UpdateURLUseCase,
	deleteURLUseCase *appurl.DeleteURLUseCase,
	resolveURLUseCase *appurl.ResolveURLUseCase,
) *URLHandler {
	return &URLHandler{
		baseURL:              strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		createURLUseCase:     createURLUseCase,
		listURLsUseCase:      listURLsUseCase,
		getURLDetailsUseCase: getURLDetailsUseCase,
		updateURLUseCase:     updateURLUseCase,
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
// @Success		201					{object}	response.URLResponse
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

	tagIDs, err := parseTagIDs(body.TagIDs)
	if err != nil {
		return err
	}

	urlEntity, err := h.createURLUseCase.Execute(c.Context(), appurl.CreateURLInput{
		UserID:      principal.UserID,
		OriginalURL: body.OriginalURL,
		Title:       body.Title,
		ExpiresAt:   body.ExpiresAt,
		TagIDs:      tagIDs,
	})

	if err != nil {
		return err
	}

	shortURL := h.buildShortURL(urlEntity.ShortCode)

	return c.Status(fiber.StatusCreated).JSON(response.ToURLResponse(urlEntity, shortURL))
}

// @Summary		List short URLs
// @Description	List short URLs for the authenticated user with pagination
// @Tags			URL
// @Security		BearerAuth
// @Produce		json
// @Param			page		query		int	false	"Page number"	default(1)
// @Param			page_size	query		int	false	"Page size"		default(10)
// @Success		200			{object}	response.PaginatedURLResponse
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

	items := make([]*response.URLResponse, len(urls))
	for i, urlEntity := range urls {
		shortURL := h.buildShortURL(urlEntity.ShortCode)
		items[i] = response.ToURLResponse(urlEntity, shortURL)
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
// @Success		200	{object}	response.URLResponse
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
	return c.Status(fiber.StatusOK).JSON(response.ToURLResponse(urlEntity, shortURL))
}

// @Summary		Update a short URL
// @Description	Partially update a short URL's destination, title, status, expiration, or tags for the authenticated user
// @Tags			URL
// @Security		BearerAuth
// @Accept			json
// @Produce		json
// @Param			id					path		string						true	"URL ID"
// @Param			updateURLRequest	body		request.UpdateURLRequest	true	"Update URL Request"
// @Success		200					{object}	response.URLResponse
// @Failure		400					{object}	response.ErrorResponse
// @Failure		401					{object}	response.ErrorResponse
// @Failure		404					{object}	response.ErrorResponse
// @Failure		500					{object}	response.ErrorResponse
// @Router			/api/v1/urls/{id} [patch]
func (h *URLHandler) UpdateURL(c fiber.Ctx) error {
	urlIDParam := c.Params("id")
	urlID, err := uuid.Parse(urlIDParam)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid URL ID")
	}

	var body request.UpdateURLRequest
	if err := c.Bind().Body(&body); err != nil {
		return err
	}

	principal, err := middleware.PrincipalFrom(c)
	if err != nil {
		return err
	}

	input := appurl.UpdateURLInput{
		UserID: principal.UserID,
		URLID:  urlID,
	}

	if body.OriginalURL.Set {
		if body.OriginalURL.Value == nil {
			return apperrors.ValidationError(
				"invalid original URL",
				url.ErrInvalidOriginalURL,
				apperrors.FieldError{
					Field:   "original_url",
					Message: "must not be null",
				},
			)
		}
		input.OriginalURL = body.OriginalURL.Value
	}

	if body.Title.Set {
		input.TitleSet = true
		input.Title = body.Title.Value
	}

	if body.Status.Set {
		if body.Status.Value == nil {
			return apperrors.ValidationError(
				"invalid URL status",
				url.ErrInvalidStatus,
				apperrors.FieldError{
					Field:   "status",
					Message: "must not be null",
				},
			)
		}
		status := url.Status(*body.Status.Value)
		input.Status = &status
	}

	if body.ExpiresAt.Set {
		input.ExpiresAtSet = true
		input.ExpiresAt = body.ExpiresAt.Value
	}

	if body.TagIDs.Set {
		if body.TagIDs.Value == nil {
			return apperrors.ValidationError(
				"invalid tag IDs",
				url.ErrInvalidTagIDs,
				apperrors.FieldError{
					Field:   "tag_ids",
					Message: "must not be null",
				},
			)
		}
		tagIDs, err := parseTagIDs(*body.TagIDs.Value)
		if err != nil {
			return err
		}
		input.TagIDsSet = true
		input.TagIDs = tagIDs
	}

	urlEntity, err := h.updateURLUseCase.Execute(c.Context(), input)
	if err != nil {
		return err
	}

	shortURL := h.buildShortURL(urlEntity.ShortCode)
	return c.Status(fiber.StatusOK).JSON(response.ToURLResponse(urlEntity, shortURL))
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
		IPAddress:    strings.Clone(c.IP()),
		UserAgent:    string(c.Request().Header.UserAgent()),
		Referer:      string(c.Request().Header.Referer()),
		SkipTracking: shouldSkipClickTracking(c),
	})

	if err != nil {
		if errors.Is(err, url.ErrNotFound) {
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

func parseTagIDs(rawIDs []string) ([]uuid.UUID, error) {
	if len(rawIDs) == 0 {
		return nil, nil
	}

	tagIDs := make([]uuid.UUID, len(rawIDs))
	for i, raw := range rawIDs {
		id, err := uuid.Parse(strings.TrimSpace(raw))
		if err != nil {
			return nil, apperrors.ValidationError(
				"invalid tag IDs",
				url.ErrInvalidTagIDs,
				apperrors.FieldError{
					Field:   "tag_ids",
					Message: "must contain valid UUIDs",
				},
			)
		}
		tagIDs[i] = id
	}

	return tagIDs, nil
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

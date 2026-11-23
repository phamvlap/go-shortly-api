package handler

import (
	"github.com/gofiber/fiber/v3"
	appurl "github.com/phamvlap/shortly-api/internal/application/url"
	"github.com/phamvlap/shortly-api/internal/transport/http/middleware"
	"github.com/phamvlap/shortly-api/internal/transport/http/request"
	"github.com/phamvlap/shortly-api/internal/transport/http/response"
)

type URLHandler struct {
	createURLUseCase *appurl.CreateURLUseCase
}

func NewURLHandler(createURLUseCase *appurl.CreateURLUseCase) *URLHandler {
	return &URLHandler{
		createURLUseCase: createURLUseCase,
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

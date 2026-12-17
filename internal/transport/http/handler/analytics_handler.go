package handler

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	appanalytics "github.com/phamvlap/shortly-api/internal/application/analytics"
	"github.com/phamvlap/shortly-api/internal/transport/http/middleware"
	"github.com/phamvlap/shortly-api/internal/transport/http/response"
)

type AnalyticsHandler struct {
	getOverviewUseCase *appanalytics.GetOverviewUseCase
}

func NewAnalyticsHandler(getOverviewUseCase *appanalytics.GetOverviewUseCase) *AnalyticsHandler {
	return &AnalyticsHandler{
		getOverviewUseCase: getOverviewUseCase,
	}
}

// @Summary		Get URL click analytics overview
// @Description	Get overview click analytics (total human clicks, first and last click timestamps) for a specific short URL owned by the authenticated user
// @Tags			Analytics
// @Security		BearerAuth
// @Produce		json
// @Param			id	path		string	true	"URL ID"
// @Success		200	{object}	response.GetURLAnalyticsOverviewResponse
// @Failure		400	{object}	response.ErrorResponse
// @Failure		401	{object}	response.ErrorResponse
// @Failure		404	{object}	response.ErrorResponse
// @Failure		500	{object}	response.ErrorResponse
// @Router			/api/v1/urls/{id}/analytics/overview [get]
func (h *AnalyticsHandler) GetURLOverview(c fiber.Ctx) error {
	urlIDParam := c.Params("id")
	urlID, err := uuid.Parse(urlIDParam)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid URL ID")
	}

	principal, err := middleware.PrincipalFrom(c)
	if err != nil {
		return err
	}

	overview, err := h.getOverviewUseCase.Execute(c.Context(), appanalytics.GetOverviewInput{
		UserID: principal.UserID,
		URLID:  urlID,
	})
	if err != nil {
		return err
	}

	return c.Status(fiber.StatusOK).JSON(response.ToGetURLAnalyticsOverviewResponse(overview))
}

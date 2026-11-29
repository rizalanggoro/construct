package boq

import (
	"github.com/gofiber/fiber/v3"

	"musashi/backend/internal/platform/httperr"
	"musashi/backend/utils"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// ListSummary godoc
// @id          listBoqProjects
// @Summary     List projects with BOQ status
// @Tags        boq
// @Produce     json
// @Param       q query string false "Search query"
// @Success     200 {array} BoqProjectSummaryDTO
// @Failure     500 {object} httperr.ErrorResponse
// @Router      /boq/summary [get]
func (h *Handler) ListSummary(c fiber.Ctx) error {
	data, err := h.svc.ListSummary(ListSummaryParams{
		Keyword: c.Query("q"),
	})
	if err != nil {
		return httperr.Internal(c, "Failed to fetch projects")
	}
	return c.JSON(data)
}

// GetProjectBoq godoc
// @id          getProjectBoq
// @Summary     Get project BOQ items
// @Tags        boq
// @Produce     json
// @Param       id path string true "Project ID"
// @Success     200 {array} BoqItemDTO
// @Failure     400 {object} httperr.ErrorResponse
// @Failure     500 {object} httperr.ErrorResponse
// @Router      /projects/{id}/boq [get]
func (h *Handler) GetProjectBoq(c fiber.Ctx) error {
	projectID, err := utils.ParseID(c.Params("id"))
	if err != nil {
		return httperr.BadRequest(c, "Invalid project ID", nil)
	}

	dto, err := h.svc.GetProjectBoq(GetProjectBoqParams{
		ProjectID: projectID,
	})
	if err != nil {
		return httperr.Internal(c, "Failed to fetch BOQ items")
	}

	return c.JSON(dto)
}

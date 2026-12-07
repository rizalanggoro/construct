package costestimate

import (
	"errors"

	"github.com/gofiber/fiber/v3"

	"construct/backend/internal/platform/httperr"
	"construct/backend/utils"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// RegisterRoutes registers the feature's HTTP routes.
func (h *Handler) RegisterRoutes(
	api fiber.Router,
	authReq fiber.Handler,
	managerOnly fiber.Handler,
	workspaceReq fiber.Handler,
) {
	api.Get("/projects/:id/cost-estimate", authReq, workspaceReq, h.getSummary)
}

// GetSummary godoc
// @id          getCostEstimate
// @Summary     Get project cost estimate summary
// @Tags        cost-estimate
// @Produce     json
// @Param       id   path      string  true  "Project ID"
// @Success     200  {object}  CostEstimateDTO
// @Failure     400  {object}  httperr.ErrorResponse
// @Failure     404  {object}  httperr.ErrorResponse
// @Failure     500  {object}  httperr.ErrorResponse
// @Router      /projects/{id}/cost-estimate [get]
func (h *Handler) getSummary(c fiber.Ctx) error {
	projectID, err := utils.ParseID(c.Params("id"))
	if err != nil {
		return httperr.BadRequest(c, "Invalid project ID", nil)
	}

	dto, err := h.svc.GetSummary(GetSummaryParams{ProjectID: projectID})
	if err != nil {
		if errors.Is(err, ErrProjectNotFound) {
			return httperr.NotFound(c, "Project not found")
		}
		return httperr.Internal(c, "Failed to calculate cost estimate")
	}

	return c.JSON(dto)
}

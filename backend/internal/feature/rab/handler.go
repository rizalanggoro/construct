package rab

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
	api.Get("/projects/:id/rab", authReq, workspaceReq, h.getProjectRab)
	api.Post("/projects/:id/rab", authReq, workspaceReq, managerOnly, h.create)
	api.Put("/rab-items/:id", authReq, workspaceReq, managerOnly, h.update)
	api.Delete("/rab-items/:id", authReq, workspaceReq, managerOnly, h.delete)
}

// GetProjectRab godoc
// @id          getProjectRab
// @Summary     Get project RAB
// @Tags        rab
// @Produce     json
// @Param       id path string true "Project ID"
// @Param       keyword query string false "Search query"
// @Success     200 {object} RabResponseDTO
// @Failure     400 {object} httperr.ErrorResponse
// @Failure     500 {object} httperr.ErrorResponse
// @Router      /projects/{id}/rab [get]
func (h *Handler) getProjectRab(c fiber.Ctx) error {
	projectID, err := utils.ParseID(c.Params("id"))
	if err != nil {
		return httperr.BadRequest(c, "Invalid project ID", nil)
	}

	keyword := c.Query("keyword")
	dto, err := h.svc.GetProjectRab(GetProjectRabParams{
		WorkspaceID: utils.GetWorkspaceID(c),
		ProjectID:   projectID,
		Keyword:     keyword,
	})
	if err != nil {
		return httperr.Internal(c, "Failed to fetch RAB items")
	}

	return c.JSON(dto)
}

// Create godoc
// @id          createRabItem
// @Summary     Create RAB item
// @Tags        rab
// @Accept      json
// @Produce     json
// @Param       id path string true "Project ID"
// @Param       body body CreateRabItemInput true "RAB item input"
// @Success     201 {object} RabItemDTO
// @Failure     400 {object} httperr.ErrorResponse
// @Failure     500 {object} httperr.ErrorResponse
// @Router      /projects/{id}/rab [post]
func (h *Handler) create(c fiber.Ctx) error {
	projectID, err := utils.ParseID(c.Params("id"))
	if err != nil {
		return httperr.BadRequest(c, "Invalid project ID", nil)
	}

	var input CreateRabItemInput
	if err := c.Bind().Body(&input); err != nil {
		return httperr.BadRequest(c, "Invalid request body", nil)
	}

	dto, err := h.svc.Create(CreateParams{
		WorkspaceID: utils.GetWorkspaceID(c),
		ProjectID:   projectID,
		Body:        input,
	})
	if err != nil {
		if errors.Is(err, ErrRequiredRabField) {
			return httperr.BadRequest(c, err.Error(), nil)
		}
		return httperr.Internal(c, "Failed to create RAB item")
	}

	return c.Status(fiber.StatusCreated).JSON(dto)
}

// Update godoc
// @id          updateRabItem
// @Summary     Update RAB item
// @Tags        rab
// @Accept      json
// @Produce     json
// @Param       id path string true "RAB item ID"
// @Param       body body UpdateRabItemInput true "RAB item update data"
// @Success     200 {object} RabItemDTO
// @Failure     400 {object} httperr.ErrorResponse
// @Failure     404 {object} httperr.ErrorResponse
// @Failure     500 {object} httperr.ErrorResponse
// @Router      /rab/{id} [put]
func (h *Handler) update(c fiber.Ctx) error {
	id, err := utils.ParseID(c.Params("id"))
	if err != nil {
		return httperr.BadRequest(c, "Invalid RAB item ID", nil)
	}

	var input UpdateRabItemInput
	if err := c.Bind().Body(&input); err != nil {
		return httperr.BadRequest(c, "Invalid request body", nil)
	}

	dto, err := h.svc.Update(UpdateParams{
		WorkspaceID: utils.GetWorkspaceID(c),
		ID:          id,
		Body:        input,
	})
	if err != nil {
		if errors.Is(err, ErrRabItemNotFound) {
			return httperr.NotFound(c, "RAB item not found")
		}
		return httperr.Internal(c, "Failed to update RAB item")
	}

	return c.JSON(dto)
}

// Delete godoc
// @id          deleteRabItem
// @Summary     Delete RAB item
// @Tags        rab
// @Param       id path string true "RAB item ID"
// @Success     204 "No Content"
// @Failure     400 {object} httperr.ErrorResponse
// @Failure     404 {object} httperr.ErrorResponse
// @Failure     500 {object} httperr.ErrorResponse
// @Router      /rab/{id} [delete]
func (h *Handler) delete(c fiber.Ctx) error {
	id, err := utils.ParseID(c.Params("id"))
	if err != nil {
		return httperr.BadRequest(c, "Invalid RAB item ID", nil)
	}

	if err := h.svc.Delete(DeleteParams{ID: id, WorkspaceID: utils.GetWorkspaceID(c)}); err != nil {
		if errors.Is(err, ErrRabItemNotFound) {
			return httperr.NotFound(c, "RAB item not found")
		}
		return httperr.Internal(c, "Failed to delete RAB item")
	}

	return c.SendStatus(fiber.StatusNoContent)
}

package unitpricecategory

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
	api.Get("/unit-price-categories", authReq, workspaceReq, h.list)
	api.Post("/unit-price-categories", authReq, workspaceReq, managerOnly, h.create)
	api.Put("/unit-price-categories/:id", authReq, workspaceReq, managerOnly, h.update)
	api.Delete("/unit-price-categories/:id", authReq, workspaceReq, managerOnly, h.delete)
}

// List godoc
// @id          listUnitPriceCategories
// @Summary     List unit price categories
// @Tags        unit-price-categories
// @Produce     json
// @Param       keyword query string false "Search query"
// @Success     200 {array} UnitPriceCategoryDTO
// @Failure     500 {object} httperr.ErrorResponse
// @Router      /unit-price-categories [get]
func (h *Handler) list(c fiber.Ctx) error {
	data, err := h.svc.List(ListParams{
		WorkspaceID: utils.GetWorkspaceID(c),
		Keyword:     c.Query("keyword"),
	})
	if err != nil {
		return httperr.Internal(c, "Failed to fetch unit price categories")
	}
	return c.JSON(data)
}

// Create godoc
// @id          createUnitPriceCategory
// @Summary     Create unit price category
// @Tags        unit-price-categories
// @Accept      json
// @Produce     json
// @Param       body body CreateUnitPriceCategoryInput true "Category input"
// @Success     201 {object} UnitPriceCategoryDTO
// @Failure     400 {object} httperr.ErrorResponse
// @Failure     409 {object} httperr.ErrorResponse
// @Failure     500 {object} httperr.ErrorResponse
// @Router      /unit-price-categories [post]
func (h *Handler) create(c fiber.Ctx) error {
	var input CreateUnitPriceCategoryInput
	if err := c.Bind().Body(&input); err != nil {
		return httperr.BadRequest(c, "Invalid request body", nil)
	}
	dto, err := h.svc.Create(CreateParams{WorkspaceID: utils.GetWorkspaceID(c), Body: input})
	if err != nil {
		switch {
		case errors.Is(err, ErrRequiredFields):
			return httperr.BadRequest(c, err.Error(), nil)
		case errors.Is(err, ErrCodeAlreadyExists):
			return httperr.Conflict(c, err.Error())
		default:
			return httperr.Internal(c, "Failed to create unit price category")
		}
	}
	return c.Status(fiber.StatusCreated).JSON(dto)
}

// Update godoc
// @id          updateUnitPriceCategory
// @Summary     Update unit price category
// @Tags        unit-price-categories
// @Accept      json
// @Produce     json
// @Param       id path string true "Category ID"
// @Param       body body UpdateUnitPriceCategoryInput true "Category update data"
// @Success     200 {object} UnitPriceCategoryDTO
// @Failure     400 {object} httperr.ErrorResponse
// @Failure     404 {object} httperr.ErrorResponse
// @Failure     409 {object} httperr.ErrorResponse
// @Failure     500 {object} httperr.ErrorResponse
// @Router      /unit-price-categories/{id} [put]
func (h *Handler) update(c fiber.Ctx) error {
	id, err := utils.ParseID(c.Params("id"))
	if err != nil {
		return httperr.BadRequest(c, "Invalid category ID", nil)
	}
	var input UpdateUnitPriceCategoryInput
	if err := c.Bind().Body(&input); err != nil {
		return httperr.BadRequest(c, "Invalid request body", nil)
	}
	dto, err := h.svc.Update(UpdateParams{WorkspaceID: utils.GetWorkspaceID(c), ID: id, Body: input})
	if err != nil {
		switch {
		case errors.Is(err, ErrRequiredFields):
			return httperr.BadRequest(c, err.Error(), nil)
		case errors.Is(err, ErrCategoryNotFound):
			return httperr.NotFound(c, err.Error())
		case errors.Is(err, ErrCodeAlreadyExists):
			return httperr.Conflict(c, err.Error())
		default:
			return httperr.Internal(c, "Failed to update unit price category")
		}
	}
	return c.JSON(dto)
}

// Delete godoc
// @id          deleteUnitPriceCategory
// @Summary     Delete unit price category
// @Tags        unit-price-categories
// @Param       id path string true "Category ID"
// @Success     204 "No Content"
// @Failure     404 {object} httperr.ErrorResponse
// @Failure     409 {object} httperr.ErrorResponse
// @Failure     500 {object} httperr.ErrorResponse
// @Router      /unit-price-categories/{id} [delete]
func (h *Handler) delete(c fiber.Ctx) error {
	id, err := utils.ParseID(c.Params("id"))
	if err != nil {
		return httperr.BadRequest(c, "Invalid category ID", nil)
	}
	if err := h.svc.Delete(DeleteParams{ID: id, WorkspaceID: utils.GetWorkspaceID(c)}); err != nil {
		switch {
		case errors.Is(err, ErrCategoryNotFound):
			return httperr.NotFound(c, err.Error())
		case errors.Is(err, ErrCategoryInUse):
			return httperr.Conflict(c, err.Error())
		default:
			return httperr.Internal(c, "Failed to delete unit price category")
		}
	}
	return c.SendStatus(fiber.StatusNoContent)
}

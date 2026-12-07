package unitprice

import (
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v3"

	"construct/backend/internal/crud"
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
	api.Get("/unit-prices", authReq, workspaceReq, h.list)
	api.Post("/unit-prices", authReq, workspaceReq, managerOnly, h.create)
	api.Put("/unit-prices/:id", authReq, workspaceReq, managerOnly, h.update)
	api.Delete("/unit-prices/:id", authReq, workspaceReq, managerOnly, h.delete)
}

// List godoc
// @id          listUnitPrices
// @Summary     List unit prices
// @Tags        unit-prices
// @Produce     json
// @Param       keyword query string false "Search query"
// @Param       category query string false "Filter by unit price category code"
// @Param       page query int false "Page number (enables pagination)"
// @Param       page_size query int false "Items per page (used with page)"
// @Success     200 {object} UnitPriceListRes
// @Failure     500 {object} httperr.ErrorResponse
// @Router      /unit-prices [get]
func (h *Handler) list(c fiber.Ctx) error {
	keyword := c.Query("keyword")
	category := c.Query("category")

	var pagination *crud.PaginationParams
	if c.Query("page") != "" || c.Query("page_size") != "" {
		page, _ := strconv.Atoi(c.Query("page", "1"))
		pageSize, _ := strconv.Atoi(c.Query("page_size", "25"))
		pagination = &crud.PaginationParams{Page: page, PageSize: pageSize}
	}

	data, err := h.svc.List(ListParams{
		WorkspaceID: utils.GetWorkspaceID(c),
		Keyword:     keyword,
		Category:    category,
		Pagination:  pagination,
	})
	if err != nil {
		return httperr.Internal(c, "Failed to fetch unit prices")
	}

	return c.JSON(data)
}

// Create godoc
// @id          createUnitPrice
// @Summary     Create unit price
// @Tags        unit-prices
// @Accept      json
// @Produce     json
// @Param       body body CreateUnitPriceInput true "Unit price input"
// @Success     201 {object} UnitPriceDTO
// @Failure     400 {object} httperr.ErrorResponse
// @Failure     409 {object} httperr.ErrorResponse
// @Failure     500 {object} httperr.ErrorResponse
// @Router      /unit-prices [post]
func (h *Handler) create(c fiber.Ctx) error {
	var input CreateUnitPriceInput
	if err := c.Bind().Body(&input); err != nil {
		return httperr.BadRequest(c, "Invalid request body", nil)
	}

	dto, err := h.svc.Create(CreateParams{WorkspaceID: utils.GetWorkspaceID(c), Body: input})
	if err != nil {
		if errors.Is(err, ErrRequiredFields) {
			return httperr.BadRequest(c, err.Error(), nil)
		}
		if errors.Is(err, ErrCategoryNotFound) {
			return httperr.BadRequest(c, err.Error(), nil)
		}
		if errors.Is(err, ErrCodeAlreadyExists) {
			return httperr.Conflict(c, err.Error())
		}
		return httperr.Internal(c, "Failed to create unit price")
	}

	return c.Status(fiber.StatusCreated).JSON(dto)
}

// Update godoc
// @id          updateUnitPrice
// @Summary     Update unit price
// @Tags        unit-prices
// @Accept      json
// @Produce     json
// @Param       id path string true "Unit Price ID"
// @Param       body body UpdateUnitPriceInput true "Unit price update data"
// @Success     200 {object} UnitPriceDTO
// @Failure     400 {object} httperr.ErrorResponse
// @Failure     404 {object} httperr.ErrorResponse
// @Failure     409 {object} httperr.ErrorResponse
// @Failure     500 {object} httperr.ErrorResponse
// @Router      /unit-prices/{id} [put]
func (h *Handler) update(c fiber.Ctx) error {
	id, err := utils.ParseID(c.Params("id"))
	if err != nil {
		return httperr.BadRequest(c, "Invalid unit price ID", nil)
	}

	var input UpdateUnitPriceInput
	if err := c.Bind().Body(&input); err != nil {
		return httperr.BadRequest(c, "Invalid request body", nil)
	}

	dto, err := h.svc.Update(UpdateParams{WorkspaceID: utils.GetWorkspaceID(c), ID: id, Body: input})
	if err != nil {
		if errors.Is(err, ErrUnitPriceNotFound) {
			return httperr.NotFound(c, "Unit price not found")
		}
		if errors.Is(err, ErrCategoryNotFound) {
			return httperr.BadRequest(c, err.Error(), nil)
		}
		if errors.Is(err, ErrCodeAlreadyExists) {
			return httperr.Conflict(c, err.Error())
		}
		return httperr.Internal(c, "Failed to update unit price")
	}

	return c.JSON(dto)
}

// Delete godoc
// @id          deleteUnitPrice
// @Summary     Delete unit price
// @Tags        unit-prices
// @Param       id path string true "Unit Price ID"
// @Success     204 "No Content"
// @Failure     400 {object} httperr.ErrorResponse
// @Failure     404 {object} httperr.ErrorResponse
// @Failure     409 {object} httperr.ErrorResponse
// @Router      /unit-prices/{id} [delete]
func (h *Handler) delete(c fiber.Ctx) error {
	id, err := utils.ParseID(c.Params("id"))
	if err != nil {
		return httperr.BadRequest(c, "Invalid unit price ID", nil)
	}

	if err := h.svc.Delete(DeleteParams{WorkspaceID: utils.GetWorkspaceID(c), ID: id}); err != nil {
		if errors.Is(err, ErrReferencedByAhspItem) {
			return httperr.Conflict(c, err.Error())
		}
		if errors.Is(err, ErrUnitPriceNotFound) {
			return httperr.NotFound(c, "Unit price not found")
		}
		return httperr.Internal(c, "Failed to delete unit price")
	}

	return c.SendStatus(fiber.StatusNoContent)
}

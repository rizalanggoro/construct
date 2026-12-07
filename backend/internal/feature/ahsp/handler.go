package ahsp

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
	api.Get("/ahsps", authReq, workspaceReq, h.list)
	api.Post("/ahsps", authReq, workspaceReq, managerOnly, h.create)
	api.Get("/ahsps/:id", authReq, workspaceReq, h.get)
	api.Put("/ahsps/:id", authReq, workspaceReq, managerOnly, h.update)
	api.Delete("/ahsps/:id", authReq, workspaceReq, managerOnly, h.delete)
}

// List godoc
// @id          listAhsps
// @Summary     List AHSP
// @Tags        ahsp
// @Produce     json
// @Param       keyword query string false "Search query"
// @Param       page query int false "Page number (enables pagination)"
// @Param       page_size query int false "Items per page (used with page)"
// @Success     200 {object} AhspListRes
// @Failure     500 {object} httperr.ErrorResponse
// @Router      /ahsps [get]
func (h *Handler) list(c fiber.Ctx) error {
	keyword := c.Query("keyword")

	var pagination *crud.PaginationParams
	if c.Query("page") != "" || c.Query("page_size") != "" {
		page, _ := strconv.Atoi(c.Query("page", "1"))
		pageSize, _ := strconv.Atoi(c.Query("page_size", "25"))
		pagination = &crud.PaginationParams{Page: page, PageSize: pageSize}
	}

	data, err := h.svc.List(ListParams{Keyword: keyword, Pagination: pagination})
	if err != nil {
		return httperr.Internal(c, "Failed to fetch AHSPs")
	}
	return c.JSON(data)
}

// Get godoc
// @id          getAhsp
// @Summary     Get AHSP by ID
// @Tags        ahsp
// @Produce     json
// @Param       id path string true "AHSP ID"
// @Success     200 {object} AhspDetailDTO
// @Failure     400 {object} httperr.ErrorResponse
// @Failure     404 {object} httperr.ErrorResponse
// @Failure     500 {object} httperr.ErrorResponse
// @Router      /ahsps/{id} [get]
func (h *Handler) get(c fiber.Ctx) error {
	id, err := utils.ParseID(c.Params("id"))
	if err != nil {
		return httperr.BadRequest(c, "Invalid AHSP ID", nil)
	}

	dto, err := h.svc.Get(GetParams{ID: id})
	if err != nil {
		if errors.Is(err, ErrAhspNotFound) {
			return httperr.NotFound(c, "AHSP not found")
		}
		return httperr.Internal(c, "Failed to fetch AHSP")
	}

	return c.JSON(dto)
}

// Create godoc
// @id          createAhsp
// @Summary     Create AHSP
// @Tags        ahsp
// @Accept      json
// @Produce     json
// @Param       body body CreateAhspInput true "AHSP input"
// @Success     201 {object} AhspDetailDTO
// @Failure     400 {object} httperr.ErrorResponse
// @Failure     409 {object} httperr.ErrorResponse
// @Failure     500 {object} httperr.ErrorResponse
// @Router      /ahsps [post]
func (h *Handler) create(c fiber.Ctx) error {
	var input CreateAhspInput
	if err := c.Bind().Body(&input); err != nil {
		return httperr.BadRequest(c, "Invalid request body", nil)
	}

	dto, err := h.svc.Create(CreateParams{Body: input})
	if err != nil {
		if errors.Is(err, ErrRequiredFields) {
			return httperr.BadRequest(c, err.Error(), nil)
		}
		if errors.Is(err, ErrCodeAlreadyExists) {
			return httperr.Conflict(c, err.Error())
		}
		return httperr.Internal(c, "Failed to create AHSP")
	}

	return c.Status(fiber.StatusCreated).JSON(dto)
}

// Update godoc
// @id          updateAhsp
// @Summary     Update AHSP
// @Tags        ahsp
// @Accept      json
// @Produce     json
// @Param       id path string true "AHSP ID"
// @Param       body body CreateAhspInput true "AHSP update data"
// @Success     200 {object} AhspDetailDTO
// @Failure     400 {object} httperr.ErrorResponse
// @Failure     404 {object} httperr.ErrorResponse
// @Failure     409 {object} httperr.ErrorResponse
// @Failure     500 {object} httperr.ErrorResponse
// @Router      /ahsps/{id} [put]
func (h *Handler) update(c fiber.Ctx) error {
	id, err := utils.ParseID(c.Params("id"))
	if err != nil {
		return httperr.BadRequest(c, "Invalid AHSP ID", nil)
	}

	var input CreateAhspInput
	if err := c.Bind().Body(&input); err != nil {
		return httperr.BadRequest(c, "Invalid request body", nil)
	}

	dto, err := h.svc.Update(UpdateParams{ID: id, Body: input})
	if err != nil {
		if errors.Is(err, ErrAhspNotFound) {
			return httperr.NotFound(c, "AHSP not found")
		}
		if errors.Is(err, ErrRequiredFields) {
			return httperr.BadRequest(c, err.Error(), nil)
		}
		if errors.Is(err, ErrCodeAlreadyExists) {
			return httperr.Conflict(c, err.Error())
		}
		return httperr.Internal(c, "Failed to update AHSP")
	}

	return c.JSON(dto)
}

// Delete godoc
// @id          deleteAhsp
// @Summary     Delete AHSP
// @Tags        ahsp
// @Param       id path string true "AHSP ID"
// @Success     204 "No Content"
// @Failure     400 {object} httperr.ErrorResponse
// @Failure     404 {object} httperr.ErrorResponse
// @Failure     500 {object} httperr.ErrorResponse
// @Router      /ahsps/{id} [delete]
func (h *Handler) delete(c fiber.Ctx) error {
	id, err := utils.ParseID(c.Params("id"))
	if err != nil {
		return httperr.BadRequest(c, "Invalid AHSP ID", nil)
	}

	if err := h.svc.Delete(DeleteParams{ID: id}); err != nil {
		if errors.Is(err, ErrAhspNotFound) {
			return httperr.NotFound(c, "AHSP not found")
		}
		return httperr.Internal(c, "Failed to delete AHSP")
	}

	return c.SendStatus(fiber.StatusNoContent)
}

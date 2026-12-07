package project

import (
	"errors"
	"strconv"
	"strings"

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
	api.Get("/projects", authReq, workspaceReq, h.list)
	api.Post("/projects", authReq, workspaceReq, managerOnly, h.create)
	api.Get("/projects/:id", authReq, workspaceReq, h.get)
	api.Put("/projects/:id", authReq, workspaceReq, managerOnly, h.update)
	api.Delete("/projects/:id", authReq, workspaceReq, managerOnly, h.delete)
}

// List godoc
// @id          listProjects
// @Summary     List projects
// @Tags        projects
// @Produce     json
// @Param       keyword query string false "Search query"
// @Param       page query int false "Page number" default(1)
// @Param       page_size query int false "Items per page" default(25)
// @Success     200 {object} ListRes
// @Failure     500 {object} httperr.ErrorResponse
// @Router      /projects [get]
func (h *Handler) list(c fiber.Ctx) error {
	keyword := strings.TrimSpace(c.Query("keyword"))
	page, _ := strconv.Atoi(c.Query("page", "1"))
	pageSize, _ := strconv.Atoi(c.Query("page_size", "25"))

	res, err := h.svc.List(ListParams{
		WorkspaceID: utils.GetWorkspaceID(c),
		Keyword:     keyword,
		Pagination: &crud.PaginationParams{
			Page:     page,
			PageSize: pageSize,
		},
	})
	if err != nil {
		return httperr.Internal(c, "Failed to fetch projects")
	}

	return c.JSON(res)
}

// Create godoc
// @id          createProject
// @Summary     Create project
// @Tags        projects
// @Accept      json
// @Produce     json
// @Param       body body CreateReq true "Project input"
// @Success     201 {object} CreateRes
// @Failure     400 {object} httperr.ErrorResponse
// @Failure     409 {object} httperr.ErrorResponse
// @Failure     500 {object} httperr.ErrorResponse
// @Router      /projects [post]
func (h *Handler) create(c fiber.Ctx) error {
	req := CreateReq{}
	if err := c.Bind().Body(&req); err != nil {
		return httperr.BadRequest(c, "Invalid request body", nil)
	}

	res, err := h.svc.Create(CreateParams{WorkspaceID: utils.GetWorkspaceID(c), Body: req})
	if err != nil {
		if errors.Is(err, ErrProjectNameRequired) {
			return httperr.BadRequest(c, "Project name is required", map[string]string{"name": "Project name is required"})
		}
		if errors.Is(err, ErrSectionNotFound) {
			return httperr.BadRequest(c, err.Error(), map[string]string{"section": err.Error()})
		}
		if errors.Is(err, ErrPlantNotFound) {
			return httperr.BadRequest(c, err.Error(), map[string]string{"plant": err.Error()})
		}
		if errors.Is(err, ErrProjectAlreadyExists) {
			return httperr.Conflict(c, err.Error())
		}
		return httperr.Internal(c, "Failed to create project")
	}

	return c.Status(fiber.StatusCreated).JSON(res)
}

// Get godoc
// @id          getProject
// @Summary     Get project by ID
// @Tags        projects
// @Produce     json
// @Param       id path string true "Project ID"
// @Success     200 {object} GetRes
// @Failure     400 {object} httperr.ErrorResponse
// @Failure     404 {object} httperr.ErrorResponse
// @Failure     500 {object} httperr.ErrorResponse
// @Router      /projects/{id} [get]
func (h *Handler) get(c fiber.Ctx) error {
	id, err := utils.ParseID(c.Params("id"))
	if err != nil {
		return httperr.BadRequest(c, "Invalid project ID", nil)
	}

	res, err := h.svc.Get(GetParams{ID: id, WorkspaceID: utils.GetWorkspaceID(c)})
	if err != nil {
		if errors.Is(err, ErrProjectNotFound) {
			return httperr.NotFound(c, "Project not found")
		}
		return httperr.Internal(c, "Failed to fetch project")
	}

	return c.JSON(res)
}

// Update godoc
// @id          updateProject
// @Summary     Update project
// @Tags        projects
// @Accept      json
// @Produce     json
// @Param       id path string true "Project ID"
// @Param       body body UpdateReq true "Project update data"
// @Success     200 {object} UpdateRes
// @Failure     400 {object} httperr.ErrorResponse
// @Failure     404 {object} httperr.ErrorResponse
// @Failure     409 {object} httperr.ErrorResponse
// @Failure     500 {object} httperr.ErrorResponse
// @Router      /projects/{id} [put]
func (h *Handler) update(c fiber.Ctx) error {
	id, err := utils.ParseID(c.Params("id"))
	if err != nil {
		return httperr.BadRequest(c, "Invalid project ID", nil)
	}

	req := UpdateReq{}
	if err := c.Bind().Body(&req); err != nil {
		return httperr.BadRequest(c, "Invalid request body", nil)
	}

	res, err := h.svc.Update(UpdateParams{ID: id, WorkspaceID: utils.GetWorkspaceID(c), Body: req})
	if err != nil {
		if errors.Is(err, ErrProjectNotFound) {
			return httperr.NotFound(c, "Project not found")
		}
		if errors.Is(err, ErrSectionNotFound) {
			return httperr.BadRequest(c, err.Error(), map[string]string{"section": err.Error()})
		}
		if errors.Is(err, ErrPlantNotFound) {
			return httperr.BadRequest(c, err.Error(), map[string]string{"plant": err.Error()})
		}
		if errors.Is(err, ErrProjectAlreadyExists) {
			return httperr.Conflict(c, err.Error())
		}
		return httperr.Internal(c, "Failed to update project")
	}

	return c.JSON(res)
}

// Delete godoc
// @id          deleteProject
// @Summary     Delete project
// @Tags        projects
// @Param       id path string true "Project ID"
// @Success     200 {object} DeleteRes
// @Failure     400 {object} httperr.ErrorResponse
// @Failure     404 {object} httperr.ErrorResponse
// @Failure     500 {object} httperr.ErrorResponse
// @Router      /projects/{id} [delete]
func (h *Handler) delete(c fiber.Ctx) error {
	id, err := utils.ParseID(c.Params("id"))
	if err != nil {
		return httperr.BadRequest(c, "Invalid project ID", nil)
	}

	res, err := h.svc.Delete(DeleteParams{ID: id, WorkspaceID: utils.GetWorkspaceID(c)})
	if err != nil {
		if errors.Is(err, ErrProjectNotFound) {
			return httperr.NotFound(c, "Project not found")
		}
		return httperr.Internal(c, "Failed to delete project")
	}

	return c.JSON(res)
}

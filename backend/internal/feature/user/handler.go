package user

import (
	"errors"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"

	"construct/backend/internal/platform/httperr"
	"construct/backend/internal/platform/httpquery"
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
	adminOnly fiber.Handler,
) {
	api.Get("/users", authReq, adminOnly, h.listUsers)
	api.Post("/users", authReq, adminOnly, h.createUser)
	api.Put("/users/:id", authReq, adminOnly, h.updateUser)
	api.Delete("/users/:id", authReq, adminOnly, h.deleteUser)
}

// ListUsers godoc
// @id          listUsers
// @Summary     List users (global admin only)
// @Tags        users
// @Produce     json
// @Param       includes query []string false "Related data to include (e.g. workspace)" collectionFormat(multi)
// @Param       keyword query string false "Search by name, email, role or workspace"
// @Success     200 {object} ListUsersRes
// @Router      /users [get]
func (h *Handler) listUsers(c fiber.Ctx) error {
	includes := httpquery.ParseIncludes(c)
	res, err := h.svc.ListUsers(ListUsersParams{
		Include: includes,
		Keyword: strings.TrimSpace(c.Query("keyword")),
	})
	if err != nil {
		return httperr.Internal(c, "Failed to fetch users")
	}
	return c.JSON(ListUsersRes{Data: res})
}

// CreateUser godoc
// @id          createUser
// @Summary     Create a user (global admin only)
// @Tags        users
// @Accept      json
// @Produce     json
// @Param       body body CreateUserReq true "User input"
// @Success     201 {object} CreateUserRes
// @Failure     400 {object} httperr.ErrorResponse
// @Failure     403 {object} httperr.ErrorResponse
// @Router      /users [post]
func (h *Handler) createUser(c fiber.Ctx) error {
	req := CreateUserReq{}
	if err := c.Bind().Body(&req); err != nil {
		return httperr.BadRequest(c, "Invalid request body", nil)
	}
	res, err := h.svc.CreateUser(CreateUserParams{WorkspaceID: req.WorkspaceID, Body: req})
	if err != nil {
		switch {
		case errors.Is(err, ErrEmailRequired), errors.Is(err, ErrPasswordRequired),
			errors.Is(err, ErrInvalidRole), errors.Is(err, ErrWorkspaceRequired),
			errors.Is(err, ErrAdminHasWorkspace):
			return httperr.BadRequest(c, err.Error(), nil)
		case errors.Is(err, ErrUserAlreadyExists):
			return httperr.Conflict(c, err.Error())
		}
		return httperr.Internal(c, "Failed to create user")
	}
	return c.Status(fiber.StatusCreated).JSON(CreateUserRes{Data: *res})
}

// UpdateUser godoc
// @id          updateUser
// @Summary     Update a user's role and workspace (global admin only)
// @Tags        users
// @Accept      json
// @Produce     json
// @Param       id path string true "User ID"
// @Param       body body UpdateUserReq true "User input"
// @Success     200 {object} UpdateUserRes
// @Failure     400 {object} httperr.ErrorResponse
// @Failure     403 {object} httperr.ErrorResponse
// @Failure     404 {object} httperr.ErrorResponse
// @Router      /users/{id} [put]
func (h *Handler) updateUser(c fiber.Ctx) error {
	idValue, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return httperr.BadRequest(c, "Invalid user ID", nil)
	}
	id := uint(idValue)
	req := UpdateUserReq{}
	if err := c.Bind().Body(&req); err != nil {
		return httperr.BadRequest(c, "Invalid request body", nil)
	}
	res, err := h.svc.UpdateUser(UpdateUserParams{UserID: id, Body: req})
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidRole), errors.Is(err, ErrWorkspaceRequired),
			errors.Is(err, ErrAdminHasWorkspace), errors.Is(err, ErrNameRequired),
			errors.Is(err, ErrEmailRequired):
			return httperr.BadRequest(c, err.Error(), nil)
		case errors.Is(err, ErrUserAlreadyExists):
			return httperr.Conflict(c, err.Error())
		case errors.Is(err, ErrUserNotFound):
			return httperr.NotFound(c, err.Error())
		}
		return httperr.Internal(c, "Failed to update user")
	}
	return c.JSON(UpdateUserRes{Data: *res})
}

// DeleteUser godoc
// @id          deleteUser
// @Summary     Delete a user (global admin only)
// @Tags        users
// @Produce     json
// @Param       id path string true "User ID"
// @Success     200 {object} DeleteUserRes
// @Failure     403 {object} httperr.ErrorResponse
// @Failure     404 {object} httperr.ErrorResponse
// @Router      /users/{id} [delete]
func (h *Handler) deleteUser(c fiber.Ctx) error {
	idValue, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return httperr.BadRequest(c, "Invalid user ID", nil)
	}
	if err := h.svc.DeleteUser(DeleteUserParams{ID: uint(idValue)}); err != nil {
		switch {
		case errors.Is(err, ErrUserNotFound), errors.Is(err, ErrWorkspaceMismatch):
			return httperr.NotFound(c, err.Error())
		case errors.Is(err, ErrCannotManageAdmin):
			return httperr.Forbidden(c, err.Error())
		}
		return httperr.Internal(c, "Failed to delete user")
	}
	return c.JSON(DeleteUserRes{Message: "User deleted"})
}

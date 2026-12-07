package workspace

import (
	"errors"

	"github.com/gofiber/fiber/v3"

	"construct/backend/internal/domain"
	userfeature "construct/backend/internal/feature/user"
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
	api.Get("/workspaces", authReq, h.listWorkspaces)
	api.Post("/workspaces", authReq, h.createWorkspace)
	api.Put("/workspaces/:id", authReq, h.updateWorkspace)
	api.Delete("/workspaces/:id", authReq, h.deleteWorkspace)
	api.Get("/workspaces/:id/members", authReq, workspaceReq, managerOnly, h.listMembers)
	api.Post("/workspaces/:id/members", authReq, workspaceReq, managerOnly, h.addMember)
	api.Put("/workspaces/:id/members/:userID", authReq, workspaceReq, managerOnly, h.updateMemberRole)
	api.Delete("/workspaces/:id/members/:userID", authReq, workspaceReq, managerOnly, h.removeMember)
}

func (h *Handler) requireAdmin(c fiber.Ctx) bool {
	user := utils.GetCurrentUser(c)
	if user == nil || user.Role != domain.RoleAdmin {
		_ = httperr.Forbidden(c, "Access denied: admin required")
		return false
	}
	return true
}

// memberWorkspaceID returns the workspace targeted by a member route. A global
// admin may target any workspace, but everyone else may only target the active
// workspace that the workspace middleware already validated. This prevents a
// manager from reading or mutating another workspace's members by swapping the
// path ID while keeping their own X-Workspace-ID header.
func (h *Handler) memberWorkspaceID(c fiber.Ctx) (uint, bool) {
	id, err := utils.ParseID(c.Params("id"))
	if err != nil {
		_ = httperr.BadRequest(c, "Invalid workspace ID", nil)
		return 0, false
	}
	user := utils.GetCurrentUser(c)
	if user != nil && user.Role == domain.RoleAdmin {
		return id, true
	}
	if active := utils.GetWorkspaceID(c); active == 0 || id != active {
		_ = httperr.Forbidden(c, "Access denied: workspace mismatch")
		return 0, false
	}
	return id, true
}

// ListWorkspaces godoc
// @id          listWorkspaces
// @Summary     List workspaces the caller belongs to
// @Tags        workspaces
// @Produce     json
// @Success     200 {object} ListWorkspacesRes
// @Router      /workspaces [get]
func (h *Handler) listWorkspaces(c fiber.Ctx) error {
	user := utils.GetCurrentUser(c)
	if user == nil {
		return httperr.Unauthorized(c, "Authentication required")
	}
	res, err := h.svc.ListWorkspaces(ListWorkspacesParams{
		UserID:  user.UserID,
		IsAdmin: user.Role == domain.RoleAdmin,
	})
	if err != nil {
		return httperr.Internal(c, "Failed to fetch workspaces")
	}
	return c.JSON(ListWorkspacesRes{Data: res})
}

// CreateWorkspace godoc
// @id          createWorkspace
// @Summary     Create a workspace (global admin only)
// @Tags        workspaces
// @Accept      json
// @Produce     json
// @Param       body body CreateWorkspaceReq true "Workspace input"
// @Success     201 {object} CreateWorkspaceRes
// @Failure     400 {object} httperr.ErrorResponse
// @Failure     403 {object} httperr.ErrorResponse
// @Router      /workspaces [post]
func (h *Handler) createWorkspace(c fiber.Ctx) error {
	if !h.requireAdmin(c) {
		return nil
	}
	req := CreateWorkspaceReq{}
	if err := c.Bind().Body(&req); err != nil {
		return httperr.BadRequest(c, "Invalid request body", nil)
	}
	res, err := h.svc.CreateWorkspace(CreateWorkspaceParams{Body: req})
	if err != nil {
		if errors.Is(err, ErrNameRequired) {
			return httperr.BadRequest(c, err.Error(), nil)
		}
		return httperr.Internal(c, "Failed to create workspace")
	}
	return c.Status(fiber.StatusCreated).JSON(CreateWorkspaceRes{Data: *res})
}

// UpdateWorkspace godoc
// @id          updateWorkspace
// @Summary     Update a workspace (global admin only)
// @Tags        workspaces
// @Accept      json
// @Produce     json
// @Param       id path string true "Workspace ID"
// @Param       body body UpdateWorkspaceReq true "Workspace input"
// @Success     200 {object} UpdateWorkspaceRes
// @Failure     400 {object} httperr.ErrorResponse
// @Failure     403 {object} httperr.ErrorResponse
// @Failure     404 {object} httperr.ErrorResponse
// @Router      /workspaces/{id} [put]
func (h *Handler) updateWorkspace(c fiber.Ctx) error {
	if !h.requireAdmin(c) {
		return nil
	}
	id, err := utils.ParseID(c.Params("id"))
	if err != nil {
		return httperr.BadRequest(c, "Invalid workspace ID", nil)
	}
	req := UpdateWorkspaceReq{}
	if err := c.Bind().Body(&req); err != nil {
		return httperr.BadRequest(c, "Invalid request body", nil)
	}
	res, err := h.svc.UpdateWorkspace(UpdateWorkspaceParams{ID: id, Body: req})
	if err != nil {
		switch {
		case errors.Is(err, ErrNameRequired):
			return httperr.BadRequest(c, err.Error(), nil)
		case errors.Is(err, ErrWorkspaceNotFound):
			return httperr.NotFound(c, err.Error())
		}
		return httperr.Internal(c, "Failed to update workspace")
	}
	return c.JSON(UpdateWorkspaceRes{Data: *res})
}

// DeleteWorkspace godoc
// @id          deleteWorkspace
// @Summary     Delete a workspace (global admin only)
// @Tags        workspaces
// @Produce     json
// @Param       id path string true "Workspace ID"
// @Success     200 {object} DeleteWorkspaceRes
// @Failure     403 {object} httperr.ErrorResponse
// @Failure     404 {object} httperr.ErrorResponse
// @Router      /workspaces/{id} [delete]
func (h *Handler) deleteWorkspace(c fiber.Ctx) error {
	if !h.requireAdmin(c) {
		return nil
	}
	id, err := utils.ParseID(c.Params("id"))
	if err != nil {
		return httperr.BadRequest(c, "Invalid workspace ID", nil)
	}
	deleted, err := h.svc.DeleteWorkspace(DeleteWorkspaceParams{ID: id})
	if err != nil {
		return httperr.Internal(c, "Failed to delete workspace")
	}
	if !deleted {
		return httperr.NotFound(c, ErrWorkspaceNotFound.Error())
	}
	return c.JSON(DeleteWorkspaceRes{Message: "Workspace deleted"})
}

// ListMembers godoc
// @id          listWorkspaceMembers
// @Summary     List workspace members
// @Tags        workspaces
// @Produce     json
// @Param       id path string true "Workspace ID"
// @Success     200 {object} ListMembersRes
// @Router      /workspaces/{id}/members [get]
func (h *Handler) listMembers(c fiber.Ctx) error {
	workspaceID, ok := h.memberWorkspaceID(c)
	if !ok {
		return nil
	}
	res, err := h.svc.ListMembers(ListMembersParams{
		WorkspaceID: workspaceID,
	})
	if err != nil {
		return httperr.Internal(c, "Failed to fetch members")
	}
	return c.JSON(ListMembersRes{Data: res})
}

// AddMember godoc
// @id          addWorkspaceMember
// @Summary     Add a user to a workspace
// @Tags        workspaces
// @Accept      json
// @Produce     json
// @Param       id path string true "Workspace ID"
// @Param       body body AddMemberReq true "Member input"
// @Success     201 {object} AddMemberRes
// @Failure     400 {object} httperr.ErrorResponse
// @Failure     404 {object} httperr.ErrorResponse
// @Router      /workspaces/{id}/members [post]
func (h *Handler) addMember(c fiber.Ctx) error {
	workspaceID, ok := h.memberWorkspaceID(c)
	if !ok {
		return nil
	}
	req := AddMemberReq{}
	if err := c.Bind().Body(&req); err != nil {
		return httperr.BadRequest(c, "Invalid request body", nil)
	}
	res, err := h.svc.AddMember(AddMemberParams{
		WorkspaceID: workspaceID,
		Body:        req,
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrEmailRequired), errors.Is(err, userfeature.ErrPasswordRequired),
			errors.Is(err, userfeature.ErrInvalidRole), errors.Is(err, userfeature.ErrWorkspaceRequired),
			errors.Is(err, userfeature.ErrAdminHasWorkspace):
			return httperr.BadRequest(c, err.Error(), nil)
		case errors.Is(err, userfeature.ErrUserAlreadyExists), errors.Is(err, ErrAlreadyMember):
			return httperr.Conflict(c, err.Error())
		}
		return httperr.Internal(c, "Failed to add member")
	}
	return c.Status(fiber.StatusCreated).JSON(AddMemberRes{Data: *res})
}

// UpdateMemberRole godoc
// @id          updateWorkspaceMemberRole
// @Summary     Update a workspace member's role (manager or member)
// @Tags        workspaces
// @Accept      json
// @Produce     json
// @Param       id path string true "Workspace ID"
// @Param       userID path string true "User ID"
// @Param       body body UpdateMemberRoleReq true "Role input"
// @Success     200 {object} UpdateMemberRoleRes
// @Failure     400 {object} httperr.ErrorResponse
// @Failure     404 {object} httperr.ErrorResponse
// @Router      /workspaces/{id}/members/{userID} [put]
func (h *Handler) updateMemberRole(c fiber.Ctx) error {
	workspaceID, ok := h.memberWorkspaceID(c)
	if !ok {
		return nil
	}
	userID, err := utils.ParseID(c.Params("userID"))
	if err != nil {
		return httperr.BadRequest(c, "Invalid user ID", nil)
	}
	req := UpdateMemberRoleReq{}
	if err := c.Bind().Body(&req); err != nil {
		return httperr.BadRequest(c, "Invalid request body", nil)
	}
	res, err := h.svc.UpdateMemberRole(UpdateMemberRoleParams{
		WorkspaceID: workspaceID,
		UserID:      userID,
		Body:        req,
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrMemberNotFound):
			return httperr.NotFound(c, err.Error())
		case errors.Is(err, userfeature.ErrInvalidRole), errors.Is(err, userfeature.ErrNameRequired),
			errors.Is(err, userfeature.ErrEmailRequired):
			return httperr.BadRequest(c, err.Error(), nil)
		case errors.Is(err, userfeature.ErrUserAlreadyExists):
			return httperr.Conflict(c, err.Error())
		}
		return httperr.Internal(c, "Failed to update member role")
	}
	return c.JSON(UpdateMemberRoleRes{Data: *res})
}

// RemoveMember godoc
// @id          removeWorkspaceMember
// @Summary     Remove a user from a workspace
// @Tags        workspaces
// @Param       id path string true "Workspace ID"
// @Param       userID path string true "User ID"
// @Success     200 {object} DeleteMemberRes
// @Router      /workspaces/{id}/members/{userID} [delete]
func (h *Handler) removeMember(c fiber.Ctx) error {
	workspaceID, ok := h.memberWorkspaceID(c)
	if !ok {
		return nil
	}
	userID, err := utils.ParseID(c.Params("userID"))
	if err != nil {
		return httperr.BadRequest(c, "Invalid user ID", nil)
	}
	deleted, err := h.svc.RemoveMember(RemoveMemberParams{
		WorkspaceID: workspaceID,
		UserID:      userID,
	})
	if err != nil {
		if errors.Is(err, ErrMemberNotFound) {
			return httperr.NotFound(c, err.Error())
		}
		return httperr.Internal(c, "Failed to remove member")
	}
	if !deleted {
		return httperr.NotFound(c, ErrMemberNotFound.Error())
	}
	return c.JSON(DeleteMemberRes{Message: "Member removed"})
}

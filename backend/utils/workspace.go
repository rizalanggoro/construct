package utils

import (
	"strconv"

	"github.com/gofiber/fiber/v3"

	"construct/backend/internal/domain"
	"construct/backend/internal/platform/httperr"
)

const (
	// WorkspaceHeader is the active tenant sent by the client on every
	// workspace-scoped request.
	WorkspaceHeader = "X-Workspace-ID"

	workspaceLocalKey     = "workspace_id"
	workspaceRoleLocalKey = "workspace_role"
)

// GetWorkspaceID returns the workspace resolved by WorkspaceMiddleware.
func GetWorkspaceID(c fiber.Ctx) uint {
	id, ok := c.Locals(workspaceLocalKey).(uint)
	if !ok {
		return 0
	}
	return id
}

// GetWorkspaceRole returns the caller's effective role in the active workspace.
// A global admin is always treated as a manager.
func GetWorkspaceRole(c fiber.Ctx) domain.UserRole {
	role, ok := c.Locals(workspaceRoleLocalKey).(domain.UserRole)
	if !ok {
		return ""
	}
	return role
}

// WorkspaceAccess resolves the effective role of userID inside workspaceID.
// It must return an error when the user is not a member.
type WorkspaceAccess func(userID uint, workspaceID uint) (domain.UserRole, error)

// WorkspaceMiddleware validates the active workspace header and stores the
// resolved workspace ID and effective role in fiber locals.
func WorkspaceMiddleware(access WorkspaceAccess) fiber.Handler {
	return func(c fiber.Ctx) error {
		user := GetCurrentUser(c)
		if user == nil {
			return httperr.Unauthorized(c, "Authentication required")
		}

		raw := c.Get(WorkspaceHeader)
		workspaceID, err := strconv.ParseUint(raw, 10, 64)
		if raw == "" || err != nil || workspaceID == 0 {
			return httperr.BadRequest(c, "Valid X-Workspace-ID header is required", nil)
		}

		role, err := access(user.UserID, uint(workspaceID))
		if err != nil {
			return httperr.Forbidden(c, "Access denied: not a member of this workspace")
		}

		c.Locals(workspaceLocalKey, uint(workspaceID))
		c.Locals(workspaceRoleLocalKey, role)
		return c.Next()
	}
}

// RequireWorkspaceRole checks the caller's effective role in the active workspace.
func RequireWorkspaceRole(roles ...domain.UserRole) fiber.Handler {
	return func(c fiber.Ctx) error {
		role := GetWorkspaceRole(c)
		if role == "" {
			return httperr.Unauthorized(c, "Workspace context required")
		}
		for _, r := range roles {
			if role == r {
				return c.Next()
			}
		}
		return httperr.Forbidden(c, "Access denied: insufficient workspace permissions")
	}
}

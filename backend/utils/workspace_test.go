package utils

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"construct/backend/internal/domain"
	"construct/backend/internal/feature/auth"
)

func newWorkspaceApp(access WorkspaceAccess) *fiber.App {
	app := fiber.New()
	parse := func(string) (*auth.SessionPayload, error) {
		return &auth.SessionPayload{UserID: 1, Role: domain.RoleMember}, nil
	}
	app.Get("/scoped", AuthMiddleware(parse), WorkspaceMiddleware(access), func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"workspace_id":   GetWorkspaceID(c),
			"workspace_role": string(GetWorkspaceRole(c)),
		})
	})
	app.Get("/manage", AuthMiddleware(parse), WorkspaceMiddleware(access), RequireWorkspaceRole(domain.RoleManager), func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})
	return app
}

func scopedRequest(app *fiber.App, path string, workspaceID string) int {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Header.Set(fiber.HeaderAuthorization, "Bearer token")
	if workspaceID != "" {
		req.Header.Set(WorkspaceHeader, workspaceID)
	}
	res, err := app.Test(req)
	if err != nil {
		return fiber.StatusInternalServerError
	}
	defer res.Body.Close()
	_, _ = io.Copy(io.Discard, res.Body)
	return res.StatusCode
}

func TestWorkspaceMiddleware_ValidWorkspace_StoresContext(t *testing.T) {
	// Arrange
	access := func(_ uint, _ uint) (domain.UserRole, error) {
		return domain.RoleMember, nil
	}
	app := newWorkspaceApp(access)

	// Act
	status := scopedRequest(app, "/scoped", "7")

	// Assert
	if status != fiber.StatusOK {
		t.Fatalf("expected 200, got %d", status)
	}
}

func TestWorkspaceMiddleware_MissingHeader_ReturnsBadRequest(t *testing.T) {
	// Arrange
	access := func(_ uint, _ uint) (domain.UserRole, error) {
		return domain.RoleMember, nil
	}
	app := newWorkspaceApp(access)

	// Act
	status := scopedRequest(app, "/scoped", "")

	// Assert
	if status != fiber.StatusBadRequest {
		t.Fatalf("expected 400, got %d", status)
	}
}

func TestWorkspaceMiddleware_NonMember_ReturnsForbidden(t *testing.T) {
	// Arrange
	access := func(_ uint, _ uint) (domain.UserRole, error) {
		return "", gorm.ErrRecordNotFound
	}
	app := newWorkspaceApp(access)

	// Act
	status := scopedRequest(app, "/scoped", "7")

	// Assert
	if status != fiber.StatusForbidden {
		t.Fatalf("expected 403, got %d", status)
	}
}

func TestRequireWorkspaceRole_MemberRole_ReturnsForbidden(t *testing.T) {
	// Arrange
	access := func(_ uint, _ uint) (domain.UserRole, error) {
		return domain.RoleMember, nil
	}
	app := newWorkspaceApp(access)

	// Act
	status := scopedRequest(app, "/manage", "7")

	// Assert
	if status != fiber.StatusForbidden {
		t.Fatalf("expected 403, got %d", status)
	}
}

func TestRequireWorkspaceRole_ManagerRole_Succeeds(t *testing.T) {
	// Arrange
	access := func(_ uint, _ uint) (domain.UserRole, error) {
		return domain.RoleManager, nil
	}
	app := newWorkspaceApp(access)

	// Act
	status := scopedRequest(app, "/manage", "7")

	// Assert
	if status != fiber.StatusOK {
		t.Fatalf("expected 200, got %d", status)
	}
}

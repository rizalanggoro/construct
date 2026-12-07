package workspace

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"

	"construct/backend/internal/domain"
	"construct/backend/internal/feature/auth"
)

func newMemberHandlerApp(
	handler *Handler,
	userID uint,
	role domain.UserRole,
	activeWorkspaceID uint,
) *fiber.App {
	app := fiber.New()
	app.Use(func(c fiber.Ctx) error {
		c.Locals("user", &auth.SessionPayload{UserID: userID, Role: role})
		c.Locals("workspace_id", activeWorkspaceID)
		c.Locals("workspace_role", role)
		return c.Next()
	})
	app.Get("/workspaces/:id/members", handler.listMembers)
	app.Post("/workspaces/:id/members", handler.addMember)
	return app
}

func TestListMembers_ManagerOtherWorkspace_ReturnsForbidden(t *testing.T) {
	// Arrange
	svc, _, _ := newTestService()
	app := newMemberHandlerApp(NewHandler(svc), 2, domain.RoleManager, 1)

	// Act
	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/workspaces/2/members", nil))

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", resp.StatusCode)
	}
}

func TestListMembers_ManagerOwnWorkspace_ReturnsMembers(t *testing.T) {
	// Arrange
	svc, _, _ := newTestService()
	app := newMemberHandlerApp(NewHandler(svc), 2, domain.RoleManager, 1)

	// Act
	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/workspaces/1/members", nil))

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func TestListMembers_AdminOtherWorkspace_Succeeds(t *testing.T) {
	// Arrange
	svc, _, _ := newTestService()
	app := newMemberHandlerApp(NewHandler(svc), 1, domain.RoleAdmin, 1)

	// Act
	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/workspaces/2/members", nil))

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func TestAddMember_ManagerOtherWorkspace_ReturnsForbidden(t *testing.T) {
	// Arrange
	svc, _, _ := newTestService()
	app := newMemberHandlerApp(NewHandler(svc), 2, domain.RoleManager, 1)
	req := httptest.NewRequest(
		http.MethodPost,
		"/workspaces/2/members",
		nil,
	)
	req.Header.Set("Content-Type", "application/json")

	// Act
	resp, err := app.Test(req)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", resp.StatusCode)
	}
}

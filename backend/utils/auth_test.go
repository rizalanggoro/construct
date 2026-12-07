package utils

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"

	"construct/backend/internal/domain"
	"construct/backend/internal/feature/auth"
)

func TestAuthMiddleware(t *testing.T) {
	parseToken := func(token string) (*auth.SessionPayload, error) {
		if token == "valid-token" {
			return &auth.SessionPayload{
				UserID: 1,
				Email:  "test@example.com",
				Name:   "Tester",
				Role:   domain.RoleAdmin,
			}, nil
		}
		return nil, errors.New("bad token")
	}

	app := fiber.New()
	app.Get("/protected", AuthMiddleware(parseToken), func(c fiber.Ctx) error {
		user := GetCurrentUser(c)
		return c.SendString("Hello " + user.Name)
	})

	t.Run("missing bearer token returns 401", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("expected status 401, got %d", resp.StatusCode)
		}
	})

	t.Run("invalid bearer token returns 401", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		req.Header.Set(fiber.HeaderAuthorization, "Bearer invalid-token")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("expected status 401, got %d", resp.StatusCode)
		}
	})

	t.Run("cookie is not accepted as access credential", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		req.AddCookie(&http.Cookie{Name: auth.RefreshCookieName, Value: "valid-token"})
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("expected status 401, got %d", resp.StatusCode)
		}
	})

	t.Run("valid bearer token succeeds", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		req.Header.Set(fiber.HeaderAuthorization, "Bearer valid-token")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Errorf("expected status 200, got %d", resp.StatusCode)
		}
	})
}

func TestRequireRole(t *testing.T) {
	app := fiber.New()
	app.Get("/admin-only", func(c fiber.Ctx) error {
		role := c.Query("role")
		if role != "" {
			c.Locals("user", &auth.SessionPayload{
				UserID: 1,
				Role:   domain.UserRole(role),
			})
		}
		return c.Next()
	}, RequireRole(domain.RoleAdmin), func(c fiber.Ctx) error {
		return c.SendString("admin ok")
	})

	t.Run("unauthenticated user returns 401", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/admin-only", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("expected 401, got %d", resp.StatusCode)
		}
	})

	t.Run("staff role returns 403", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/admin-only?role=staff", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.StatusCode != http.StatusForbidden {
			t.Errorf("expected 403, got %d", resp.StatusCode)
		}
	})

	t.Run("admin role returns 200", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/admin-only?role=admin", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Errorf("expected 200, got %d", resp.StatusCode)
		}
	})
}

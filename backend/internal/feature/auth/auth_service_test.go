package auth

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"musashi/backend/internal/domain"
	"musashi/backend/internal/platform/config"
)

type mockAuthRepo struct {
	findFn func(opts UserFindOptions) (*domain.User, error)
}

func (m *mockAuthRepo) Find(_ *gorm.DB, opts UserFindOptions) (*domain.User, error) {
	if m.findFn != nil {
		return m.findFn(opts)
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *mockAuthRepo) Create(_ *gorm.DB, _ *domain.User) error { return ErrNotImplemented }

func (m *mockAuthRepo) List(_ *gorm.DB, _ UserListOptions) ([]domain.User, error) {
	return nil, ErrNotImplemented
}

func (m *mockAuthRepo) Update(_ *gorm.DB, _ *domain.User) error { return ErrNotImplemented }

func (m *mockAuthRepo) Delete(_ *gorm.DB, _ uint) (bool, error) {
	return false, ErrNotImplemented
}

type mockRefreshRepo struct {
	createFn func(entity *domain.RefreshToken) error
	findFn   func(opts RefreshTokenFindOptions) (*domain.RefreshToken, error)
	deleteFn func(id uint) (bool, error)
}

func (m *mockRefreshRepo) Create(_ *gorm.DB, entity *domain.RefreshToken) error {
	if m.createFn != nil {
		return m.createFn(entity)
	}
	return nil
}

func (m *mockRefreshRepo) Find(_ *gorm.DB, opts RefreshTokenFindOptions) (*domain.RefreshToken, error) {
	if m.findFn != nil {
		return m.findFn(opts)
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *mockRefreshRepo) List(_ *gorm.DB, _ RefreshTokenListOptions) ([]domain.RefreshToken, error) {
	return nil, nil
}

func (m *mockRefreshRepo) Update(_ *gorm.DB, _ *domain.RefreshToken) error {
	return nil
}

func (m *mockRefreshRepo) Delete(_ *gorm.DB, id uint) (bool, error) {
	if m.deleteFn != nil {
		return m.deleteFn(id)
	}
	return true, nil
}

func newTestUser(t *testing.T, password string) *domain.User {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("failed to hash password: %v", err)
	}
	return &domain.User{
		ID:           1,
		Email:        "admin@musashi.local",
		Name:         "Admin",
		PasswordHash: string(hash),
		Role:         domain.RoleAdmin,
	}
}

func testConfig() config.Config {
	return config.Config{
		AppEnv:          "development",
		JWTAccessSecret: "test-access-secret",
		JWTAccessTTL:    time.Minute,
		JWTRefreshTTL:   7 * 24 * time.Hour,
	}
}

func TestAuthService_Login(t *testing.T) {
	user := newTestUser(t, "secret123")
	var stored domain.RefreshToken
	repo := &mockAuthRepo{
		findFn: func(opts UserFindOptions) (*domain.User, error) {
			if opts.Email != nil && *opts.Email == user.Email {
				return user, nil
			}
			return nil, gorm.ErrRecordNotFound
		},
	}
	refreshRepo := &mockRefreshRepo{
		createFn: func(entity *domain.RefreshToken) error {
			stored = *entity
			stored.ID = 1
			return nil
		},
		findFn: func(opts RefreshTokenFindOptions) (*domain.RefreshToken, error) {
			if opts.Token != nil && *opts.Token == stored.Token {
				return &stored, nil
			}
			return nil, gorm.ErrRecordNotFound
		},
	}
	svc := NewService(nil, repo, refreshRepo, testConfig())

	t.Run("successful login", func(t *testing.T) {
		gotUser, pair, err := svc.Login(LoginParams{Body: LoginReq{
			Email: user.Email, Password: "secret123",
		}})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if gotUser.ID != 1 || pair.AccessToken == "" || pair.RefreshToken == "" {
			t.Fatalf("expected user and token pair, got %+v, %+v", gotUser, pair)
		}
		if pair.ExpiresIn != 60 {
			t.Fatalf("expected 60s access TTL, got %d", pair.ExpiresIn)
		}

		payload, err := svc.ParseToken(ParseTokenParams{Token: pair.AccessToken})
		if err != nil {
			t.Fatalf("failed to parse access token: %v", err)
		}
		if payload.UserID != 1 || payload.Email != user.Email || payload.Role != domain.RoleAdmin {
			t.Fatalf("mismatched payload: %+v", payload)
		}
	})

	t.Run("user not found returns invalid credentials", func(t *testing.T) {
		_, _, err := svc.Login(LoginParams{Body: LoginReq{
			Email: "unknown@musashi.local", Password: "secret123",
		}})
		if !errors.Is(err, ErrInvalidCredentials) {
			t.Fatalf("expected ErrInvalidCredentials, got %v", err)
		}
	})

	t.Run("wrong password returns invalid credentials", func(t *testing.T) {
		_, _, err := svc.Login(LoginParams{Body: LoginReq{
			Email: user.Email, Password: "wrongpassword",
		}})
		if !errors.Is(err, ErrInvalidCredentials) {
			t.Fatalf("expected ErrInvalidCredentials, got %v", err)
		}
	})
}

func TestAuthService_Refresh(t *testing.T) {
	user := newTestUser(t, "secret123")
	var stored domain.RefreshToken
	repo := &mockAuthRepo{
		findFn: func(opts UserFindOptions) (*domain.User, error) {
			if (opts.Email != nil && *opts.Email == user.Email) || (opts.ID != nil && *opts.ID == user.ID) {
				return user, nil
			}
			return nil, gorm.ErrRecordNotFound
		},
	}
	refreshRepo := &mockRefreshRepo{
		createFn: func(entity *domain.RefreshToken) error {
			stored = *entity
			stored.ID = 1
			return nil
		},
		findFn: func(opts RefreshTokenFindOptions) (*domain.RefreshToken, error) {
			if opts.Token != nil && *opts.Token == stored.Token {
				return &stored, nil
			}
			return nil, gorm.ErrRecordNotFound
		},
	}
	svc := NewService(nil, repo, refreshRepo, testConfig())

	_, pair, err := svc.Login(LoginParams{Body: LoginReq{Email: user.Email, Password: "secret123"}})
	if err != nil {
		t.Fatalf("unexpected login error: %v", err)
	}

	t.Run("rotates refresh token", func(t *testing.T) {
		gotUser, rotated, err := svc.Refresh(RefreshParams{Token: pair.RefreshToken})
		if err != nil {
			t.Fatalf("unexpected refresh error: %v", err)
		}
		if gotUser.ID != user.ID || rotated.AccessToken == "" || rotated.RefreshToken == pair.RefreshToken {
			t.Fatalf("expected a rotated pair for the same user")
		}
		if _, err := svc.ParseToken(ParseTokenParams{Token: rotated.AccessToken}); err != nil {
			t.Fatalf("failed to parse refreshed access token: %v", err)
		}
	})

	t.Run("unknown refresh token", func(t *testing.T) {
		if _, _, err := svc.Refresh(RefreshParams{Token: "not-a-saved-token"}); !errors.Is(err, ErrInvalidToken) {
			t.Fatalf("expected ErrInvalidToken, got %v", err)
		}
	})
}

func TestAuthService_ParseToken(t *testing.T) {
	svc := NewService(nil, &mockAuthRepo{}, &mockRefreshRepo{}, testConfig())
	user := &domain.User{ID: 2, Email: "test@local", Role: domain.RoleStaff}

	t.Run("malformed token", func(t *testing.T) {
		_, err := svc.ParseToken(ParseTokenParams{Token: "not-a-valid-token"})
		if !errors.Is(err, ErrInvalidToken) {
			t.Errorf("expected ErrInvalidToken, got %v", err)
		}
	})

	t.Run("tampered signature", func(t *testing.T) {
		token, err := svc.signToken(user)
		if err != nil {
			t.Fatalf("failed to create token: %v", err)
		}
		parts := strings.Split(token, ".")
		tampered := parts[0] + "." + parts[1] + ".invalidsignature"
		if _, err := svc.ParseToken(ParseTokenParams{Token: tampered}); !errors.Is(err, ErrInvalidSignature) {
			t.Errorf("expected ErrInvalidSignature, got %v", err)
		}
	})

	t.Run("expired token", func(t *testing.T) {
		expiredSvc := NewService(nil, &mockAuthRepo{}, &mockRefreshRepo{}, config.Config{
			JWTAccessSecret: "test-access-secret",
			JWTAccessTTL:    -time.Hour,
			JWTRefreshTTL:   7 * 24 * time.Hour,
		})
		token, err := expiredSvc.signToken(user)
		if err != nil {
			t.Fatalf("failed to create token: %v", err)
		}
		if _, err := svc.ParseToken(ParseTokenParams{Token: token}); !errors.Is(err, ErrTokenExpired) {
			t.Errorf("expected ErrTokenExpired, got %v", err)
		}
	})
}

func TestAuthHandler(t *testing.T) {
	user := newTestUser(t, "admin123")
	var stored domain.RefreshToken
	repo := &mockAuthRepo{
		findFn: func(opts UserFindOptions) (*domain.User, error) {
			if (opts.Email != nil && *opts.Email == user.Email) || (opts.ID != nil && *opts.ID == user.ID) {
				return user, nil
			}
			return nil, gorm.ErrRecordNotFound
		},
	}
	refreshRepo := &mockRefreshRepo{
		createFn: func(entity *domain.RefreshToken) error {
			stored = *entity
			stored.ID = 1
			return nil
		},
		findFn: func(opts RefreshTokenFindOptions) (*domain.RefreshToken, error) {
			if opts.Token != nil && *opts.Token == stored.Token {
				return &stored, nil
			}
			return nil, gorm.ErrRecordNotFound
		},
	}

	handler := NewHandler(NewService(nil, repo, refreshRepo, testConfig()))
	app := fiber.New()
	app.Post("/auth/login", handler.login)
	app.Post("/auth/refresh", handler.refresh)
	app.Post("/auth/logout", handler.logout)

	var refreshCookie *http.Cookie

	t.Run("HTTP login sets refresh cookie", func(t *testing.T) {
		body := strings.NewReader(`{"email":"admin@musashi.local","password":"admin123"}`)
		req := httptest.NewRequest(http.MethodPost, "/auth/login", body)
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected status 200, got %d", resp.StatusCode)
		}
		for _, c := range resp.Cookies() {
			if c.Name == RefreshCookieName && c.Value != "" && c.HttpOnly {
				refreshCookie = c
			}
		}
		if refreshCookie == nil {
			t.Fatalf("expected HttpOnly refresh cookie to be set")
		}
		if refreshCookie.Path != "/api/v1/auth" {
			t.Errorf("unexpected cookie path: %s", refreshCookie.Path)
		}
	})

	t.Run("HTTP refresh rotates session", func(t *testing.T) {
		if refreshCookie == nil {
			t.Skip("login did not set a refresh cookie")
		}
		req := httptest.NewRequest(http.MethodPost, "/auth/refresh", nil)
		req.AddCookie(refreshCookie)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected status 200, got %d", resp.StatusCode)
		}
		for _, c := range resp.Cookies() {
			if c.Name == RefreshCookieName && c.Value != "" && c.Value != refreshCookie.Value {
				return
			}
		}
		t.Errorf("expected rotated refresh cookie")
	})

	t.Run("HTTP refresh without cookie returns 401", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/auth/refresh", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("expected status 401, got %d", resp.StatusCode)
		}
	})

	t.Run("HTTP logout clears refresh cookie", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Errorf("expected status 200, got %d", resp.StatusCode)
		}
		for _, c := range resp.Cookies() {
			if c.Name == RefreshCookieName && c.MaxAge < 0 {
				return
			}
		}
		t.Errorf("expected cleared refresh cookie with max age < 0")
	})
}

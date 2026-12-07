package auth

import (
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v3"

	"construct/backend/internal/platform/httperr"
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
	api.Post("/auth/login", h.login)
	api.Post("/auth/refresh", h.refresh)
	api.Post("/auth/logout", h.logout)
}

func (h *Handler) setRefreshCookie(c fiber.Ctx, token string) {
	c.Cookie(&fiber.Cookie{
		Name:     RefreshCookieName,
		Value:    token,
		Path:     "/api/v1/auth",
		HTTPOnly: true,
		Secure:   !h.svc.cfg.IsDev(),
		SameSite: "Lax",
		MaxAge:   int(h.svc.cfg.JWTRefreshTTL.Seconds()),
	})
}

func (h *Handler) clearRefreshCookie(c fiber.Ctx) {
	c.Cookie(&fiber.Cookie{
		Name:     RefreshCookieName,
		Value:    "",
		Path:     "/api/v1/auth",
		HTTPOnly: true,
		Secure:   !h.svc.cfg.IsDev(),
		SameSite: "Lax",
		MaxAge:   -1,
	})
}

// Login godoc
// @id          login
// @Summary     Login
// @Tags        auth
// @Accept      json
// @Produce     json
// @Param       body body LoginReq true "Login credentials"
// @Success     200 {object} LoginRes
// @Failure     400 {object} httperr.ErrorResponse
// @Failure     401 {object} httperr.ErrorResponse
// @Router      /auth/login [post]
func (h *Handler) login(c fiber.Ctx) error {
	var req LoginReq
	if err := c.Bind().Body(&req); err != nil {
		return httperr.BadRequest(c, "Invalid request body", nil)
	}
	if req.Email == "" || req.Password == "" {
		return httperr.BadRequest(c, "Email and password are required", nil)
	}

	user, pair, err := h.svc.Login(LoginParams{Body: req})
	if err != nil {
		if errors.Is(err, ErrInvalidCredentials) {
			return httperr.Unauthorized(c, "Invalid email or password")
		}
		return httperr.Internal(c, "Failed to create session")
	}

	h.setRefreshCookie(c, pair.RefreshToken)
	return c.JSON(LoginRes{
		ID:        strconv.FormatUint(uint64(user.ID), 10),
		Email:     user.Email,
		Name:      user.Name,
		Role:      user.Role,
		Token:     pair.AccessToken,
		ExpiresIn: pair.ExpiresIn,
	})
}

// Refresh godoc
// @id          refreshToken
// @Summary     Refresh access token using the refresh cookie
// @Tags        auth
// @Produce     json
// @Success     200 {object} RefreshRes
// @Failure     401 {object} httperr.ErrorResponse
// @Failure     500 {object} httperr.ErrorResponse
// @Router      /auth/refresh [post]
func (h *Handler) refresh(c fiber.Ctx) error {
	token := c.Cookies(RefreshCookieName)
	if token == "" {
		return httperr.Unauthorized(c, "Refresh token required")
	}

	_, pair, err := h.svc.Refresh(RefreshParams{Token: token})
	if err != nil {
		switch {
		case errors.Is(err, ErrTokenExpired), errors.Is(err, ErrInvalidToken):
			h.clearRefreshCookie(c)
			return httperr.Unauthorized(c, "Session expired")
		default:
			return httperr.Internal(c, "Failed to refresh session")
		}
	}

	h.setRefreshCookie(c, pair.RefreshToken)
	return c.JSON(RefreshRes{Token: pair.AccessToken, ExpiresIn: pair.ExpiresIn})
}

// Logout godoc
// @id          logout
// @Summary     Logout
// @Tags        auth
// @Produce     json
// @Success     200 {object} LogoutRes
// @Router      /auth/logout [post]
func (h *Handler) logout(c fiber.Ctx) error {
	if err := h.svc.Logout(LogoutParams{Token: c.Cookies(RefreshCookieName)}); err != nil {
		return httperr.Internal(c, "Failed to logout")
	}
	h.clearRefreshCookie(c)
	return c.JSON(LogoutRes{OK: true})
}

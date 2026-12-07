package auth

import "construct/backend/internal/domain"

type LoginRes struct {
	ID        string          `json:"id"`
	Email     string          `json:"email"`
	Name      string          `json:"name"`
	Role      domain.UserRole `json:"role"`
	Token     string          `json:"access_token"`
	ExpiresIn int             `json:"expires_in"`
}

type RefreshRes struct {
	Token     string `json:"access_token"`
	ExpiresIn int    `json:"expires_in"`
}

type LogoutRes struct {
	OK bool `json:"ok"`
}

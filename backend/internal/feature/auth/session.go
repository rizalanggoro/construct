package auth

import "construct/backend/internal/domain"

// SessionPayload is the decoded access-token payload stored in Fiber locals by
// AuthMiddleware.
type SessionPayload struct {
	UserID    uint            `json:"sub"`
	Email     string          `json:"email"`
	Name      string          `json:"name"`
	Role      domain.UserRole `json:"role"`
	ExpiresAt int64           `json:"exp"`
}

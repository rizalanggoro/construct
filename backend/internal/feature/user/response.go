package user

import "construct/backend/internal/domain"

// ListUsersRes is the response of GET /users.
type ListUsersRes struct {
	Data []domain.User `json:"data"`
}

// CreateUserRes is the response of POST /users.
type CreateUserRes struct {
	Data domain.User `json:"data"`
}

// UpdateUserRes is the response of PUT /users/:id.
type UpdateUserRes struct {
	Data domain.User `json:"data"`
}

// DeleteUserRes is the response of DELETE /users/:id.
type DeleteUserRes struct {
	Message string `json:"message"`
}

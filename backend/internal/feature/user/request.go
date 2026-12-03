package user

// CreateUserReq is the body of POST /users.
type CreateUserReq struct {
	Email       string `json:"email"`
	Name        string `json:"name"`
	Password    string `json:"password"`
	Role        string `json:"role"`
	WorkspaceID *uint  `json:"workspace_id,omitempty"`
}

// UpdateUserReq is the body of PUT /users/:id.
// Nil fields are left unchanged.
type UpdateUserReq struct {
	Name        *string `json:"name,omitempty"`
	Email       *string `json:"email,omitempty"`
	Password    *string `json:"password,omitempty"`
	Role        string  `json:"role"`
	WorkspaceID *uint   `json:"workspace_id,omitempty"`
}

package workspace

// CreateWorkspaceReq is the body of POST /workspaces.
type CreateWorkspaceReq struct {
	Name string `json:"name"`
}

// UpdateWorkspaceReq is the body of PUT /workspaces/:id.
type UpdateWorkspaceReq struct {
	Name string `json:"name"`
}

// AddMemberReq is the body of POST /workspaces/:id/members.
type AddMemberReq struct {
	Email    string `json:"email"`
	Name     string `json:"name"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

// UpdateMemberRoleReq is the body of PUT /workspaces/:id/members/:userID.
// Nil fields are left unchanged.
type UpdateMemberRoleReq struct {
	Name     *string `json:"name,omitempty"`
	Email    *string `json:"email,omitempty"`
	Password *string `json:"password,omitempty"`
	Role     string  `json:"role"`
}

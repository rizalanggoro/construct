package workspace

import (
	"time"

	"construct/backend/internal/domain"
)

// WorkspaceItem is a workspace plus the caller's role in it.
type WorkspaceItem struct {
	domain.Workspace
	Role domain.UserRole `json:"role"`
}

// ListWorkspacesRes is the response of GET /workspaces.
type ListWorkspacesRes struct {
	Data []WorkspaceItem `json:"data"`
}

// CreateWorkspaceRes is the response of POST /workspaces.
type CreateWorkspaceRes struct {
	Data domain.Workspace `json:"data"`
}

// MemberItem is a user shown in the workspace member list.
type MemberItem struct {
	ID          uint            `json:"id"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
	WorkspaceID uint            `json:"workspace_id"`
	UserID      uint            `json:"user_id"`
	UserName    string          `json:"user_name,omitempty"`
	UserEmail   string          `json:"user_email,omitempty"`
	Role        domain.UserRole `json:"role"`
}

// UpdateWorkspaceRes is the response of PUT /workspaces/:id.
type UpdateWorkspaceRes struct {
	Data domain.Workspace `json:"data"`
}

// DeleteWorkspaceRes is the response of DELETE /workspaces/:id.
type DeleteWorkspaceRes struct {
	Message string `json:"message"`
}

// ListMembersRes is the response of GET /workspaces/:id/members.
type ListMembersRes struct {
	Data []MemberItem `json:"data"`
}

// AddMemberRes is the response of POST /workspaces/:id/members.
type AddMemberRes struct {
	Data MemberItem `json:"data"`
}

// UpdateMemberRoleRes is the response of PUT /workspaces/:id/members/:userID.
type UpdateMemberRoleRes struct {
	Data MemberItem `json:"data"`
}

// DeleteMemberRes is the response of DELETE /workspaces/:id/members/:userID.
type DeleteMemberRes struct {
	Message string `json:"message"`
}

package domain

import "time"

type UserRole string

const (
	// RoleAdmin is the global admin: no workspace, bypasses all workspace
	// checks, and may create workspaces/users and assign users to workspaces.
	RoleAdmin UserRole = "admin"
	// RoleManager is the workspace manager: may manage users in its own workspace
	// and assign the manager/member role there.
	RoleManager UserRole = "manager"
	// RoleMember is the default role for workspace users.
	RoleMember UserRole = "member"
)

type User struct {
	ID           uint      `json:"id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	Email        string    `json:"email"`
	Name         string    `json:"name"`
	PasswordHash string    `json:"-"`
	Role         UserRole  `json:"role"`
	// WorkspaceID is nil for global admins; every other user has one workspace.
	WorkspaceID *uint `json:"workspace_id,omitempty"`
	// Workspace is populated by list queries that request it.
	Workspace *Workspace `json:"workspace,omitempty"`
}

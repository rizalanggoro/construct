package domain

import "time"

type UserRole string

const (
	// RoleSuperAdmin is the global admin: no workspace, bypasses all workspace
	// checks, and may create workspaces/users and assign users to workspaces.
	RoleSuperAdmin UserRole = "admin"
	// RoleAdmin is the workspace manager: may manage users in its own workspace
	// and assign the manager/member role there.
	RoleAdmin UserRole = "manager"
	// RoleMember is the default role for workspace users.
	RoleMember UserRole = "member"

	// Deprecated alias kept for older seed data.
	RoleUser UserRole = RoleMember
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

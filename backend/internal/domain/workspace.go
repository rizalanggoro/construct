package domain

import "time"

// Workspace is a tenant boundary. Business data and membership belong to a
// workspace; a user may be a member of several workspaces.
type Workspace struct {
	ID        uint      `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Name      string    `json:"name"`
}

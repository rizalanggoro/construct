package domain

import "time"

type ProjectSectionRecord struct {
	ID          uint      `json:"id"`
	WorkspaceID uint      `json:"workspace_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
}

package domain

import "time"

type RabItem struct {
	ID          uint      `json:"id"`
	WorkspaceID uint      `json:"workspace_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	ProjectID   uint      `json:"project_id"`
	Group       string    `json:"group"`
	VolumeID    *uint     `json:"volume_id,omitempty"`
	WorkItem    string    `json:"work_item"`
	Unit        string    `json:"unit"`
	Volume      float64   `json:"volume"`
	UnitPrice   int64     `json:"unit_price"`
	TotalCost   int64     `json:"total_cost"`
}

package domain

import "time"

type Volume struct {
	ID            uint       `json:"id"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	ProjectID     uint       `json:"project_id"`
	Group         string     `json:"group"`
	AhspID        *uint      `json:"ahsp_id,omitempty"`
	WorkItem      string     `json:"work_item"`
	Unit          string     `json:"unit"`
	PlannedVolume float64    `json:"planned_volume"`
	Date          *time.Time `json:"date"`
	Length        *float64   `json:"length"`
	Width         *float64   `json:"width"`
	Height        *float64   `json:"height"`
	Quantity      float64    `json:"quantity"`
	UnitWeight    float64    `json:"unit_weight"`
	TotalQuantity float64    `json:"total_quantity"`
	Formula       string     `json:"formula"`
	Description   string     `json:"description"`
}

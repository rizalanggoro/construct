package model

import (
	"gorm.io/gorm"

	"construct/backend/internal/domain"
)

type RabItem struct {
	gorm.Model
	WorkspaceID uint    `gorm:"not null;index"`
	ProjectID   uint    `gorm:"not null;index"`
	Group       string  `gorm:"column:item_group;not null;default:''"`
	VolumeID    *uint   `gorm:"index"`
	WorkItem    string  `gorm:"not null"`
	Unit        string  `gorm:"not null"`
	Volume      float64 `gorm:"type:numeric(14,4);not null;default:0"`
	UnitPrice   int64   `gorm:"not null;default:0"`
	TotalCost   int64   `gorm:"not null;default:0"`
}

func (RabItem) TableName() string {
	return "rab_items"
}

func (r *RabItem) ToDomain() *domain.RabItem {
	if r == nil {
		return nil
	}
	return &domain.RabItem{
		ID:          r.ID,
		WorkspaceID: r.WorkspaceID,
		CreatedAt:   r.CreatedAt,
		UpdatedAt:   r.UpdatedAt,
		ProjectID:   r.ProjectID,
		Group:       r.Group,
		VolumeID:    r.VolumeID,
		WorkItem:    r.WorkItem,
		Unit:        r.Unit,
		Volume:      r.Volume,
		UnitPrice:   r.UnitPrice,
		TotalCost:   r.TotalCost,
	}
}

func FromRabItemDomain(d *domain.RabItem) *RabItem {
	if d == nil {
		return nil
	}
	r := &RabItem{
		WorkspaceID: d.WorkspaceID,
		ProjectID:   d.ProjectID,
		Group:       d.Group,
		VolumeID:    d.VolumeID,
		WorkItem:    d.WorkItem,
		Unit:        d.Unit,
		Volume:      d.Volume,
		UnitPrice:   d.UnitPrice,
		TotalCost:   d.TotalCost,
	}
	r.ID = d.ID
	r.CreatedAt = d.CreatedAt
	r.UpdatedAt = d.UpdatedAt
	return r
}

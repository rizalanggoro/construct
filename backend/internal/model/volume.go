package model

import (
	"time"

	"gorm.io/gorm"

	"musashi/backend/internal/domain"
)

type Volume struct {
	gorm.Model
	ProjectID     uint       `gorm:"not null;index"`
	Group         string     `gorm:"column:item_group;not null;default:''"`
	AhspID        *uint      `gorm:"index"`
	WorkItem      string     `gorm:"not null;default:''"`
	Unit          string     `gorm:"not null;default:''"`
	PlannedVolume float64    `gorm:"type:numeric(14,4);not null;default:0"`
	Date          *time.Time `gorm:"type:date"`
	Length        *float64   `gorm:"type:numeric(14,4)"`
	Width         *float64   `gorm:"type:numeric(14,4)"`
	Height        *float64   `gorm:"type:numeric(14,4)"`
	Quantity      float64    `gorm:"type:numeric(14,4);not null;default:0"`
	UnitWeight    float64    `gorm:"type:numeric(14,4);not null;default:1"`
	TotalQuantity float64    `gorm:"type:numeric(14,4);not null;default:0"`
	Formula       string     `gorm:"not null;default:''"`
	Description   string     `gorm:"not null;default:''"`
}

func (Volume) TableName() string {
	return "volumes"
}

func (v *Volume) ToDomain() *domain.Volume {
	if v == nil {
		return nil
	}
	return &domain.Volume{
		ID:            v.ID,
		CreatedAt:     v.CreatedAt,
		UpdatedAt:     v.UpdatedAt,
		ProjectID:     v.ProjectID,
		Group:         v.Group,
		AhspID:        v.AhspID,
		WorkItem:      v.WorkItem,
		Unit:          v.Unit,
		PlannedVolume: v.PlannedVolume,
		Date:          v.Date,
		Length:        v.Length,
		Width:         v.Width,
		Height:        v.Height,
		Quantity:      v.Quantity,
		UnitWeight:    v.UnitWeight,
		TotalQuantity: v.TotalQuantity,
		Formula:       v.Formula,
		Description:   v.Description,
	}
}

func FromVolumeDomain(d *domain.Volume) *Volume {
	if d == nil {
		return nil
	}
	v := &Volume{
		ProjectID:     d.ProjectID,
		Group:         d.Group,
		AhspID:        d.AhspID,
		WorkItem:      d.WorkItem,
		Unit:          d.Unit,
		PlannedVolume: d.PlannedVolume,
		Date:          d.Date,
		Length:        d.Length,
		Width:         d.Width,
		Height:        d.Height,
		Quantity:      d.Quantity,
		UnitWeight:    d.UnitWeight,
		TotalQuantity: d.TotalQuantity,
		Formula:       d.Formula,
		Description:   d.Description,
	}
	v.ID = d.ID
	v.CreatedAt = d.CreatedAt
	v.UpdatedAt = d.UpdatedAt
	return v
}

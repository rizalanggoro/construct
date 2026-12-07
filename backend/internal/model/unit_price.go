package model

import (
	"gorm.io/gorm"

	"construct/backend/internal/domain"
)

type UnitPrice struct {
	gorm.Model
	WorkspaceID uint                     `gorm:"not null;index"`
	Code        string                   `gorm:"index;not null"`
	Category    domain.UnitPriceCategory `gorm:"type:text;not null;index"`
	WorkItem    string                   `gorm:"not null"`
	Unit        string                   `gorm:"not null"`
	UnitPrice   int64                    `gorm:"not null;default:0"`
	Note        string                   `gorm:"not null;default:''"`
}

func (UnitPrice) TableName() string {
	return "unit_prices"
}

func (u *UnitPrice) ToDomain() *domain.UnitPrice {
	if u == nil {
		return nil
	}
	return &domain.UnitPrice{
		ID:          u.ID,
		WorkspaceID: u.WorkspaceID,
		CreatedAt:   u.CreatedAt,
		UpdatedAt:   u.UpdatedAt,
		Code:        u.Code,
		Category:    u.Category,
		WorkItem:    u.WorkItem,
		Unit:        u.Unit,
		UnitPrice:   u.UnitPrice,
		Note:        u.Note,
	}
}

func FromUnitPriceDomain(d *domain.UnitPrice) *UnitPrice {
	if d == nil {
		return nil
	}
	u := &UnitPrice{
		WorkspaceID: d.WorkspaceID,
		Code:        d.Code,
		Category:    d.Category,
		WorkItem:    d.WorkItem,
		Unit:        d.Unit,
		UnitPrice:   d.UnitPrice,
		Note:        d.Note,
	}
	u.ID = d.ID
	u.CreatedAt = d.CreatedAt
	u.UpdatedAt = d.UpdatedAt
	return u
}

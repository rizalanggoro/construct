package model

import (
	"gorm.io/gorm"

	"construct/backend/internal/domain"
)

type UnitPriceCategory struct {
	gorm.Model
	WorkspaceID uint   `gorm:"not null;index"`
	Code        string `gorm:"index;not null"`
	Name        string `gorm:"not null;default:''"`
	CodePrefix  string `gorm:"not null;default:'UP'"`
}

func (UnitPriceCategory) TableName() string {
	return "unit_price_categories"
}

func (c *UnitPriceCategory) ToDomain() *domain.UnitPriceCategoryRecord {
	if c == nil {
		return nil
	}
	return &domain.UnitPriceCategoryRecord{
		ID:          c.ID,
		WorkspaceID: c.WorkspaceID,
		CreatedAt:   c.CreatedAt,
		UpdatedAt:   c.UpdatedAt,
		Code:        c.Code,
		Name:        c.Name,
		CodePrefix:  c.CodePrefix,
	}
}

func FromUnitPriceCategoryDomain(d *domain.UnitPriceCategoryRecord) *UnitPriceCategory {
	if d == nil {
		return nil
	}
	c := &UnitPriceCategory{
		WorkspaceID: d.WorkspaceID,
		Code:        d.Code,
		Name:        d.Name,
		CodePrefix:  d.CodePrefix,
	}
	c.ID = d.ID
	c.CreatedAt = d.CreatedAt
	c.UpdatedAt = d.UpdatedAt
	return c
}

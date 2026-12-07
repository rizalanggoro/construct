package model

import (
	"gorm.io/gorm"

	"construct/backend/internal/domain"
)

type Group struct {
	gorm.Model
	WorkspaceID uint   `gorm:"not null;index"`
	Code        string `gorm:"index;not null"`
	Name        string `gorm:"not null;default:''"`
}

func (Group) TableName() string {
	return "groups"
}

func (g *Group) ToDomain() *domain.Group {
	if g == nil {
		return nil
	}
	return &domain.Group{
		ID:          g.ID,
		WorkspaceID: g.WorkspaceID,
		CreatedAt:   g.CreatedAt,
		UpdatedAt:   g.UpdatedAt,
		Code:        g.Code,
		Name:        g.Name,
	}
}

func FromGroupDomain(d *domain.Group) *Group {
	g := &Group{
		WorkspaceID: d.WorkspaceID,
		Code:        d.Code,
		Name:        d.Name,
	}
	g.ID = d.ID
	g.CreatedAt = d.CreatedAt
	g.UpdatedAt = d.UpdatedAt
	return g
}

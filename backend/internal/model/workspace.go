package model

import (
	"gorm.io/gorm"

	"construct/backend/internal/domain"
)

type Workspace struct {
	gorm.Model
	Name string `gorm:"not null"`
}

func (Workspace) TableName() string {
	return "workspaces"
}

func (w *Workspace) ToDomain() *domain.Workspace {
	if w == nil {
		return nil
	}
	return &domain.Workspace{
		ID:        w.ID,
		CreatedAt: w.CreatedAt,
		UpdatedAt: w.UpdatedAt,
		Name:      w.Name,
	}
}

func FromWorkspaceDomain(d *domain.Workspace) *Workspace {
	if d == nil {
		return nil
	}
	w := &Workspace{Name: d.Name}
	w.ID = d.ID
	w.CreatedAt = d.CreatedAt
	w.UpdatedAt = d.UpdatedAt
	return w
}

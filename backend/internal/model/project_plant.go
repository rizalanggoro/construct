package model

import (
	"gorm.io/gorm"

	"construct/backend/internal/domain"
)

type ProjectPlant struct {
	gorm.Model
	WorkspaceID uint   `gorm:"not null;index"`
	Code        string `gorm:"index;not null"`
	Name        string `gorm:"not null;default:''"`
}

func (ProjectPlant) TableName() string {
	return "project_plants"
}

func (p *ProjectPlant) ToDomain() *domain.ProjectPlantRecord {
	if p == nil {
		return nil
	}
	return &domain.ProjectPlantRecord{
		ID:          p.ID,
		WorkspaceID: p.WorkspaceID,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
		Code:        p.Code,
		Name:        p.Name,
	}
}

func FromProjectPlantDomain(d *domain.ProjectPlantRecord) *ProjectPlant {
	p := &ProjectPlant{
		WorkspaceID: d.WorkspaceID,
		Code:        d.Code,
		Name:        d.Name,
	}
	p.ID = d.ID
	p.CreatedAt = d.CreatedAt
	p.UpdatedAt = d.UpdatedAt
	return p
}

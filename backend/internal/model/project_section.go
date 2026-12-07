package model

import (
	"gorm.io/gorm"

	"construct/backend/internal/domain"
)

type ProjectSection struct {
	gorm.Model
	WorkspaceID uint   `gorm:"not null;index"`
	Code        string `gorm:"index;not null"`
	Name        string `gorm:"not null;default:''"`
}

func (ProjectSection) TableName() string {
	return "project_sections"
}

func (s *ProjectSection) ToDomain() *domain.ProjectSectionRecord {
	if s == nil {
		return nil
	}
	return &domain.ProjectSectionRecord{
		ID:          s.ID,
		WorkspaceID: s.WorkspaceID,
		CreatedAt:   s.CreatedAt,
		UpdatedAt:   s.UpdatedAt,
		Code:        s.Code,
		Name:        s.Name,
	}
}

func FromProjectSectionDomain(d *domain.ProjectSectionRecord) *ProjectSection {
	s := &ProjectSection{
		WorkspaceID: d.WorkspaceID,
		Code:        d.Code,
		Name:        d.Name,
	}
	s.ID = d.ID
	s.CreatedAt = d.CreatedAt
	s.UpdatedAt = d.UpdatedAt
	return s
}

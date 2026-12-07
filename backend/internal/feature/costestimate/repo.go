package costestimate

import (
	"gorm.io/gorm"

	"construct/backend/internal/domain"
	"construct/backend/internal/model"
)

type Repository interface {
	GetProject(db *gorm.DB, projectID uint) (*domain.Project, error)
	GetTotalRab(db *gorm.DB, projectID uint) (int64, error)
}

type repository struct{}

func NewRepository() Repository {
	return &repository{}
}

func (r *repository) GetProject(db *gorm.DB, projectID uint) (*domain.Project, error) {
	var m model.Project
	if err := db.Where("id = ? AND deleted_at IS NULL", projectID).First(&m).Error; err != nil {
		return nil, err
	}
	return m.ToDomain(), nil
}

func (r *repository) GetTotalRab(db *gorm.DB, projectID uint) (int64, error) {
	var totalRab int64
	err := db.Model(&model.RabItem{}).Where("project_id = ?", projectID).Select("COALESCE(SUM(total_cost), 0)").Scan(&totalRab).Error
	return totalRab, err
}

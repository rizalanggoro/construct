package boq

import (
	"strings"

	"gorm.io/gorm"

	"musashi/backend/internal/domain"
	"musashi/backend/internal/model"
)

type ProjectCounts struct {
	BoqCount int64
	VolCount int64
	RabCount int64
}

// Repository groups the read-only BOQ summary queries. Its implementation is
// stateless so callers pass the db handle that carries their transaction.
type Repository interface {
	ListProjects(db *gorm.DB, q string) ([]domain.Project, error)
	GetProjectCounts(db *gorm.DB, projectID uint) (ProjectCounts, error)
	GetBoqItems(db *gorm.DB, projectID uint) ([]domain.BoqItem, error)
}

type repository struct{}

func NewRepository() Repository {
	return &repository{}
}

func (r *repository) ListProjects(db *gorm.DB, q string) ([]domain.Project, error) {
	query := db.Model(&model.Project{}).Where("deleted_at IS NULL")
	if q != "" {
		like := "%" + strings.ToLower(q) + "%"
		query = query.Where("lower(name) LIKE ? OR lower(section) LIKE ? OR lower(plant) LIKE ?", like, like, like)
	}

	var models []model.Project
	if err := query.Order("created_at DESC").Find(&models).Error; err != nil {
		return nil, err
	}
	projects := make([]domain.Project, len(models))
	for i := range models {
		projects[i] = *models[i].ToDomain()
	}
	return projects, nil
}

func (r *repository) GetProjectCounts(db *gorm.DB, projectID uint) (ProjectCounts, error) {
	var counts ProjectCounts

	if err := db.Model(&model.BoqItem{}).Where("project_id = ?", projectID).Count(&counts.BoqCount).Error; err != nil {
		return counts, err
	}

	if err := db.Table("volumes").
		Joins("JOIN boq_items ON boq_items.id = volumes.boq_item_id").
		Where("boq_items.project_id = ?", projectID).
		Count(&counts.VolCount).Error; err != nil {
		return counts, err
	}

	if err := db.Model(&model.RabItem{}).Where("project_id = ?", projectID).Count(&counts.RabCount).Error; err != nil {
		return counts, err
	}

	return counts, nil
}

func (r *repository) GetBoqItems(db *gorm.DB, projectID uint) ([]domain.BoqItem, error) {
	return NewItemRepository().List(db, ListOptions{ProjectID: projectID})
}

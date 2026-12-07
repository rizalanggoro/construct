package rab

import (
	"errors"
	"strings"

	"gorm.io/gorm"

	"construct/backend/internal/crud"
	"construct/backend/internal/domain"
	"construct/backend/internal/model"
)

// Repository is the shared CRUD contract specialised for RAB items.
type Repository = crud.Repository[domain.RabItem, FindOptions, ListOptions]

type repository struct{}

func NewRepository() Repository {
	return &repository{}
}

type FindOptions struct {
	WorkspaceID uint
	ID          *uint
}

var ErrFindRequiresID = errors.New("provide id")

func (r *repository) Find(db *gorm.DB, opts FindOptions) (*domain.RabItem, error) {
	if opts.ID == nil {
		return nil, ErrFindRequiresID
	}
	var m model.RabItem
	if err := db.Model(&model.RabItem{}).
		Where("id = ? AND workspace_id = ? AND deleted_at IS NULL", *opts.ID, opts.WorkspaceID).
		First(&m).Error; err != nil {
		return nil, err
	}
	return m.ToDomain(), nil
}

type ListOptions struct {
	WorkspaceID uint
	ProjectID   uint
	Keyword     string
}

func (r *repository) List(db *gorm.DB, opts ListOptions) ([]domain.RabItem, error) {
	query := db.Model(&model.RabItem{}).
		Where("workspace_id = ? AND project_id = ? AND deleted_at IS NULL", opts.WorkspaceID, opts.ProjectID)
	if opts.Keyword != "" {
		like := "%" + strings.ToLower(opts.Keyword) + "%"
		query = query.Where("lower(work_item) LIKE ?", like)
	}

	var models []model.RabItem
	if err := query.Order("created_at ASC").Find(&models).Error; err != nil {
		return nil, err
	}
	items := make([]domain.RabItem, len(models))
	for i := range models {
		items[i] = *models[i].ToDomain()
	}
	return items, nil
}

func (r *repository) Create(db *gorm.DB, item *domain.RabItem) error {
	m := model.FromRabItemDomain(item)
	if err := db.Create(m).Error; err != nil {
		return err
	}
	*item = *m.ToDomain()
	return nil
}

func (r *repository) Update(db *gorm.DB, item *domain.RabItem) error {
	m := model.FromRabItemDomain(item)
	if err := db.Save(m).Error; err != nil {
		return err
	}
	*item = *m.ToDomain()
	return nil
}

func (r *repository) Delete(db *gorm.DB, id uint, workspaceID uint) (bool, error) {
	res := db.Where("id = ? AND workspace_id = ? AND deleted_at IS NULL", id, workspaceID).
		Delete(&model.RabItem{})
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

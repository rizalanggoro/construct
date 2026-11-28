package rab

import (
	"errors"
	"strings"

	"gorm.io/gorm"

	"musashi/backend/internal/crud"
	"musashi/backend/internal/domain"
	"musashi/backend/internal/model"
)

// Repository is the shared CRUD contract specialised for RAB items.
type Repository = crud.Repository[domain.RabItem, FindOptions, ListOptions]

type repository struct{}

func NewRepository() Repository {
	return &repository{}
}

// FindOptions selects one RAB item by ID.
type FindOptions struct {
	ID *uint
}

var ErrFindRequiresID = errors.New("provide id")

func (r *repository) Find(db *gorm.DB, opts FindOptions) (*domain.RabItem, error) {
	if opts.ID == nil {
		return nil, ErrFindRequiresID
	}

	var m model.RabItem
	if err := db.First(&m, *opts.ID).Error; err != nil {
		return nil, err
	}
	return m.ToDomain(), nil
}

// ListOptions is the RAB-specific list query.
type ListOptions struct {
	ProjectID uint
	Keyword   string
}

func (r *repository) List(db *gorm.DB, opts ListOptions) ([]domain.RabItem, error) {
	query := db.Model(&model.RabItem{}).Where("project_id = ?", opts.ProjectID)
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

func (r *repository) Delete(db *gorm.DB, id uint) (bool, error) {
	res := db.Delete(&model.RabItem{}, id)
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

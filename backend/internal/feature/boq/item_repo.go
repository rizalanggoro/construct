package boq

import (
	"errors"

	"gorm.io/gorm"

	"musashi/backend/internal/crud"
	"musashi/backend/internal/domain"
	"musashi/backend/internal/model"
)

// ItemRepository owns BOQ item persistence through the shared CRUD contract.
// It is stateless so callers can pass the db handle that carries their
// transaction.
type ItemRepository interface {
	crud.Repository[domain.BoqItem, FindOptions, ListOptions]
}

type itemRepository struct{}

func NewItemRepository() ItemRepository {
	return &itemRepository{}
}

// FindOptions selects one BOQ item by ID, optionally scoped to a project.
type FindOptions struct {
	ID        *uint
	ProjectID *uint
}

var ErrFindRequiresID = errors.New("provide id")

func (r *itemRepository) Find(db *gorm.DB, opts FindOptions) (*domain.BoqItem, error) {
	if opts.ID == nil {
		return nil, ErrFindRequiresID
	}

	query := db.Model(&model.BoqItem{})
	if opts.ProjectID != nil {
		query = query.Where("project_id = ?", *opts.ProjectID)
	}

	var m model.BoqItem
	if err := query.First(&m, *opts.ID).Error; err != nil {
		return nil, err
	}
	return m.ToDomain(), nil
}

// ListOptions filters BOQ items by project and/or a set of IDs.
type ListOptions struct {
	ProjectID uint
	IDs       []uint
}

func (r *itemRepository) List(db *gorm.DB, opts ListOptions) ([]domain.BoqItem, error) {
	query := db.Model(&model.BoqItem{})
	if opts.ProjectID != 0 {
		query = query.Where("project_id = ?", opts.ProjectID)
	}
	if len(opts.IDs) > 0 {
		query = query.Where("id IN ?", opts.IDs)
	}

	var models []model.BoqItem
	if err := query.Order("created_at ASC").Find(&models).Error; err != nil {
		return nil, err
	}

	items := make([]domain.BoqItem, len(models))
	for i := range models {
		items[i] = *models[i].ToDomain()
	}
	return items, nil
}

func (r *itemRepository) Create(db *gorm.DB, b *domain.BoqItem) error {
	m := model.FromBoqItemDomain(b)
	if err := db.Create(m).Error; err != nil {
		return err
	}
	*b = *m.ToDomain()
	return nil
}

func (r *itemRepository) Update(db *gorm.DB, b *domain.BoqItem) error {
	m := model.FromBoqItemDomain(b)
	if err := db.Save(m).Error; err != nil {
		return err
	}
	*b = *m.ToDomain()
	return nil
}

func (r *itemRepository) Delete(db *gorm.DB, id uint) (bool, error) {
	res := db.Delete(&model.BoqItem{}, id)
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

package volume

import (
	"errors"
	"strings"

	"gorm.io/gorm"

	"musashi/backend/internal/crud"
	"musashi/backend/internal/domain"
	"musashi/backend/internal/model"
)

// Repository combines the shared CRUD contract with volume-specific queries.
type Repository interface {
	crud.Repository[domain.Volume, FindOptions, ListOptions]

	FindBoqItemByID(db *gorm.DB, id uint) (*domain.BoqItem, error)
	FindBoqItemInProject(db *gorm.DB, id, projectID uint) (*domain.BoqItem, error)
	FindBoqItemsByIDs(db *gorm.DB, ids []uint) ([]domain.BoqItem, error)
	CreateBoqItem(db *gorm.DB, b *domain.BoqItem) error
	UpdateBoqItemGroup(db *gorm.DB, id uint, group string) error
}

type repository struct{}

func NewRepository() Repository {
	return &repository{}
}

// FindOptions selects one volume by ID.
type FindOptions struct {
	ID *uint
}

var ErrFindRequiresID = errors.New("provide id")

func (r *repository) Find(db *gorm.DB, opts FindOptions) (*domain.Volume, error) {
	if opts.ID == nil {
		return nil, ErrFindRequiresID
	}

	var m model.Volume
	if err := db.First(&m, *opts.ID).Error; err != nil {
		return nil, err
	}
	return m.ToDomain(), nil
}

// ListOptions is the volume-specific list query.
type ListOptions struct {
	ProjectID uint
	Keyword   string
}

// List returns a project's volumes in BOQ order. The join is only used to
// scope and order rows; related BOQ items are fetched in a second query.
func (r *repository) List(db *gorm.DB, opts ListOptions) ([]domain.Volume, error) {
	var models []model.Volume
	query := db.Model(&model.Volume{}).
		Select("volumes.*").
		Joins("JOIN boq_items ON boq_items.id = volumes.boq_item_id AND boq_items.deleted_at IS NULL").
		Where("boq_items.project_id = ?", opts.ProjectID)

	if opts.Keyword != "" {
		like := "%" + strings.ToLower(opts.Keyword) + "%"
		query = query.Where("lower(boq_items.work_item) LIKE ? OR lower(volumes.description) LIKE ?", like, like)
	}

	if err := query.Order("boq_items.created_at ASC, volumes.created_at ASC").Find(&models).Error; err != nil {
		return nil, err
	}

	items := make([]domain.Volume, len(models))
	for i := range models {
		items[i] = *models[i].ToDomain()
	}
	return items, nil
}

func (r *repository) Create(db *gorm.DB, v *domain.Volume) error {
	m := model.FromVolumeDomain(v)
	if err := db.Create(m).Error; err != nil {
		return err
	}
	*v = *m.ToDomain()
	return nil
}

func (r *repository) Update(db *gorm.DB, v *domain.Volume) error {
	m := model.FromVolumeDomain(v)
	if err := db.Save(m).Error; err != nil {
		return err
	}
	*v = *m.ToDomain()
	return nil
}

func (r *repository) Delete(db *gorm.DB, id uint) (bool, error) {
	res := db.Delete(&model.Volume{}, id)
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

func (r *repository) FindBoqItemByID(db *gorm.DB, id uint) (*domain.BoqItem, error) {
	var m model.BoqItem
	if err := db.First(&m, id).Error; err != nil {
		return nil, err
	}
	return m.ToDomain(), nil
}

func (r *repository) FindBoqItemInProject(db *gorm.DB, id, projectID uint) (*domain.BoqItem, error) {
	var m model.BoqItem
	if err := db.Where("id = ? AND project_id = ?", id, projectID).First(&m).Error; err != nil {
		return nil, err
	}
	return m.ToDomain(), nil
}

func (r *repository) FindBoqItemsByIDs(db *gorm.DB, ids []uint) ([]domain.BoqItem, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	var models []model.BoqItem
	if err := db.Where("id IN ?", ids).Find(&models).Error; err != nil {
		return nil, err
	}

	items := make([]domain.BoqItem, len(models))
	for i := range models {
		items[i] = *models[i].ToDomain()
	}
	return items, nil
}

func (r *repository) CreateBoqItem(db *gorm.DB, b *domain.BoqItem) error {
	m := model.FromBoqItemDomain(b)
	if err := db.Create(m).Error; err != nil {
		return err
	}
	*b = *m.ToDomain()
	return nil
}

func (r *repository) UpdateBoqItemGroup(db *gorm.DB, id uint, group string) error {
	return db.Model(&model.BoqItem{}).Where("id = ?", id).Update("item_group", group).Error
}

package group

import (
	"errors"
	"strings"

	"gorm.io/gorm"

	"musashi/backend/internal/crud"
	"musashi/backend/internal/domain"
	"musashi/backend/internal/model"
)

// Repository combines the shared CRUD contract with group-specific queries.
type Repository interface {
	crud.Repository[domain.Group, FindOptions, ListOptions]

	RenameCode(db *gorm.DB, oldCode, newCode string) error
	CountReferences(db *gorm.DB, code string) (int64, error)
}

type repository struct{}

func NewRepository() Repository {
	return &repository{}
}

// FindOptions selects one group by ID or by code. ExcludeID skips a row when
// matching by code, used to detect duplicates during an update.
type FindOptions struct {
	ID        *uint
	Code      *string
	ExcludeID *uint
}

var (
	ErrFindRequiresIDOrCode = errors.New("provide id or code")
	ErrFindAmbiguous        = errors.New("provide only one of id or code")
)

func (r *repository) Find(db *gorm.DB, opts FindOptions) (*domain.Group, error) {
	if opts.ID == nil && opts.Code == nil {
		return nil, ErrFindRequiresIDOrCode
	}
	if opts.ID != nil && opts.Code != nil {
		return nil, ErrFindAmbiguous
	}

	var m model.Group
	if opts.ID != nil {
		if err := db.First(&m, *opts.ID).Error; err != nil {
			return nil, err
		}
		return m.ToDomain(), nil
	}

	query := db.Where("lower(code) = lower(?)", *opts.Code)
	if opts.ExcludeID != nil {
		query = query.Where("id <> ?", *opts.ExcludeID)
	}
	if err := query.First(&m).Error; err != nil {
		return nil, err
	}
	return m.ToDomain(), nil
}

// ListOptions is the group-specific list query.
type ListOptions struct {
	Keyword string
}

func (r *repository) List(db *gorm.DB, opts ListOptions) ([]domain.Group, error) {
	var models []model.Group
	query := db.Order("code ASC")
	if opts.Keyword != "" {
		query = query.Where("lower(code) LIKE ? OR lower(name) LIKE ?", "%"+strings.ToLower(opts.Keyword)+"%", "%"+strings.ToLower(opts.Keyword)+"%")
	}
	if err := query.Find(&models).Error; err != nil {
		return nil, err
	}
	items := make([]domain.Group, len(models))
	for i := range models {
		items[i] = *models[i].ToDomain()
	}
	return items, nil
}

func (r *repository) Create(db *gorm.DB, g *domain.Group) error {
	m := model.FromGroupDomain(g)
	if err := db.Create(m).Error; err != nil {
		return err
	}
	*g = *m.ToDomain()
	return nil
}

func (r *repository) Update(db *gorm.DB, g *domain.Group) error {
	m := model.FromGroupDomain(g)
	if err := db.Save(m).Error; err != nil {
		return err
	}
	*g = *m.ToDomain()
	return nil
}

func (r *repository) RenameCode(db *gorm.DB, oldCode, newCode string) error {
	if err := db.Table("volumes").Where("lower(item_group) = lower(?)", oldCode).Update("item_group", newCode).Error; err != nil {
		return err
	}
	return db.Table("rab_items").Where("lower(item_group) = lower(?)", oldCode).Update("item_group", newCode).Error
}

func (r *repository) CountReferences(db *gorm.DB, code string) (int64, error) {
	var volumeCount, rabCount int64
	if err := db.Table("volumes").Where("lower(item_group) = lower(?)", code).Where("deleted_at IS NULL").Count(&volumeCount).Error; err != nil {
		return 0, err
	}
	if err := db.Table("rab_items").Where("lower(item_group) = lower(?)", code).Where("deleted_at IS NULL").Count(&rabCount).Error; err != nil {
		return 0, err
	}
	return volumeCount + rabCount, nil
}

func (r *repository) Delete(db *gorm.DB, id uint) (bool, error) {
	res := db.Delete(&model.Group{}, id)
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

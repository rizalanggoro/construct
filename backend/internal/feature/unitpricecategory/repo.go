package unitpricecategory

import (
	"errors"
	"strings"

	"gorm.io/gorm"

	"musashi/backend/internal/crud"
	"musashi/backend/internal/domain"
	"musashi/backend/internal/model"
)

// Repository combines the shared CRUD contract with category-specific queries.
type Repository interface {
	crud.Repository[domain.UnitPriceCategoryRecord, FindOptions, ListOptions]

	CountReferences(db *gorm.DB, code string) (int64, error)
}

type repository struct{}

func NewRepository() Repository {
	return &repository{}
}

// FindOptions selects one category by ID or by code. ExcludeID skips a row when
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

func (r *repository) Find(db *gorm.DB, opts FindOptions) (*domain.UnitPriceCategoryRecord, error) {
	if opts.ID == nil && opts.Code == nil {
		return nil, ErrFindRequiresIDOrCode
	}
	if opts.ID != nil && opts.Code != nil {
		return nil, ErrFindAmbiguous
	}

	var m model.UnitPriceCategory
	if opts.ID != nil {
		if err := db.First(&m, *opts.ID).Error; err != nil {
			return nil, err
		}
		return m.ToDomain(), nil
	}

	query := db.Where("lower(code) = lower(?)", strings.TrimSpace(*opts.Code))
	if opts.ExcludeID != nil {
		query = query.Where("id <> ?", *opts.ExcludeID)
	}
	if err := query.First(&m).Error; err != nil {
		return nil, err
	}
	return m.ToDomain(), nil
}

// ListOptions filters categories by keyword.
type ListOptions struct {
	Keyword string
}

func (r *repository) List(db *gorm.DB, opts ListOptions) ([]domain.UnitPriceCategoryRecord, error) {
	var models []model.UnitPriceCategory
	query := db.Model(&model.UnitPriceCategory{})
	if opts.Keyword != "" {
		like := "%" + strings.ToLower(opts.Keyword) + "%"
		query = query.Where("lower(code) LIKE ? OR lower(name) LIKE ?", like, like)
	}
	if err := query.Order("code ASC").Find(&models).Error; err != nil {
		return nil, err
	}
	items := make([]domain.UnitPriceCategoryRecord, len(models))
	for i := range models {
		items[i] = *models[i].ToDomain()
	}
	return items, nil
}

func (r *repository) Create(db *gorm.DB, c *domain.UnitPriceCategoryRecord) error {
	m := model.FromUnitPriceCategoryDomain(c)
	if err := db.Create(m).Error; err != nil {
		return err
	}
	*c = *m.ToDomain()
	return nil
}

func (r *repository) Update(db *gorm.DB, c *domain.UnitPriceCategoryRecord) error {
	m := model.FromUnitPriceCategoryDomain(c)
	if err := db.Save(m).Error; err != nil {
		return err
	}
	*c = *m.ToDomain()
	return nil
}

func (r *repository) CountReferences(db *gorm.DB, code string) (int64, error) {
	var count int64
	err := db.Model(&model.UnitPrice{}).
		Where("lower(category) = lower(?)", code).
		Where("deleted_at IS NULL").
		Count(&count).Error
	return count, err
}

func (r *repository) Delete(db *gorm.DB, id uint) (bool, error) {
	res := db.Delete(&model.UnitPriceCategory{}, id)
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

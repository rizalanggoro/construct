package unitpricecategory

import (
	"errors"
	"strings"

	"gorm.io/gorm"

	"construct/backend/internal/crud"
	"construct/backend/internal/domain"
	"construct/backend/internal/model"
)

// Repository combines the shared CRUD contract with category-specific queries.
type Repository interface {
	crud.Repository[domain.UnitPriceCategoryRecord, FindOptions, ListOptions]

	CountReferences(db *gorm.DB, workspaceID uint, code string) (int64, error)
}

type repository struct{}

func NewRepository() Repository {
	return &repository{}
}

type FindOptions struct {
	WorkspaceID uint
	ID          *uint
	Code        *string
	ExcludeID   *uint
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

	query := db.Model(&model.UnitPriceCategory{}).Where("workspace_id = ? AND deleted_at IS NULL", opts.WorkspaceID)
	if opts.ID != nil {
		query = query.Where("id = ?", *opts.ID)
	} else {
		query = query.Where("lower(code) = lower(?)", strings.TrimSpace(*opts.Code))
		if opts.ExcludeID != nil {
			query = query.Where("id <> ?", *opts.ExcludeID)
		}
	}
	var m model.UnitPriceCategory
	if err := query.First(&m).Error; err != nil {
		return nil, err
	}
	return m.ToDomain(), nil
}

type ListOptions struct {
	WorkspaceID uint
	Keyword     string
}

func (r *repository) List(db *gorm.DB, opts ListOptions) ([]domain.UnitPriceCategoryRecord, error) {
	var models []model.UnitPriceCategory
	query := db.Model(&model.UnitPriceCategory{}).Where("workspace_id = ? AND deleted_at IS NULL", opts.WorkspaceID)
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

func (r *repository) CountReferences(db *gorm.DB, workspaceID uint, code string) (int64, error) {
	var count int64
	err := db.Model(&model.UnitPrice{}).
		Where("workspace_id = ? AND lower(category) = lower(?) AND deleted_at IS NULL", workspaceID, code).
		Count(&count).Error
	return count, err
}

func (r *repository) Delete(db *gorm.DB, id uint, workspaceID uint) (bool, error) {
	res := db.Where("id = ? AND workspace_id = ? AND deleted_at IS NULL", id, workspaceID).
		Delete(&model.UnitPriceCategory{})
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

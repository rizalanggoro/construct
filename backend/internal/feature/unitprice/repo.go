package unitprice

import (
	"errors"
	"strings"

	"gorm.io/gorm"

	"construct/backend/internal/crud"
	"construct/backend/internal/domain"
	"construct/backend/internal/model"
)

// Repository combines the shared CRUD contract with unit-price-specific queries.
type Repository interface {
	crud.Repository[domain.UnitPrice, FindOptions, ListOptions]

	Count(db *gorm.DB, opts ListOptions) (int64, error)
	CountAhspUsage(db *gorm.DB, id uint, workspaceID uint) (int64, error)
}

type repository struct{}

func NewRepository() Repository {
	return &repository{}
}

// FindOptions selects one unit price by ID or by code. ExcludeID skips a row
// when matching by code, used to detect duplicates during an update.
type FindOptions struct {
	ID          *uint
	Code        *string
	ExcludeID   *uint
	WorkspaceID uint
}

var (
	ErrFindRequiresIDOrCode = errors.New("provide id or code")
	ErrFindAmbiguous        = errors.New("provide only one of id or code")
)

func (r *repository) Find(db *gorm.DB, opts FindOptions) (*domain.UnitPrice, error) {
	if opts.ID == nil && opts.Code == nil {
		return nil, ErrFindRequiresIDOrCode
	}
	if opts.ID != nil && opts.Code != nil {
		return nil, ErrFindAmbiguous
	}

	var m model.UnitPrice
	if opts.ID != nil {
		if err := db.Where("workspace_id = ?", opts.WorkspaceID).First(&m, *opts.ID).Error; err != nil {
			return nil, err
		}
		return m.ToDomain(), nil
	}

	query := db.Where("workspace_id = ?", opts.WorkspaceID).
		Where("lower(code) = lower(?)", *opts.Code)
	if opts.ExcludeID != nil {
		query = query.Where("id <> ?", *opts.ExcludeID)
	}
	if err := query.First(&m).Error; err != nil {
		return nil, err
	}
	return m.ToDomain(), nil
}

// ListOptions filters unit prices by keyword and category code. When Paginate
// is false, List returns every matching row; Count ignores pagination fields.
type ListOptions struct {
	WorkspaceID uint
	Keyword     string
	Category    string
	Paginate    bool
	Page        int
	PerPage     int
}

func (r *repository) listQuery(db *gorm.DB, opts ListOptions) *gorm.DB {
	query := db.Model(&model.UnitPrice{}).Where("workspace_id = ?", opts.WorkspaceID)
	if opts.Keyword != "" {
		like := "%" + strings.ToLower(opts.Keyword) + "%"
		query = query.Where("lower(code) LIKE ? OR lower(work_item) LIKE ?", like, like)
	}
	if opts.Category != "" {
		query = query.Where("category = ?", opts.Category)
	}
	return query
}

func (r *repository) List(db *gorm.DB, opts ListOptions) ([]domain.UnitPrice, error) {
	query := r.listQuery(db, opts).Order("category ASC, code ASC")
	if opts.Paginate {
		query = query.Offset((opts.Page - 1) * opts.PerPage).Limit(opts.PerPage)
	}

	var models []model.UnitPrice
	if err := query.Find(&models).Error; err != nil {
		return nil, err
	}
	items := make([]domain.UnitPrice, len(models))
	for i := range models {
		items[i] = *models[i].ToDomain()
	}
	return items, nil
}

func (r *repository) Count(db *gorm.DB, opts ListOptions) (int64, error) {
	var total int64
	if err := r.listQuery(db, opts).Count(&total).Error; err != nil {
		return 0, err
	}
	return total, nil
}

func (r *repository) Create(db *gorm.DB, u *domain.UnitPrice) error {
	m := model.FromUnitPriceDomain(u)
	if err := db.Create(m).Error; err != nil {
		return err
	}
	*u = *m.ToDomain()
	return nil
}

func (r *repository) Update(db *gorm.DB, u *domain.UnitPrice) error {
	m := model.FromUnitPriceDomain(u)
	if err := db.Save(m).Error; err != nil {
		return err
	}
	*u = *m.ToDomain()
	return nil
}

// CountAhspUsage counts only references belonging to workspaceID. Ahsp items
// are not workspace-scoped themselves, so the parent AHSP is checked instead.
func (r *repository) CountAhspUsage(db *gorm.DB, id uint, workspaceID uint) (int64, error) {
	var count int64
	err := db.Model(&model.AhspItem{}).
		Where("unit_price_id = ?", id).
		Where("EXISTS (SELECT 1 FROM ahsps WHERE ahsps.id = ahsp_items.ahsp_id AND ahsps.workspace_id = ? AND ahsps.deleted_at IS NULL)", workspaceID).
		Count(&count).Error
	return count, err
}

func (r *repository) Delete(db *gorm.DB, id uint, workspaceID uint) (bool, error) {
	res := db.Where("workspace_id = ?", workspaceID).Delete(&model.UnitPrice{}, id)
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

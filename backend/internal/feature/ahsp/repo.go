package ahsp

import (
	"errors"
	"strings"

	"gorm.io/gorm"

	"construct/backend/internal/crud"
	"construct/backend/internal/domain"
	"construct/backend/internal/model"
)

// Repository combines the shared CRUD contract with AHSP-specific queries.
// Child-row writes are exposed separately so the service owns transaction
// scope across an AHSP and its items.
type Repository interface {
	crud.Repository[domain.Ahsp, FindOptions, ListOptions]

	Count(db *gorm.DB, opts ListOptions) (int64, error)
	FindWithItems(db *gorm.DB, id uint, workspaceID uint) (*domain.Ahsp, error)
	CreateItems(db *gorm.DB, ahspID uint, items []domain.AhspItem) error
	ReplaceItems(db *gorm.DB, ahspID uint, items []domain.AhspItem) error
}

type repository struct{}

func NewRepository() Repository {
	return &repository{}
}

// FindOptions selects one AHSP by ID or by code. ExcludeID skips a row when
// matching by code, used to detect duplicates during an update.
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

func (r *repository) Find(db *gorm.DB, opts FindOptions) (*domain.Ahsp, error) {
	if opts.ID == nil && opts.Code == nil {
		return nil, ErrFindRequiresIDOrCode
	}
	if opts.ID != nil && opts.Code != nil {
		return nil, ErrFindAmbiguous
	}

	var m model.Ahsp
	if opts.ID != nil {
		if err := db.Where("workspace_id = ?", opts.WorkspaceID).First(&m, *opts.ID).Error; err != nil {
			return nil, err
		}
		return m.ToDomain(), nil
	}

	query := db.Where("workspace_id = ?", opts.WorkspaceID).
		Where("lower(code) = ?", strings.ToLower(*opts.Code))
	if opts.ExcludeID != nil {
		query = query.Where("id != ?", *opts.ExcludeID)
	}
	if err := query.First(&m).Error; err != nil {
		return nil, err
	}
	return m.ToDomain(), nil
}

// FindWithItems returns an AHSP with its items ordered by sort position.
func (r *repository) FindWithItems(db *gorm.DB, id uint, workspaceID uint) (*domain.Ahsp, error) {
	var m model.Ahsp
	if err := db.Where("workspace_id = ?", workspaceID).
		Preload("Items", func(tx *gorm.DB) *gorm.DB {
			return tx.Order("sort ASC, created_at ASC")
		}).First(&m, id).Error; err != nil {
		return nil, err
	}
	return m.ToDomain(), nil
}

// ListOptions is the AHSP-specific list query. When Paginate is false, List
// returns every matching row; Count ignores pagination fields.
type ListOptions struct {
	WorkspaceID uint
	Keyword     string
	Paginate    bool
	Page        int
	PerPage     int
}

func (r *repository) listQuery(db *gorm.DB, opts ListOptions) *gorm.DB {
	query := db.Model(&model.Ahsp{}).Where("workspace_id = ?", opts.WorkspaceID)
	if opts.Keyword != "" {
		like := "%" + strings.ToLower(opts.Keyword) + "%"
		query = query.Where("lower(code) LIKE ? OR lower(work_item) LIKE ?", like, like)
	}
	return query
}

func (r *repository) List(db *gorm.DB, opts ListOptions) ([]domain.Ahsp, error) {
	query := r.listQuery(db, opts).Order("code ASC")
	if opts.Paginate {
		query = query.Offset((opts.Page - 1) * opts.PerPage).Limit(opts.PerPage)
	}

	var models []model.Ahsp
	if err := query.Find(&models).Error; err != nil {
		return nil, err
	}
	ahsps := make([]domain.Ahsp, len(models))
	for i := range models {
		ahsps[i] = *models[i].ToDomain()
	}
	return ahsps, nil
}

func (r *repository) Count(db *gorm.DB, opts ListOptions) (int64, error) {
	var total int64
	if err := r.listQuery(db, opts).Count(&total).Error; err != nil {
		return 0, err
	}
	return total, nil
}

func (r *repository) Create(db *gorm.DB, a *domain.Ahsp) error {
	m := model.FromAhspDomain(a)
	if err := db.Create(m).Error; err != nil {
		return err
	}
	*a = *m.ToDomain()
	return nil
}

func (r *repository) CreateItems(db *gorm.DB, ahspID uint, items []domain.AhspItem) error {
	for i := range items {
		items[i].AhspID = ahspID
		m := model.FromAhspItemDomain(&items[i])
		if err := db.Create(m).Error; err != nil {
			return err
		}
		items[i] = *m.ToDomain()
	}
	return nil
}

func (r *repository) Update(db *gorm.DB, a *domain.Ahsp) error {
	m := model.FromAhspDomain(a)
	if err := db.Model(&model.Ahsp{}).
		Where("id = ? AND workspace_id = ?", a.ID, a.WorkspaceID).
		Updates(m).Error; err != nil {
		return err
	}
	*a = *m.ToDomain()
	return nil
}

// ReplaceItems removes the AHSP's existing items and persists the new set.
// The caller supplies a transaction handle when atomicity is required.
func (r *repository) ReplaceItems(db *gorm.DB, ahspID uint, items []domain.AhspItem) error {
	if err := db.Where("ahsp_id = ?", ahspID).Delete(&model.AhspItem{}).Error; err != nil {
		return err
	}
	return r.CreateItems(db, ahspID, items)
}

func (r *repository) Delete(db *gorm.DB, id uint, workspaceID uint) (bool, error) {
	res := db.Where("workspace_id = ?", workspaceID).Delete(&model.Ahsp{}, id)
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

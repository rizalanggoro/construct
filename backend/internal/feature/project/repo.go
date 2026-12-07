package project

import (
	"errors"
	"strings"

	"gorm.io/gorm"

	"construct/backend/internal/crud"
	"construct/backend/internal/domain"
	"construct/backend/internal/model"
)

// Repository combines the shared CRUD contract with project-specific queries.
type Repository interface {
	crud.Repository[domain.Project, FindOptions, ListOptions]

	// Count returns the number of projects matching opts, ignoring pagination.
	Count(db *gorm.DB, opts ListOptions) (int64, error)
}

type repository struct{}

func NewRepository() Repository {
	return &repository{}
}

// FindOptions selects one project by ID or by name. ExcludeID skips a row when
// matching by name, used to detect duplicates during an update.
type FindOptions struct {
	WorkspaceID uint
	ID          *uint
	Name        *string
	ExcludeID   *uint
}

var (
	ErrFindRequiresIDOrName = errors.New("provide id or name")
	ErrFindAmbiguous        = errors.New("provide only one of id or name")
)

func (r *repository) Find(db *gorm.DB, opts FindOptions) (*domain.Project, error) {
	if opts.ID == nil && opts.Name == nil {
		return nil, ErrFindRequiresIDOrName
	}
	if opts.ID != nil && opts.Name != nil {
		return nil, ErrFindAmbiguous
	}

	query := db.Model(&model.Project{}).Where("workspace_id = ?", opts.WorkspaceID).Where("deleted_at IS NULL")
	if opts.ID != nil {
		query = query.Where("id = ?", *opts.ID)
	} else {
		query = query.Where("lower(name) = ?", strings.ToLower(*opts.Name))
		if opts.ExcludeID != nil {
			query = query.Where("id != ?", *opts.ExcludeID)
		}
	}

	var m model.Project
	if err := query.First(&m).Error; err != nil {
		return nil, err
	}
	return m.ToDomain(), nil
}

// ListOptions is the project-specific list query. When Paginate is false,
// List returns every matching row; Count ignores all pagination fields.
type ListOptions struct {
	WorkspaceID uint
	Keyword     string
	Paginate    bool
	Page        int
	PerPage     int
}

func (r *repository) listQuery(db *gorm.DB, opts ListOptions) *gorm.DB {
	query := db.Model(&model.Project{}).Where("workspace_id = ?", opts.WorkspaceID).Where("deleted_at IS NULL")
	if opts.Keyword != "" {
		like := "%" + strings.ToLower(opts.Keyword) + "%"
		query = query.Where("lower(name) LIKE ? OR lower(section) LIKE ? OR lower(plant) LIKE ?", like, like, like)
	}
	return query
}

func (r *repository) List(db *gorm.DB, opts ListOptions) ([]domain.Project, error) {
	query := r.listQuery(db, opts).Order("created_at DESC")
	if opts.Paginate {
		query = query.Offset((opts.Page - 1) * opts.PerPage).Limit(opts.PerPage)
	}

	var models []model.Project
	if err := query.Find(&models).Error; err != nil {
		return nil, err
	}

	projects := make([]domain.Project, len(models))
	for i := range models {
		projects[i] = *models[i].ToDomain()
	}
	return projects, nil
}

func (r *repository) Count(db *gorm.DB, opts ListOptions) (int64, error) {
	var total int64
	if err := r.listQuery(db, opts).Count(&total).Error; err != nil {
		return 0, err
	}
	return total, nil
}

func (r *repository) Create(db *gorm.DB, p *domain.Project) error {
	m := model.FromProjectDomain(p)
	if err := db.Create(m).Error; err != nil {
		return err
	}
	*p = *m.ToDomain()
	return nil
}

func (r *repository) Update(db *gorm.DB, p *domain.Project) error {
	m := model.FromProjectDomain(p)
	if err := db.Save(m).Error; err != nil {
		return err
	}
	*p = *m.ToDomain()
	return nil
}

func (r *repository) Delete(db *gorm.DB, id uint, workspaceID uint) (bool, error) {
	res := db.Where("id = ? AND workspace_id = ? AND deleted_at IS NULL", id, workspaceID).Delete(&model.Project{})
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

package volume

import (
	"errors"
	"strings"

	"gorm.io/gorm"

	"construct/backend/internal/crud"
	"construct/backend/internal/domain"
	"construct/backend/internal/model"
)

// Repository is the shared CRUD contract specialised for volumes.
type Repository = crud.Repository[domain.Volume, FindOptions, ListOptions]

type repository struct{}

func NewRepository() Repository {
	return &repository{}
}

// FindOptions selects one volume by ID, optionally scoped to a project and
// always scoped to a workspace.
type FindOptions struct {
	ID          *uint
	ProjectID   *uint
	WorkspaceID uint
}

var ErrFindRequiresID = errors.New("provide id")

func (r *repository) Find(db *gorm.DB, opts FindOptions) (*domain.Volume, error) {
	if opts.ID == nil {
		return nil, ErrFindRequiresID
	}

	query := db.Model(&model.Volume{}).
		Where("id = ?", *opts.ID).
		Where("workspace_id = ?", opts.WorkspaceID)
	if opts.ProjectID != nil {
		query = query.Where("project_id = ?", *opts.ProjectID)
	}

	var m model.Volume
	if err := query.First(&m).Error; err != nil {
		return nil, err
	}
	return m.ToDomain(), nil
}

// ListOptions is the volume-specific list query.
type ListOptions struct {
	ProjectID   uint
	WorkspaceID uint
	Keyword     string
}

// List returns a project's volumes in creation order, scoped to a workspace.
func (r *repository) List(db *gorm.DB, opts ListOptions) ([]domain.Volume, error) {
	var models []model.Volume
	query := db.Model(&model.Volume{}).
		Where("project_id = ?", opts.ProjectID).
		Where("workspace_id = ?", opts.WorkspaceID)

	if opts.Keyword != "" {
		like := "%" + strings.ToLower(opts.Keyword) + "%"
		query = query.Where("lower(work_item) LIKE ? OR lower(description) LIKE ?", like, like)
	}

	if err := query.Order("created_at ASC, id ASC").Find(&models).Error; err != nil {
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

func (r *repository) Delete(db *gorm.DB, id uint, workspaceID uint) (bool, error) {
	res := db.Where("workspace_id = ?", workspaceID).Delete(&model.Volume{}, id)
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

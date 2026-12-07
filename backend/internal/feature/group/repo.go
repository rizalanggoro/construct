package group

import (
	"errors"
	"strings"

	"gorm.io/gorm"

	"construct/backend/internal/crud"
	"construct/backend/internal/domain"
	"construct/backend/internal/model"
)

// Repository combines the shared CRUD contract with group-specific queries.
type Repository interface {
	crud.Repository[domain.Group, FindOptions, ListOptions]

	RenameCode(db *gorm.DB, workspaceID uint, oldCode, newCode string) error
	CountReferences(db *gorm.DB, workspaceID uint, code string) (int64, error)
}

type repository struct{}

func NewRepository() Repository {
	return &repository{}
}

// FindOptions selects one group by ID or by code, within a workspace.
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

func (r *repository) Find(db *gorm.DB, opts FindOptions) (*domain.Group, error) {
	if opts.ID == nil && opts.Code == nil {
		return nil, ErrFindRequiresIDOrCode
	}
	if opts.ID != nil && opts.Code != nil {
		return nil, ErrFindAmbiguous
	}

	query := db.Model(&model.Group{}).Where("workspace_id = ? AND deleted_at IS NULL", opts.WorkspaceID)
	if opts.ID != nil {
		query = query.Where("id = ?", *opts.ID)
	} else {
		query = query.Where("lower(code) = lower(?)", *opts.Code)
		if opts.ExcludeID != nil {
			query = query.Where("id <> ?", *opts.ExcludeID)
		}
	}
	var m model.Group
	if err := query.First(&m).Error; err != nil {
		return nil, err
	}
	return m.ToDomain(), nil
}

// ListOptions is the group-specific list query.
type ListOptions struct {
	WorkspaceID uint
	Keyword     string
}

func (r *repository) List(db *gorm.DB, opts ListOptions) ([]domain.Group, error) {
	var models []model.Group
	query := db.Model(&model.Group{}).Where("workspace_id = ? AND deleted_at IS NULL", opts.WorkspaceID)
	if opts.Keyword != "" {
		like := "%" + strings.ToLower(opts.Keyword) + "%"
		query = query.Where("lower(code) LIKE ? OR lower(name) LIKE ?", like, like)
	}
	if err := query.Order("code ASC").Find(&models).Error; err != nil {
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

func (r *repository) RenameCode(db *gorm.DB, workspaceID uint, oldCode, newCode string) error {
	if err := db.Table("volumes").
		Where("workspace_id = ? AND lower(item_group) = lower(?)", workspaceID, oldCode).
		Update("item_group", newCode).Error; err != nil {
		return err
	}
	return db.Table("rab_items").
		Where("workspace_id = ? AND lower(item_group) = lower(?)", workspaceID, oldCode).
		Update("item_group", newCode).Error
}

func (r *repository) CountReferences(db *gorm.DB, workspaceID uint, code string) (int64, error) {
	var volumeCount, rabCount int64
	if err := db.Table("volumes").
		Where("workspace_id = ? AND lower(item_group) = lower(?) AND deleted_at IS NULL", workspaceID, code).
		Count(&volumeCount).Error; err != nil {
		return 0, err
	}
	if err := db.Table("rab_items").
		Where("workspace_id = ? AND lower(item_group) = lower(?) AND deleted_at IS NULL", workspaceID, code).
		Count(&rabCount).Error; err != nil {
		return 0, err
	}
	return volumeCount + rabCount, nil
}

func (r *repository) Delete(db *gorm.DB, id uint, workspaceID uint) (bool, error) {
	res := db.Where("id = ? AND workspace_id = ? AND deleted_at IS NULL", id, workspaceID).
		Delete(&model.Group{})
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

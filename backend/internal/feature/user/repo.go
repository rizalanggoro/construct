// Package user owns persistence for global user accounts.
package user

import (
	"errors"
	"strings"

	"gorm.io/gorm"

	"construct/backend/internal/crud"
	"construct/backend/internal/domain"
	"construct/backend/internal/model"
)

var (
	ErrFindRequiresIDOrEmail = errors.New("provide id or email")
	ErrFindAmbiguousUser     = errors.New("provide only one of id or email")
)

// FindOptions selects a single user by exactly one identifier.
type FindOptions struct {
	ID    *uint
	Email *string
}

// Repository is the shared CRUD contract specialized for user accounts.
type Repository = crud.Repository[domain.User, FindOptions, ListOptions]

type repository struct{}

func NewRepository() Repository {
	return &repository{}
}

func (r *repository) Find(db *gorm.DB, opts FindOptions) (*domain.User, error) {
	if opts.ID == nil && opts.Email == nil {
		return nil, ErrFindRequiresIDOrEmail
	}
	if opts.ID != nil && opts.Email != nil {
		return nil, ErrFindAmbiguousUser
	}

	query := db.Model(&model.User{}).Where("deleted_at IS NULL")
	if opts.ID != nil {
		query = query.Where("id = ?", *opts.ID)
	} else {
		query = query.Where("lower(email) = lower(?)", *opts.Email)
	}

	var m model.User
	if err := query.First(&m).Error; err != nil {
		return nil, err
	}
	return m.ToDomain(), nil
}

// ListOptions optionally scopes users to a single workspace and may request
// the owning workspace name.
type ListOptions struct {
	WorkspaceID      *uint
	IncludeWorkspace bool
	Keyword          string
}

func (r *repository) List(db *gorm.DB, opts ListOptions) ([]domain.User, error) {
	var models []model.User
	query := db.Model(&model.User{}).Where("users.deleted_at IS NULL")
	if opts.IncludeWorkspace {
		query = query.Preload("Workspace")
	}
	if opts.WorkspaceID != nil {
		query = query.Where("users.workspace_id = ?", *opts.WorkspaceID)
	}
	if opts.Keyword != "" {
		like := "%" + strings.ToLower(opts.Keyword) + "%"
		query = query.
			Joins("LEFT JOIN workspaces ON workspaces.id = users.workspace_id AND workspaces.deleted_at IS NULL").
			Where(`lower(users.name) LIKE ? OR lower(users.email) LIKE ?
				OR lower(users.role) LIKE ? OR lower(workspaces.name) LIKE ?`,
				like, like, like, like)
	}
	if err := query.Order("users.id ASC").Find(&models).Error; err != nil {
		return nil, err
	}
	result := make([]domain.User, len(models))
	for i := range models {
		result[i] = *models[i].ToDomain()
		result[i].Workspace = models[i].Workspace.ToDomain()
	}
	return result, nil
}

func (r *repository) Create(db *gorm.DB, entity *domain.User) error {
	m := model.FromUserDomain(entity)
	if err := db.Create(m).Error; err != nil {
		return err
	}
	*entity = *m.ToDomain()
	return nil
}

func (r *repository) Update(db *gorm.DB, entity *domain.User) error {
	m := model.FromUserDomain(entity)
	if err := db.Save(m).Error; err != nil {
		return err
	}
	*entity = *m.ToDomain()
	return nil
}

// Delete soft-deletes a global user; workspaceID is ignored.
func (r *repository) Delete(db *gorm.DB, id uint, _ uint) (bool, error) {
	res := db.Model(&model.User{}).
		Where("id = ? AND deleted_at IS NULL", id).
		Delete(&model.User{})
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

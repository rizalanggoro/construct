package workspace

import (
	"gorm.io/gorm"

	"construct/backend/internal/crud"
	"construct/backend/internal/domain"
	"construct/backend/internal/model"
)

// FindOptions selects a single workspace by ID.
type FindOptions struct {
	ID uint
}

// ListOptions is empty because all workspaces are listed.
type ListOptions struct{}

// WorkspaceRepository is the shared CRUD contract specialized for workspaces.
type WorkspaceRepository = crud.Repository[domain.Workspace, FindOptions, ListOptions]

type workspaceRepository struct{}

func NewWorkspaceRepository() WorkspaceRepository {
	return &workspaceRepository{}
}

func (r *workspaceRepository) Create(db *gorm.DB, entity *domain.Workspace) error {
	m := model.FromWorkspaceDomain(entity)
	if err := db.Create(m).Error; err != nil {
		return err
	}
	*entity = *m.ToDomain()
	return nil
}

func (r *workspaceRepository) List(db *gorm.DB, _ ListOptions) ([]domain.Workspace, error) {
	var models []model.Workspace
	if err := db.Model(&model.Workspace{}).Where("deleted_at IS NULL").Order("id ASC").Find(&models).Error; err != nil {
		return nil, err
	}
	result := make([]domain.Workspace, len(models))
	for i := range models {
		result[i] = *models[i].ToDomain()
	}
	return result, nil
}

func (r *workspaceRepository) Find(db *gorm.DB, opts FindOptions) (*domain.Workspace, error) {
	var m model.Workspace
	if err := db.Model(&model.Workspace{}).Where("id = ? AND deleted_at IS NULL", opts.ID).First(&m).Error; err != nil {
		return nil, err
	}
	return m.ToDomain(), nil
}

func (r *workspaceRepository) Update(db *gorm.DB, entity *domain.Workspace) error {
	m := model.FromWorkspaceDomain(entity)
	if err := db.Save(m).Error; err != nil {
		return err
	}
	*entity = *m.ToDomain()
	return nil
}

func (r *workspaceRepository) Delete(db *gorm.DB, id uint, _ uint) (bool, error) {
	res := db.Model(&model.Workspace{}).
		Where("id = ? AND deleted_at IS NULL", id).
		Delete(&model.Workspace{})
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

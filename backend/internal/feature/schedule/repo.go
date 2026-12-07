package schedule

import (
	"errors"

	"gorm.io/gorm"

	"construct/backend/internal/crud"
	"construct/backend/internal/domain"
	"construct/backend/internal/model"
)

// Repository is the shared CRUD contract specialised for schedules.
type Repository = crud.Repository[domain.Schedule, FindOptions, ListOptions]

type repository struct{}

func NewRepository() Repository {
	return &repository{}
}

type FindOptions struct {
	WorkspaceID uint
	ID          *uint
	Code        *string
}

var (
	ErrFindRequiresIDOrCode = errors.New("provide id or code")
	ErrFindAmbiguous        = errors.New("provide only one of id or code")
)

func (r *repository) Find(db *gorm.DB, opts FindOptions) (*domain.Schedule, error) {
	if opts.ID == nil && opts.Code == nil {
		return nil, ErrFindRequiresIDOrCode
	}
	if opts.ID != nil && opts.Code != nil {
		return nil, ErrFindAmbiguous
	}

	query := db.Model(&model.Schedule{}).Where("workspace_id = ? AND deleted_at IS NULL", opts.WorkspaceID)
	if opts.ID != nil {
		query = query.Where("id = ?", *opts.ID)
	} else {
		query = query.Where("lower(code) = lower(?)", *opts.Code)
	}
	var m model.Schedule
	if err := query.First(&m).Error; err != nil {
		return nil, err
	}
	return m.ToDomain(), nil
}

// ListOptions scopes a list to a project's schedules within a workspace.
type ListOptions struct {
	WorkspaceID uint
	ProjectID   uint
}

func (r *repository) List(db *gorm.DB, opts ListOptions) ([]domain.Schedule, error) {
	var models []model.Schedule
	err := db.Model(&model.Schedule{}).
		Where("workspace_id = ? AND project_id = ? AND deleted_at IS NULL", opts.WorkspaceID, opts.ProjectID).
		Order("start_date ASC, code ASC").
		Find(&models).Error
	if err != nil {
		return nil, err
	}
	schedules := make([]domain.Schedule, len(models))
	for i := range models {
		schedules[i] = *models[i].ToDomain()
	}
	return schedules, nil
}

func (r *repository) Create(db *gorm.DB, s *domain.Schedule) error {
	m := model.FromScheduleDomain(s)
	if err := db.Create(m).Error; err != nil {
		return err
	}
	*s = *m.ToDomain()
	return nil
}

func (r *repository) Update(db *gorm.DB, s *domain.Schedule) error {
	m := model.FromScheduleDomain(s)
	if err := db.Save(m).Error; err != nil {
		return err
	}
	*s = *m.ToDomain()
	return nil
}

func (r *repository) Delete(db *gorm.DB, id uint, workspaceID uint) (bool, error) {
	res := db.Where("id = ? AND workspace_id = ? AND deleted_at IS NULL", id, workspaceID).
		Delete(&model.Schedule{})
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

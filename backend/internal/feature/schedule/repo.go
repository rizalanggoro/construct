package schedule

import (
	"errors"

	"gorm.io/gorm"

	"musashi/backend/internal/crud"
	"musashi/backend/internal/domain"
	"musashi/backend/internal/model"
)

// Repository is the shared CRUD contract specialised for schedules.
type Repository = crud.Repository[domain.Schedule, FindOptions, ListOptions]

type repository struct{}

func NewRepository() Repository {
	return &repository{}
}

// FindOptions selects one schedule by ID or by code.
type FindOptions struct {
	ID   *uint
	Code *string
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

	var m model.Schedule
	if opts.ID != nil {
		if err := db.First(&m, *opts.ID).Error; err != nil {
			return nil, err
		}
		return m.ToDomain(), nil
	}

	if err := db.Where("lower(code) = lower(?)", *opts.Code).First(&m).Error; err != nil {
		return nil, err
	}
	return m.ToDomain(), nil
}

// ListOptions scopes a list to a project's schedules.
type ListOptions struct {
	ProjectID uint
}

func (r *repository) List(db *gorm.DB, opts ListOptions) ([]domain.Schedule, error) {
	var models []model.Schedule
	if err := db.Where("project_id = ?", opts.ProjectID).Order("start_date ASC, code ASC").Find(&models).Error; err != nil {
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

func (r *repository) Delete(db *gorm.DB, id uint) (bool, error) {
	res := db.Delete(&model.Schedule{}, id)
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

package projectsection

import (
	"errors"
	"strings"

	"gorm.io/gorm"

	"construct/backend/internal/crud"
	"construct/backend/internal/domain"
	"construct/backend/internal/model"
)

// Repository combines the shared CRUD contract with section-specific queries.
type Repository interface {
	crud.Repository[domain.ProjectSectionRecord, FindOptions, ListOptions]

	CountReferences(db *gorm.DB, code string, workspaceID uint) (int64, error)
}

type repository struct{}

func NewRepository() Repository {
	return &repository{}
}

func (r *repository) Create(db *gorm.DB, s *domain.ProjectSectionRecord) error {
	m := model.FromProjectSectionDomain(s)
	if err := db.Create(m).Error; err != nil {
		return err
	}
	*s = *m.ToDomain()
	return nil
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

func (r *repository) Find(db *gorm.DB, opts FindOptions) (*domain.ProjectSectionRecord, error) {
	if opts.ID == nil && opts.Code == nil {
		return nil, ErrFindRequiresIDOrCode
	}
	if opts.ID != nil && opts.Code != nil {
		return nil, ErrFindAmbiguous
	}

	query := db.Model(&model.ProjectSection{}).Where("workspace_id = ? AND deleted_at IS NULL", opts.WorkspaceID)
	if opts.ID != nil {
		query = query.Where("id = ?", *opts.ID)
	} else {
		query = query.Where("lower(code) = lower(?)", *opts.Code)
		if opts.ExcludeID != nil {
			query = query.Where("id <> ?", *opts.ExcludeID)
		}
	}
	var m model.ProjectSection
	if err := query.First(&m).Error; err != nil {
		return nil, err
	}
	return m.ToDomain(), nil
}

type ListOptions struct {
	WorkspaceID uint
	Keyword     string
	SortBy      string
	SortDir     string
	Includes    []string
}

func (r *repository) List(db *gorm.DB, opts ListOptions) ([]domain.ProjectSectionRecord, error) {
	var models []model.ProjectSection
	query := db.Model(&model.ProjectSection{}).Where("workspace_id = ? AND deleted_at IS NULL", opts.WorkspaceID)
	if opts.Keyword != "" {
		like := "%" + strings.ToLower(opts.Keyword) + "%"
		query = query.Where("lower(code) LIKE ? OR lower(name) LIKE ?", like, like)
	}

	column := "code"
	switch opts.SortBy {
	case "code", "name":
		column = opts.SortBy
	}
	direction := "ASC"
	if strings.EqualFold(opts.SortDir, "desc") {
		direction = "DESC"
	}
	query = query.Order(column + " " + direction)

	if err := query.Find(&models).Error; err != nil {
		return nil, err
	}
	items := make([]domain.ProjectSectionRecord, len(models))
	for i := range models {
		items[i] = *models[i].ToDomain()
	}
	return items, nil
}

func (r *repository) Update(db *gorm.DB, s *domain.ProjectSectionRecord) error {
	m := model.FromProjectSectionDomain(s)
	if err := db.Save(m).Error; err != nil {
		return err
	}
	*s = *m.ToDomain()
	return nil
}

func (r *repository) Delete(db *gorm.DB, id uint, workspaceID uint) (bool, error) {
	res := db.Where("id = ? AND workspace_id = ? AND deleted_at IS NULL", id, workspaceID).
		Delete(&model.ProjectSection{})
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

func (r *repository) CountReferences(db *gorm.DB, code string, workspaceID uint) (int64, error) {
	var count int64
	err := db.Table("projects").
		Where("workspace_id = ? AND lower(section) = lower(?) AND deleted_at IS NULL", workspaceID, code).
		Count(&count).Error
	return count, err
}

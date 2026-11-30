package unitpricecategory

import (
	"errors"
	"strings"

	"gorm.io/gorm"

	"musashi/backend/internal/domain"
	"musashi/backend/utils"
)

var (
	ErrRequiredFields    = errors.New("name is required")
	ErrCodeAlreadyExists = errors.New("unit price category with that code already exists")
	ErrCategoryNotFound  = errors.New("unit price category not found")
	ErrCategoryInUse     = errors.New("cannot delete unit price category: referenced by existing unit prices")
)

type Service struct {
	db   *gorm.DB
	repo Repository
}

func NewService(
	db *gorm.DB,
	repo Repository,
) *Service {
	return &Service{
		db:   db,
		repo: repo,
	}
}

func (s *Service) List() ([]UnitPriceCategoryDTO, error) {
	items, err := s.repo.List(s.db, ListOptions{})
	if err != nil {
		return nil, err
	}
	data := make([]UnitPriceCategoryDTO, len(items))
	for i := range items {
		data[i] = toDTO(&items[i])
	}
	return data, nil
}

func normalizeCode(code string) string {
	return strings.ToUpper(strings.TrimSpace(code))
}

func normalizePrefix(prefix string) string {
	prefix = strings.ToUpper(strings.TrimSpace(prefix))
	if prefix == "" {
		return "UP"
	}
	return prefix
}

type CreateParams struct {
	Body CreateUnitPriceCategoryInput
}

func (s *Service) Create(params CreateParams) (*UnitPriceCategoryDTO, error) {
	input := params.Body
	code := normalizeCode(input.Code)
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, ErrRequiredFields
	}
	if code == "" {
		code = utils.GenerateCode("CAT", func(candidate string) bool {
			existing, err := s.repo.Find(s.db, FindOptions{Code: &candidate})
			return err == nil && existing != nil
		})
	}
	if existing, err := s.repo.Find(s.db, FindOptions{Code: &code}); err == nil && existing != nil {
		return nil, ErrCodeAlreadyExists
	}

	isActive := true
	if input.IsActive != nil {
		isActive = *input.IsActive
	}

	c := domain.UnitPriceCategoryRecord{
		Code:       code,
		Name:       name,
		CodePrefix: normalizePrefix(input.CodePrefix),
		SortOrder:  input.SortOrder,
		IsActive:   isActive,
	}
	if err := s.repo.Create(s.db, &c); err != nil {
		return nil, err
	}
	dto := toDTO(&c)
	return &dto, nil
}

type UpdateParams struct {
	ID   uint
	Body UpdateUnitPriceCategoryInput
}

func (s *Service) Update(params UpdateParams) (*UnitPriceCategoryDTO, error) {
	input := params.Body
	id := params.ID
	c, err := s.repo.Find(s.db, FindOptions{ID: &id})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrCategoryNotFound
		}
		return nil, err
	}

	if input.Code != nil {
		code := normalizeCode(*input.Code)
		if code != "" {
			if existing, err := s.repo.Find(s.db, FindOptions{Code: &code, ExcludeID: &id}); err == nil && existing != nil {
				return nil, ErrCodeAlreadyExists
			}
			c.Code = code
		}
	}
	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return nil, ErrRequiredFields
		}
		c.Name = name
	}
	if input.CodePrefix != nil {
		c.CodePrefix = normalizePrefix(*input.CodePrefix)
	}
	if input.SortOrder != nil {
		c.SortOrder = *input.SortOrder
	}
	if input.IsActive != nil {
		c.IsActive = *input.IsActive
	}

	if err := s.repo.Update(s.db, c); err != nil {
		return nil, err
	}
	dto := toDTO(c)
	return &dto, nil
}

type DeleteParams struct {
	ID uint
}

func (s *Service) Delete(params DeleteParams) error {
	id := params.ID
	c, err := s.repo.Find(s.db, FindOptions{ID: &id})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrCategoryNotFound
		}
		return err
	}
	count, err := s.repo.CountReferences(s.db, c.Code)
	if err != nil {
		return err
	}
	if count > 0 {
		return ErrCategoryInUse
	}
	deleted, err := s.repo.Delete(s.db, id)
	if err != nil {
		return err
	}
	if !deleted {
		return ErrCategoryNotFound
	}
	return nil
}

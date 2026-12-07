package unitpricecategory

import (
	"errors"
	"strings"

	"gorm.io/gorm"

	"construct/backend/internal/domain"
	"construct/backend/utils"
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

type ListParams struct {
	WorkspaceID uint
	Keyword     string
}

func (s *Service) List(params ListParams) ([]UnitPriceCategoryDTO, error) {
	items, err := s.repo.List(s.db, ListOptions{
		WorkspaceID: params.WorkspaceID,
		Keyword:     strings.TrimSpace(params.Keyword),
	})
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
	WorkspaceID uint
	Body        CreateUnitPriceCategoryInput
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
			existing, err := s.repo.Find(s.db, FindOptions{WorkspaceID: params.WorkspaceID, Code: &candidate})
			return err == nil && existing != nil
		})
	}
	if existing, err := s.repo.Find(s.db, FindOptions{WorkspaceID: params.WorkspaceID, Code: &code}); err == nil && existing != nil {
		return nil, ErrCodeAlreadyExists
	}

	c := domain.UnitPriceCategoryRecord{
		WorkspaceID: params.WorkspaceID,
		Code:        code,
		Name:        name,
		CodePrefix:  normalizePrefix(input.CodePrefix),
	}
	if err := s.repo.Create(s.db, &c); err != nil {
		return nil, err
	}
	dto := toDTO(&c)
	return &dto, nil
}

type UpdateParams struct {
	WorkspaceID uint
	ID          uint
	Body        UpdateUnitPriceCategoryInput
}

func (s *Service) Update(params UpdateParams) (*UnitPriceCategoryDTO, error) {
	input := params.Body
	id := params.ID
	c, err := s.repo.Find(s.db, FindOptions{WorkspaceID: params.WorkspaceID, ID: &id})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrCategoryNotFound
		}
		return nil, err
	}

	if input.Code != nil {
		code := normalizeCode(*input.Code)
		if code != "" {
			if existing, err := s.repo.Find(s.db, FindOptions{WorkspaceID: params.WorkspaceID, Code: &code, ExcludeID: &id}); err == nil && existing != nil {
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
	if err := s.repo.Update(s.db, c); err != nil {
		return nil, err
	}
	dto := toDTO(c)
	return &dto, nil
}

type DeleteParams struct {
	WorkspaceID uint
	ID          uint
}

func (s *Service) Delete(params DeleteParams) error {
	id := params.ID
	c, err := s.repo.Find(s.db, FindOptions{WorkspaceID: params.WorkspaceID, ID: &id})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrCategoryNotFound
		}
		return err
	}
	count, err := s.repo.CountReferences(s.db, params.WorkspaceID, c.Code)
	if err != nil {
		return err
	}
	if count > 0 {
		return ErrCategoryInUse
	}
	deleted, err := s.repo.Delete(s.db, id, params.WorkspaceID)
	if err != nil {
		return err
	}
	if !deleted {
		return ErrCategoryNotFound
	}
	return nil
}

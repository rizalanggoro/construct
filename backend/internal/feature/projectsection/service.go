package projectsection

import (
	"errors"
	"strings"

	"gorm.io/gorm"

	"construct/backend/internal/domain"
	"construct/backend/utils"
)

var (
	ErrRequiredFields    = errors.New("name is required")
	ErrCodeAlreadyExists = errors.New("project section with that code already exists")
	ErrSectionNotFound   = errors.New("project section not found")
	ErrSectionInUse      = errors.New("cannot delete project section: referenced by existing projects")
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

func (s *Service) List(params ListParams) ([]ProjectSectionDTO, error) {
	items, err := s.repo.List(s.db, ListOptions{
		WorkspaceID: params.WorkspaceID,
		Keyword:     strings.TrimSpace(params.Keyword),
	})
	if err != nil {
		return nil, err
	}
	data := make([]ProjectSectionDTO, len(items))
	for i := range items {
		data[i] = toDTO(&items[i])
	}
	return data, nil
}

type CreateParams struct {
	WorkspaceID uint
	Body        CreateProjectSectionInput
}

func (s *Service) Create(params CreateParams) (*ProjectSectionDTO, error) {
	input := params.Body

	code := strings.TrimSpace(input.Code)
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, ErrRequiredFields
	}
	if code == "" {
		code = utils.GenerateCode("SEC", func(candidate string) bool {
			existing, err := s.repo.Find(s.db, FindOptions{WorkspaceID: params.WorkspaceID, Code: &candidate})
			return err == nil && existing != nil
		})
	}
	if existing, err := s.repo.Find(s.db, FindOptions{WorkspaceID: params.WorkspaceID, Code: &code}); err == nil && existing != nil {
		return nil, ErrCodeAlreadyExists
	}

	section := domain.ProjectSectionRecord{WorkspaceID: params.WorkspaceID, Code: code, Name: name}
	if err := s.repo.Create(s.db, &section); err != nil {
		return nil, err
	}
	dto := toDTO(&section)
	return &dto, nil
}

type UpdateParams struct {
	WorkspaceID uint
	ID          uint
	Body        UpdateProjectSectionInput
}

func (s *Service) Update(params UpdateParams) (*ProjectSectionDTO, error) {
	input := params.Body
	id := params.ID

	section, err := s.repo.Find(s.db, FindOptions{WorkspaceID: params.WorkspaceID, ID: &id})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrSectionNotFound
		}
		return nil, err
	}

	if input.Code != nil {
		code := strings.TrimSpace(*input.Code)
		if code != "" {
			if existing, err := s.repo.Find(s.db, FindOptions{WorkspaceID: params.WorkspaceID, Code: &code, ExcludeID: &id}); err == nil && existing != nil {
				return nil, ErrCodeAlreadyExists
			}
			section.Code = code
		}
	}
	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return nil, ErrRequiredFields
		}
		section.Name = name
	}

	if err := s.repo.Update(s.db, section); err != nil {
		return nil, err
	}

	dto := toDTO(section)
	return &dto, nil
}

type DeleteParams struct {
	WorkspaceID uint
	ID          uint
}

func (s *Service) Delete(params DeleteParams) error {
	id := params.ID

	section, err := s.repo.Find(s.db, FindOptions{WorkspaceID: params.WorkspaceID, ID: &id})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrSectionNotFound
		}
		return err
	}
	n, err := s.repo.CountReferences(s.db, section.Code, params.WorkspaceID)
	if err != nil {
		return err
	}
	if n > 0 {
		return ErrSectionInUse
	}
	deleted, err := s.repo.Delete(s.db, id, params.WorkspaceID)
	if err != nil {
		return err
	}
	if !deleted {
		return ErrSectionNotFound
	}
	return nil
}

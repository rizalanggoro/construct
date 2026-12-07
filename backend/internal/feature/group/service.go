package group

import (
	"errors"
	"strings"

	"gorm.io/gorm"

	"construct/backend/internal/domain"
	"construct/backend/utils"
)

var (
	ErrRequiredFields    = errors.New("name is required")
	ErrCodeAlreadyExists = errors.New("group with that code already exists")
	ErrGroupNotFound     = errors.New("group not found")
	ErrGroupInUse        = errors.New("cannot delete group: referenced by existing items")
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

func (s *Service) List(params ListParams) ([]GroupDTO, error) {
	items, err := s.repo.List(s.db, ListOptions{
		WorkspaceID: params.WorkspaceID,
		Keyword:     strings.TrimSpace(params.Keyword),
	})
	if err != nil {
		return nil, err
	}
	data := make([]GroupDTO, len(items))
	for i := range items {
		data[i] = toDTO(&items[i])
	}
	return data, nil
}

type CreateParams struct {
	WorkspaceID uint
	Body        CreateGroupInput
}

func (s *Service) Create(params CreateParams) (*GroupDTO, error) {
	input := params.Body

	code := strings.TrimSpace(input.Code)
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, ErrRequiredFields
	}
	if code == "" {
		code = utils.GenerateCode("GRP", func(candidate string) bool {
			existing, err := s.repo.Find(s.db, FindOptions{WorkspaceID: params.WorkspaceID, Code: &candidate})
			return err == nil && existing != nil
		})
	}
	if existing, err := s.repo.Find(s.db, FindOptions{WorkspaceID: params.WorkspaceID, Code: &code}); err == nil && existing != nil {
		return nil, ErrCodeAlreadyExists
	}

	g := domain.Group{WorkspaceID: params.WorkspaceID, Code: code, Name: name}
	if err := s.repo.Create(s.db, &g); err != nil {
		return nil, err
	}
	dto := toDTO(&g)
	return &dto, nil
}

type UpdateParams struct {
	WorkspaceID uint
	ID          uint
	Body        UpdateGroupInput
}

func (s *Service) Update(params UpdateParams) (*GroupDTO, error) {
	id := params.ID
	input := params.Body

	g, err := s.repo.Find(s.db, FindOptions{WorkspaceID: params.WorkspaceID, ID: &id})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrGroupNotFound
		}
		return nil, err
	}

	oldCode := g.Code
	if input.Code != nil {
		code := strings.TrimSpace(*input.Code)
		if code != "" {
			if existing, err := s.repo.Find(s.db, FindOptions{WorkspaceID: params.WorkspaceID, Code: &code, ExcludeID: &id}); err == nil && existing != nil {
				return nil, ErrCodeAlreadyExists
			}
			g.Code = code
		}
	}
	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return nil, ErrRequiredFields
		}
		g.Name = name
	}

	if err := s.repo.Update(s.db, g); err != nil {
		return nil, err
	}
	if g.Code != oldCode {
		if err := s.repo.RenameCode(s.db, params.WorkspaceID, oldCode, g.Code); err != nil {
			return nil, err
		}
	}

	dto := toDTO(g)
	return &dto, nil
}

type DeleteParams struct {
	WorkspaceID uint
	ID          uint
}

func (s *Service) Delete(params DeleteParams) error {
	id := params.ID

	g, err := s.repo.Find(s.db, FindOptions{WorkspaceID: params.WorkspaceID, ID: &id})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrGroupNotFound
		}
		return err
	}
	n, err := s.repo.CountReferences(s.db, params.WorkspaceID, g.Code)
	if err != nil {
		return err
	}
	if n > 0 {
		return ErrGroupInUse
	}
	deleted, err := s.repo.Delete(s.db, id, params.WorkspaceID)
	if err != nil {
		return err
	}
	if !deleted {
		return ErrGroupNotFound
	}
	return nil
}

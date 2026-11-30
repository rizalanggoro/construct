package projectplant

import (
	"errors"
	"strings"

	"gorm.io/gorm"

	"musashi/backend/internal/domain"
	"musashi/backend/utils"
)

var (
	ErrRequiredFields    = errors.New("name is required")
	ErrCodeAlreadyExists = errors.New("project plant with that code already exists")
	ErrPlantNotFound     = errors.New("project plant not found")
	ErrPlantInUse        = errors.New("cannot delete project plant: referenced by existing projects")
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
	Keyword string
}

func (s *Service) List(params ListParams) ([]ProjectPlantDTO, error) {
	items, err := s.repo.List(s.db, ListOptions{
		Keyword: strings.TrimSpace(params.Keyword),
	})
	if err != nil {
		return nil, err
	}
	data := make([]ProjectPlantDTO, len(items))
	for i := range items {
		data[i] = toDTO(&items[i])
	}
	return data, nil
}

type CreateParams struct {
	Body CreateProjectPlantInput
}

func (s *Service) Create(params CreateParams) (*ProjectPlantDTO, error) {
	input := params.Body

	code := strings.TrimSpace(input.Code)
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, ErrRequiredFields
	}
	if code == "" {
		code = utils.GenerateCode("PLT", func(candidate string) bool {
			existing, err := s.repo.Find(s.db, FindOptions{Code: &candidate})
			return err == nil && existing != nil
		})
	}
	if existing, err := s.repo.Find(s.db, FindOptions{Code: &code}); err == nil && existing != nil {
		return nil, ErrCodeAlreadyExists
	}

	plant := domain.ProjectPlantRecord{Code: code, Name: name}
	if err := s.repo.Create(s.db, &plant); err != nil {
		return nil, err
	}
	dto := toDTO(&plant)
	return &dto, nil
}

type UpdateParams struct {
	ID   uint
	Body UpdateProjectPlantInput
}

func (s *Service) Update(params UpdateParams) (*ProjectPlantDTO, error) {
	input := params.Body
	id := params.ID

	plant, err := s.repo.Find(s.db, FindOptions{ID: &id})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPlantNotFound
		}
		return nil, err
	}

	if input.Code != nil {
		code := strings.TrimSpace(*input.Code)
		if code != "" {
			if existing, err := s.repo.Find(s.db, FindOptions{Code: &code, ExcludeID: &id}); err == nil && existing != nil {
				return nil, ErrCodeAlreadyExists
			}
			plant.Code = code
		}
	}
	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return nil, ErrRequiredFields
		}
		plant.Name = name
	}

	if err := s.repo.Update(s.db, plant); err != nil {
		return nil, err
	}

	dto := toDTO(plant)
	return &dto, nil
}

type DeleteParams struct {
	ID uint
}

func (s *Service) Delete(params DeleteParams) error {
	id := params.ID

	plant, err := s.repo.Find(s.db, FindOptions{ID: &id})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrPlantNotFound
		}
		return err
	}
	n, err := s.repo.CountReferences(s.db, plant.Code)
	if err != nil {
		return err
	}
	if n > 0 {
		return ErrPlantInUse
	}
	deleted, err := s.repo.Delete(s.db, id)
	if err != nil {
		return err
	}
	if !deleted {
		return ErrPlantNotFound
	}
	return nil
}

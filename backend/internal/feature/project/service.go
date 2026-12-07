package project

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"construct/backend/internal/crud"
	"construct/backend/internal/domain"
	"construct/backend/internal/feature/projectplant"
	"construct/backend/internal/feature/projectsection"
)

var (
	ErrProjectNotFound      = errors.New("project not found")
	ErrProjectNameRequired  = errors.New("project name is required")
	ErrProjectAlreadyExists = errors.New("project with that name already exists")
	ErrSectionNotFound      = errors.New("section not found")
	ErrPlantNotFound        = errors.New("plant not found")
)

type Service struct {
	db       *gorm.DB
	repo     Repository
	sections projectsection.Repository
	plants   projectplant.Repository
}

func NewService(
	db *gorm.DB,
	repo Repository,
	sections projectsection.Repository,
	plants projectplant.Repository,
) *Service {
	return &Service{
		db:       db,
		repo:     repo,
		sections: sections,
		plants:   plants,
	}
}

func (s *Service) resolveSection(code string, workspaceID uint) error {
	if code == "" {
		return ErrSectionNotFound
	}
	section, err := s.sections.Find(s.db, projectsection.FindOptions{Code: &code, WorkspaceID: workspaceID})
	if err != nil || section == nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrSectionNotFound
		}
		if err != nil {
			return err
		}
		return ErrSectionNotFound
	}
	return nil
}

func (s *Service) resolvePlant(code string, workspaceID uint) error {
	if code == "" {
		return ErrPlantNotFound
	}
	plant, err := s.plants.Find(s.db, projectplant.FindOptions{Code: &code, WorkspaceID: workspaceID})
	if err != nil || plant == nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrPlantNotFound
		}
		if err != nil {
			return err
		}
		return ErrPlantNotFound
	}
	return nil
}

type ListParams struct {
	WorkspaceID uint
	Keyword     string
	Pagination  *crud.PaginationParams
}

func (s *Service) List(params ListParams) (*ListRes, error) {
	opts := ListOptions{
		WorkspaceID: params.WorkspaceID,
		Keyword:     strings.TrimSpace(params.Keyword),
	}
	page, pageSize := 0, 0
	if params.Pagination != nil {
		p := params.Pagination.Normalize()
		opts.Paginate = true
		opts.Page = p.Page
		opts.PerPage = p.PageSize
		page, pageSize = p.Page, p.PageSize
	}
	projects, err := s.repo.List(s.db, opts)
	if err != nil {
		return nil, err
	}
	total, err := s.repo.Count(s.db, opts)
	if err != nil {
		return nil, err
	}

	res := toListRes(projects, page, pageSize, total)
	return &res, nil
}

type GetParams struct {
	WorkspaceID uint
	ID          uint
}

func (s *Service) Get(params GetParams) (*GetRes, error) {
	p, err := s.repo.Find(s.db, FindOptions{ID: &params.ID, WorkspaceID: params.WorkspaceID})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrProjectNotFound
		}
		return nil, err
	}
	res := toGetRes(p)
	return &res, nil
}

type CreateParams struct {
	WorkspaceID uint
	Body        CreateReq
}

func (s *Service) Create(params CreateParams) (*CreateRes, error) {
	input := params.Body
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, ErrProjectNameRequired
	}

	existing, err := s.repo.Find(s.db, FindOptions{Name: &name, WorkspaceID: params.WorkspaceID})
	if err == nil && existing != nil {
		return nil, fmt.Errorf("%w: '%s'", ErrProjectAlreadyExists, name)
	}

	var budgetVal int64
	if input.Budget != "" {
		budgetVal, _ = strconv.ParseInt(input.Budget, 10, 64)
	}

	var planDate *time.Time
	if input.ImplementationPlan != nil && *input.ImplementationPlan != "" {
		t, err := time.Parse("2006-01-02", *input.ImplementationPlan)
		if err == nil {
			planDate = &t
		}
	}

	sec := strings.TrimSpace(input.Section)
	if err := s.resolveSection(sec, params.WorkspaceID); err != nil {
		return nil, err
	}

	pl := strings.TrimSpace(input.Plant)
	if err := s.resolvePlant(pl, params.WorkspaceID); err != nil {
		return nil, err
	}

	p := domain.Project{
		WorkspaceID:          params.WorkspaceID,
		Name:                 name,
		Section:              sec,
		Plant:                pl,
		ImplementationPlan:   planDate,
		Budget:               budgetVal,
		Note:                 input.Note,
		Status:               domain.ProjectStatusPlanning,
		ProgressPPT:          input.ProgressPPT,
		ProgressDrawing:      input.ProgressDrawing,
		ProgressRAB:          input.ProgressRAB,
		ProgressVendor:       input.ProgressVendor,
		ProgressSPB:          input.ProgressSPB,
		ProgressPR:           input.ProgressPR,
		ProgressRINGI:        input.ProgressRINGI,
		ProgressPO:           input.ProgressPO,
		ProgressConstruction: input.ProgressConstruction,
		ProgressBAST:         input.ProgressBAST,
	}

	if err := s.repo.Create(s.db, &p); err != nil {
		return nil, err
	}

	res := toCreateRes(&p)
	return &res, nil
}

type UpdateParams struct {
	WorkspaceID uint
	ID          uint
	Body        UpdateReq
}

func (s *Service) Update(params UpdateParams) (*UpdateRes, error) {
	id := params.ID
	input := params.Body
	p, err := s.repo.Find(s.db, FindOptions{ID: &id, WorkspaceID: params.WorkspaceID})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrProjectNotFound
		}
		return nil, err
	}

	if input.Name != nil {
		newName := strings.TrimSpace(*input.Name)
		if newName != "" && !strings.EqualFold(newName, p.Name) {
			existing, err := s.repo.Find(s.db, FindOptions{Name: &newName, ExcludeID: &id, WorkspaceID: params.WorkspaceID})
			if err == nil && existing != nil {
				return nil, fmt.Errorf("%w: '%s'", ErrProjectAlreadyExists, newName)
			}
			p.Name = newName
		}
	}
	if input.Section != nil {
		sec := strings.TrimSpace(*input.Section)
		if err := s.resolveSection(sec, params.WorkspaceID); err != nil {
			return nil, err
		}
		p.Section = sec
	}
	if input.Plant != nil {
		pl := strings.TrimSpace(*input.Plant)
		if err := s.resolvePlant(pl, params.WorkspaceID); err != nil {
			return nil, err
		}
		p.Plant = pl
	}
	if input.ImplementationPlan != nil {
		if *input.ImplementationPlan != "" {
			t, err := time.Parse("2006-01-02", *input.ImplementationPlan)
			if err == nil {
				p.ImplementationPlan = &t
			}
		} else {
			p.ImplementationPlan = nil
		}
	}
	if input.Budget != nil {
		b, _ := strconv.ParseInt(*input.Budget, 10, 64)
		p.Budget = b
	}
	if input.Note != nil {
		p.Note = *input.Note
	}
	if input.Status != nil {
		p.Status = domain.ProjectStatus(*input.Status)
	}
	if input.ProgressPPT != nil {
		p.ProgressPPT = *input.ProgressPPT
	}
	if input.ProgressDrawing != nil {
		p.ProgressDrawing = *input.ProgressDrawing
	}
	if input.ProgressRAB != nil {
		p.ProgressRAB = *input.ProgressRAB
	}
	if input.ProgressVendor != nil {
		p.ProgressVendor = *input.ProgressVendor
	}
	if input.ProgressSPB != nil {
		p.ProgressSPB = *input.ProgressSPB
	}
	if input.ProgressPR != nil {
		p.ProgressPR = *input.ProgressPR
	}
	if input.ProgressRINGI != nil {
		p.ProgressRINGI = *input.ProgressRINGI
	}
	if input.ProgressPO != nil {
		p.ProgressPO = *input.ProgressPO
	}
	if input.ProgressConstruction != nil {
		p.ProgressConstruction = *input.ProgressConstruction
	}
	if input.ProgressBAST != nil {
		p.ProgressBAST = *input.ProgressBAST
	}

	if err := s.repo.Update(s.db, p); err != nil {
		return nil, err
	}

	res := toUpdateRes(p)
	return &res, nil
}

type DeleteParams struct {
	WorkspaceID uint
	ID          uint
}

func (s *Service) Delete(params DeleteParams) (*DeleteRes, error) {
	deleted, err := s.repo.Delete(s.db, params.ID, params.WorkspaceID)
	if err != nil {
		return nil, err
	}
	if !deleted {
		return nil, ErrProjectNotFound
	}
	res := toDeleteRes()
	return &res, nil
}

package project

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"musashi/backend/internal/crud"
	"musashi/backend/internal/domain"
	"musashi/backend/internal/feature/projectplant"
	"musashi/backend/internal/feature/projectsection"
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

func (s *Service) resolveSection(code string) error {
	if code == "" {
		return ErrSectionNotFound
	}
	section, err := s.sections.Find(s.db, projectsection.FindOptions{Code: &code})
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

func (s *Service) resolvePlant(code string) error {
	if code == "" {
		return ErrPlantNotFound
	}
	plant, err := s.plants.Find(s.db, projectplant.FindOptions{Code: &code})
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
	Keyword    string
	Pagination *crud.PaginationParams
}

func (s *Service) List(params ListParams) (*ListRes, error) {
	opts := ListOptions{
		Keyword: strings.TrimSpace(params.Keyword),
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
	ID uint
}

func (s *Service) Get(params GetParams) (*GetRes, error) {
	p, err := s.repo.Find(s.db, FindOptions{ID: &params.ID})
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
	Body CreateReq
}

func (s *Service) Create(params CreateParams) (*CreateRes, error) {
	input := params.Body
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, ErrProjectNameRequired
	}

	existing, err := s.repo.Find(s.db, FindOptions{Name: &name})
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
	if err := s.resolveSection(sec); err != nil {
		return nil, err
	}

	pl := strings.TrimSpace(input.Plant)
	if err := s.resolvePlant(pl); err != nil {
		return nil, err
	}

	p := domain.Project{
		Name:                 name,
		Section:              sec,
		Plant:                pl,
		ImplementationPlan:   planDate,
		Budget:               budgetVal,
		Note:                 input.Note,
		Status:               domain.ProjectStatusPlanning,
		ProgressPPT:          parseProgress(input.ProgressPPT),
		ProgressDrawing:      parseProgress(input.ProgressDrawing),
		ProgressRAB:          parseProgress(input.ProgressRAB),
		ProgressVendor:       parseProgress(input.ProgressVendor),
		ProgressSPB:          parseProgress(input.ProgressSPB),
		ProgressPR:           parseProgress(input.ProgressPR),
		ProgressRINGI:        parseProgress(input.ProgressRINGI),
		ProgressPO:           parseProgress(input.ProgressPO),
		ProgressConstruction: parseProgress(input.ProgressConstruction),
		ProgressBAST:         parseProgress(input.ProgressBAST),
	}

	if err := s.repo.Create(s.db, &p); err != nil {
		return nil, err
	}

	res := toCreateRes(&p)
	return &res, nil
}

type UpdateParams struct {
	ID   uint
	Body UpdateReq
}

func (s *Service) Update(params UpdateParams) (*UpdateRes, error) {
	id := params.ID
	input := params.Body
	p, err := s.repo.Find(s.db, FindOptions{ID: &id})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrProjectNotFound
		}
		return nil, err
	}

	if input.Name != nil {
		newName := strings.TrimSpace(*input.Name)
		if newName != "" && !strings.EqualFold(newName, p.Name) {
			existing, err := s.repo.Find(s.db, FindOptions{Name: &newName, ExcludeID: &id})
			if err == nil && existing != nil {
				return nil, fmt.Errorf("%w: '%s'", ErrProjectAlreadyExists, newName)
			}
			p.Name = newName
		}
	}
	if input.Section != nil {
		sec := strings.TrimSpace(*input.Section)
		if err := s.resolveSection(sec); err != nil {
			return nil, err
		}
		p.Section = sec
	}
	if input.Plant != nil {
		pl := strings.TrimSpace(*input.Plant)
		if err := s.resolvePlant(pl); err != nil {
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
		p.ProgressPPT = domain.ProgressStatus(*input.ProgressPPT)
	}
	if input.ProgressDrawing != nil {
		p.ProgressDrawing = domain.ProgressStatus(*input.ProgressDrawing)
	}
	if input.ProgressRAB != nil {
		p.ProgressRAB = domain.ProgressStatus(*input.ProgressRAB)
	}
	if input.ProgressVendor != nil {
		p.ProgressVendor = domain.ProgressStatus(*input.ProgressVendor)
	}
	if input.ProgressSPB != nil {
		p.ProgressSPB = domain.ProgressStatus(*input.ProgressSPB)
	}
	if input.ProgressPR != nil {
		p.ProgressPR = domain.ProgressStatus(*input.ProgressPR)
	}
	if input.ProgressRINGI != nil {
		p.ProgressRINGI = domain.ProgressStatus(*input.ProgressRINGI)
	}
	if input.ProgressPO != nil {
		p.ProgressPO = domain.ProgressStatus(*input.ProgressPO)
	}
	if input.ProgressConstruction != nil {
		p.ProgressConstruction = domain.ProgressStatus(*input.ProgressConstruction)
	}
	if input.ProgressBAST != nil {
		p.ProgressBAST = domain.ProgressStatus(*input.ProgressBAST)
	}

	if err := s.repo.Update(s.db, p); err != nil {
		return nil, err
	}

	res := toUpdateRes(p)
	return &res, nil
}

type DeleteParams struct {
	ID uint
}

func (s *Service) Delete(params DeleteParams) (*DeleteRes, error) {
	deleted, err := s.repo.Delete(s.db, params.ID)
	if err != nil {
		return nil, err
	}
	if !deleted {
		return nil, ErrProjectNotFound
	}
	res := toDeleteRes()
	return &res, nil
}

func parseProgress(val string) domain.ProgressStatus {
	if strings.EqualFold(val, "done") {
		return domain.ProgressDone
	}
	return domain.ProgressPending
}

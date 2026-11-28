package project

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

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

type Service interface {
	List(q string, page, perPage int) ([]ProjectDTO, int64, error)
	Get(id uint) (*ProjectDTO, error)
	Create(input CreateProjectInput) (*ProjectDTO, error)
	Update(id uint, input UpdateProjectInput) (*ProjectDTO, error)
	Delete(id uint) error
}

type SectionRepository interface {
	Find(db *gorm.DB, opts projectsection.FindOptions) (*domain.ProjectSectionRecord, error)
}

type PlantRepository interface {
	Find(db *gorm.DB, opts projectplant.FindOptions) (*domain.ProjectPlantRecord, error)
}

type service struct {
	db       *gorm.DB
	repo     Repository
	sections SectionRepository
	plants   PlantRepository
}

func NewService(db *gorm.DB, repo Repository, sections SectionRepository, plants PlantRepository) Service {
	return &service{db: db, repo: repo, sections: sections, plants: plants}
}

func (s *service) resolveSection(code string) error {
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

func (s *service) resolvePlant(code string) error {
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

func (s *service) List(q string, page, perPage int) ([]ProjectDTO, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 25
	}

	opts := ListOptions{
		Keyword: strings.TrimSpace(q),
		Page:    page,
		PerPage: perPage,
	}
	projects, err := s.repo.List(s.db, opts)
	if err != nil {
		return nil, 0, err
	}
	total, err := s.repo.Count(s.db, opts)
	if err != nil {
		return nil, 0, err
	}

	data := make([]ProjectDTO, len(projects))
	for i := range projects {
		data[i] = toDTO(&projects[i])
	}
	return data, total, nil
}

func (s *service) Get(id uint) (*ProjectDTO, error) {
	p, err := s.repo.Find(s.db, FindOptions{ID: &id})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrProjectNotFound
		}
		return nil, err
	}
	dto := toDTO(p)
	return &dto, nil
}

func (s *service) Create(input CreateProjectInput) (*ProjectDTO, error) {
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

	dto := toDTO(&p)
	return &dto, nil
}

func (s *service) Update(id uint, input UpdateProjectInput) (*ProjectDTO, error) {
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

	dto := toDTO(p)
	return &dto, nil
}

func (s *service) Delete(id uint) error {
	deleted, err := s.repo.Delete(s.db, id)
	if err != nil {
		return err
	}
	if !deleted {
		return ErrProjectNotFound
	}
	return nil
}

func parseProgress(val string) domain.ProgressStatus {
	if strings.EqualFold(val, "done") {
		return domain.ProgressDone
	}
	return domain.ProgressPending
}

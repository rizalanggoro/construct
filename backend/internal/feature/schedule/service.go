package schedule

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"construct/backend/internal/domain"
	"construct/backend/utils"
)

var (
	ErrScheduleNotFound = errors.New("schedule not found")
	ErrRequiredFields   = errors.New("work item, start date, and end date are required")
	ErrInvalidDate      = errors.New("start date and end date must be YYYY-MM-DD")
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

func calcDuration(start, end time.Time) int {
	days := int(end.Sub(start).Hours()/24) + 1
	if days < 1 {
		return 1
	}
	return days
}

type ListByProjectParams struct {
	WorkspaceID uint
	ProjectID   uint
}

func (s *Service) ListByProject(params ListByProjectParams) ([]ScheduleDTO, error) {
	schedules, err := s.repo.List(s.db, ListOptions{
		WorkspaceID: params.WorkspaceID,
		ProjectID:   params.ProjectID,
	})
	if err != nil {
		return nil, err
	}

	data := make([]ScheduleDTO, len(schedules))
	for i := range schedules {
		data[i] = toDTO(&schedules[i])
	}
	return data, nil
}

type CreateParams struct {
	WorkspaceID uint
	ProjectID   uint
	Body        CreateScheduleInput
}

func (s *Service) Create(params CreateParams) (*ScheduleDTO, error) {
	projectID := params.ProjectID
	input := params.Body

	if strings.TrimSpace(input.WorkItem) == "" || input.StartDate == "" || input.EndDate == "" {
		return nil, ErrRequiredFields
	}

	start, err := time.Parse("2006-01-02", input.StartDate)
	if err != nil {
		return nil, ErrInvalidDate
	}
	end, err := time.Parse("2006-01-02", input.EndDate)
	if err != nil {
		return nil, ErrInvalidDate
	}

	duration := calcDuration(start, end)
	weight, _ := strconv.ParseFloat(input.Weight, 64)
	progress, _ := strconv.ParseFloat(input.Progress, 64)

	status := domain.SchedulePlanning
	if input.Status != "" {
		status = domain.ScheduleStatus(input.Status)
	}

	code := strings.TrimSpace(input.Code)
	if code == "" {
		code = utils.GenerateCode("SCH", func(candidate string) bool {
			existing, err := s.repo.Find(s.db, FindOptions{WorkspaceID: params.WorkspaceID, Code: &candidate})
			return err == nil && existing != nil
		})
	}

	sched := domain.Schedule{
		WorkspaceID: params.WorkspaceID,
		ProjectID:   projectID,
		Code:        code,
		WorkItem:    strings.TrimSpace(input.WorkItem),
		StartDate:   start,
		EndDate:     end,
		Duration:    duration,
		Weight:      weight,
		Progress:    progress,
		Status:      status,
	}

	if err := s.repo.Create(s.db, &sched); err != nil {
		return nil, err
	}

	dto := toDTO(&sched)
	return &dto, nil
}

type UpdateParams struct {
	WorkspaceID uint
	ID          uint
	Body        UpdateScheduleInput
}

func (s *Service) Update(params UpdateParams) (*ScheduleDTO, error) {
	id := params.ID
	input := params.Body

	sched, err := s.repo.Find(s.db, FindOptions{WorkspaceID: params.WorkspaceID, ID: &id})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrScheduleNotFound
		}
		return nil, err
	}

	if input.Code != nil {
		if code := strings.TrimSpace(*input.Code); code != "" {
			sched.Code = code
		}
	}
	if input.WorkItem != nil {
		sched.WorkItem = strings.TrimSpace(*input.WorkItem)
	}
	if input.StartDate != nil {
		t, err := time.Parse("2006-01-02", *input.StartDate)
		if err == nil {
			sched.StartDate = t
		}
	}
	if input.EndDate != nil {
		t, err := time.Parse("2006-01-02", *input.EndDate)
		if err == nil {
			sched.EndDate = t
		}
	}
	sched.Duration = calcDuration(sched.StartDate, sched.EndDate)

	if input.Weight != nil {
		w, _ := strconv.ParseFloat(*input.Weight, 64)
		sched.Weight = w
	}
	if input.Progress != nil {
		p, _ := strconv.ParseFloat(*input.Progress, 64)
		sched.Progress = p
	}
	if input.Status != nil {
		sched.Status = domain.ScheduleStatus(*input.Status)
	}

	if err := s.repo.Update(s.db, sched); err != nil {
		return nil, err
	}

	dto := toDTO(sched)
	return &dto, nil
}

type DeleteParams struct {
	WorkspaceID uint
	ID          uint
}

func (s *Service) Delete(params DeleteParams) error {
	id := params.ID

	deleted, err := s.repo.Delete(s.db, id, params.WorkspaceID)
	if err != nil {
		return err
	}
	if !deleted {
		return ErrScheduleNotFound
	}
	return nil
}

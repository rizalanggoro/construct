package boq

import (
	"strings"

	"gorm.io/gorm"

	"musashi/backend/internal/domain"
	"musashi/backend/utils"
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

func calculateStatuses(p domain.Project, counts ProjectCounts) (string, string) {
	volumeStatus := "empty"
	if counts.BoqCount > 0 {
		if counts.VolCount == 0 {
			volumeStatus = "empty"
		} else if counts.VolCount < counts.BoqCount {
			volumeStatus = "partial"
		} else {
			volumeStatus = "complete"
		}
	}

	rabStatus := "empty"
	if counts.RabCount > 0 {
		if counts.BoqCount > 0 && counts.RabCount < counts.BoqCount {
			rabStatus = "partial"
		} else {
			rabStatus = "complete"
		}
	}

	return volumeStatus, rabStatus
}

type ListSummaryParams struct {
	Keyword string
}

func (s *Service) ListSummary(params ListSummaryParams) ([]BoqProjectSummaryDTO, error) {
	projects, err := s.repo.ListProjects(s.db, strings.TrimSpace(params.Keyword))
	if err != nil {
		return nil, err
	}

	results := make([]BoqProjectSummaryDTO, len(projects))
	for i, p := range projects {
		counts, err := s.repo.GetProjectCounts(s.db, p.ID)
		if err != nil {
			return nil, err
		}

		volStatus, rabStatus := calculateStatuses(p, counts)

		results[i] = BoqProjectSummaryDTO{
			ID:           utils.FormatID(p.ID),
			Name:         p.Name,
			Section:      p.Section,
			Plant:        p.Plant,
			VolumeStatus: volStatus,
			RabStatus:    rabStatus,
		}
	}

	return results, nil
}

type GetProjectBoqParams struct {
	ProjectID uint
}

func (s *Service) GetProjectBoq(params GetProjectBoqParams) ([]BoqItemDTO, error) {
	items, err := s.repo.GetBoqItems(s.db, params.ProjectID)
	if err != nil {
		return nil, err
	}

	data := make([]BoqItemDTO, len(items))
	for i := range items {
		data[i] = toItemDTO(&items[i])
	}
	return data, nil
}

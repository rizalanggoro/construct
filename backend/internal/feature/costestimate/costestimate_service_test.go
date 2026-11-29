package costestimate

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"musashi/backend/internal/domain"
)

type mockCostEstimateRepo struct {
	getProjectFn  func(db *gorm.DB, projectID uint) (*domain.Project, error)
	getTotalRabFn func(db *gorm.DB, projectID uint) (int64, error)
}

func (m *mockCostEstimateRepo) GetProject(db *gorm.DB, projectID uint) (*domain.Project, error) {
	if m.getProjectFn != nil {
		return m.getProjectFn(db, projectID)
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *mockCostEstimateRepo) GetTotalRab(db *gorm.DB, projectID uint) (int64, error) {
	if m.getTotalRabFn != nil {
		return m.getTotalRabFn(db, projectID)
	}
	return 0, nil
}

func TestCostEstimateService(t *testing.T) {
	t.Run("project not found", func(t *testing.T) {
		svc := NewService(nil, &mockCostEstimateRepo{})
		_, err := svc.GetSummary(GetSummaryParams{ProjectID: 99})
		if !errors.Is(err, ErrProjectNotFound) {
			t.Fatalf("expected ErrProjectNotFound, got %v", err)
		}
	})

	t.Run("summary with SPB pending", func(t *testing.T) {
		repo := &mockCostEstimateRepo{
			getProjectFn: func(db *gorm.DB, projectID uint) (*domain.Project, error) {
				return &domain.Project{
					ID:          1,
					Budget:      1000000,
					ProgressSPB: domain.ProgressPending,
				}, nil
			},
			getTotalRabFn: func(db *gorm.DB, projectID uint) (int64, error) {
				return 800000, nil
			},
		}
		svc := NewService(nil, repo)
		summary, err := svc.GetSummary(GetSummaryParams{ProjectID: 1})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if summary.Budget != "1000000" || summary.Rab != "800000" || summary.Spb != "0" || summary.Variance != "200000" || summary.Sisa != "1000000" {
			t.Fatalf("unexpected summary values: %+v", summary)
		}
	})

	t.Run("summary with SPB done", func(t *testing.T) {
		repo := &mockCostEstimateRepo{
			getProjectFn: func(db *gorm.DB, projectID uint) (*domain.Project, error) {
				return &domain.Project{
					ID:          1,
					Budget:      1000000,
					ProgressSPB: domain.ProgressDone,
				}, nil
			},
			getTotalRabFn: func(db *gorm.DB, projectID uint) (int64, error) {
				return 850000, nil
			},
		}
		svc := NewService(nil, repo)
		summary, err := svc.GetSummary(GetSummaryParams{ProjectID: 1})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if summary.Spb != "850000" || summary.Sisa != "150000" {
			t.Fatalf("unexpected summary for SPB done: %+v", summary)
		}
	})
}

func TestCostEstimateHandler(t *testing.T) {
	repo := &mockCostEstimateRepo{
		getProjectFn: func(db *gorm.DB, projectID uint) (*domain.Project, error) {
			return &domain.Project{ID: 1, Budget: 500000}, nil
		},
	}
	svc := NewService(nil, repo)
	handler := NewHandler(svc)

	app := fiber.New()
	app.Get("/projects/:id/cost-estimate", handler.GetSummary)

	t.Run("HTTP GetSummary", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/projects/1/cost-estimate", nil)
		resp, err := app.Test(req)
		if err != nil || resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d, err: %v", resp.StatusCode, err)
		}
	})
}

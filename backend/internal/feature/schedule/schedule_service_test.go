package schedule

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"construct/backend/internal/domain"
)

type mockScheduleRepo struct {
	listFn   func(opts ListOptions) ([]domain.Schedule, error)
	findFn   func(opts FindOptions) (*domain.Schedule, error)
	createFn func(s *domain.Schedule) error
	updateFn func(s *domain.Schedule) error
	deleteFn func(id uint) (bool, error)
}

func (m *mockScheduleRepo) List(db *gorm.DB, opts ListOptions) ([]domain.Schedule, error) {
	if m.listFn != nil {
		return m.listFn(opts)
	}
	return nil, nil
}

func (m *mockScheduleRepo) Find(db *gorm.DB, opts FindOptions) (*domain.Schedule, error) {
	if m.findFn != nil {
		return m.findFn(opts)
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *mockScheduleRepo) Create(db *gorm.DB, s *domain.Schedule) error {
	if m.createFn != nil {
		return m.createFn(s)
	}
	s.ID = 1
	return nil
}

func (m *mockScheduleRepo) Update(db *gorm.DB, s *domain.Schedule) error {
	if m.updateFn != nil {
		return m.updateFn(s)
	}
	return nil
}

func (m *mockScheduleRepo) Delete(db *gorm.DB, id uint, _ uint) (bool, error) {
	if m.deleteFn != nil {
		return m.deleteFn(id)
	}
	return true, nil
}

func TestScheduleService(t *testing.T) {
	start := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 6, 5, 0, 0, 0, 0, time.UTC)

	t.Run("ListByProject", func(t *testing.T) {
		repo := &mockScheduleRepo{
			listFn: func(opts ListOptions) ([]domain.Schedule, error) {
				return []domain.Schedule{
					{ID: 1, ProjectID: opts.ProjectID, Code: "SCH-01", WorkItem: "Pekerjaan 1", StartDate: start, EndDate: end, Duration: 5},
				}, nil
			},
		}
		svc := NewService(nil, repo)
		list, err := svc.ListByProject(ListByProjectParams{ProjectID: 1})
		if err != nil || len(list) != 1 || list[0].Code != "SCH-01" {
			t.Fatalf("unexpected list: %v, list: %+v", err, list)
		}
	})

	t.Run("Create_EmptyCode_GeneratesCode", func(t *testing.T) {
		svc := NewService(nil, &mockScheduleRepo{})

		created, err := svc.Create(CreateParams{
			ProjectID: 1,
			Body: CreateScheduleInput{
				WorkItem:  "Galian",
				StartDate: "2026-06-01",
				EndDate:   "2026-06-05",
			},
		})

		if err != nil || created.Code != "SCH-001" {
			t.Fatalf("expected generated code SCH-001, got %+v, err: %v", created, err)
		}
	})

	t.Run("Create_MissingWorkItem_ReturnsError", func(t *testing.T) {
		svc := NewService(nil, &mockScheduleRepo{})

		_, err := svc.Create(CreateParams{
			ProjectID: 1,
			Body: CreateScheduleInput{
				StartDate: "2026-06-01",
				EndDate:   "2026-06-05",
			},
		})

		if !errors.Is(err, ErrRequiredFields) {
			t.Fatalf("expected ErrRequiredFields, got %v", err)
		}
	})

	t.Run("Create_InvalidDate_ReturnsError", func(t *testing.T) {
		svc := NewService(nil, &mockScheduleRepo{})

		_, err := svc.Create(CreateParams{
			ProjectID: 1,
			Body: CreateScheduleInput{
				Code:      "SCH-01",
				WorkItem:  "Galian",
				StartDate: "invalid-date",
				EndDate:   "2026-06-05",
			},
		})

		if !errors.Is(err, ErrInvalidDate) {
			t.Fatalf("expected ErrInvalidDate, got %v", err)
		}
	})

	t.Run("Create_ValidInput_Succeeds", func(t *testing.T) {
		svc := NewService(nil, &mockScheduleRepo{})

		created, err := svc.Create(CreateParams{
			ProjectID: 1,
			Body: CreateScheduleInput{
				Code:      "SCH-01",
				WorkItem:  "Galian",
				StartDate: "2026-06-01",
				EndDate:   "2026-06-05",
				Weight:    "10.5",
				Progress:  "20",
			},
		})

		if err != nil || created.Duration != 5 {
			t.Fatalf("unexpected create result: %v, created: %+v", err, created)
		}
	})

	t.Run("Update not found and success", func(t *testing.T) {
		repo := &mockScheduleRepo{
			findFn: func(opts FindOptions) (*domain.Schedule, error) {
				if opts.ID != nil && *opts.ID == 1 {
					return &domain.Schedule{ID: 1, ProjectID: 10, Code: "OLD", WorkItem: "Old Item", StartDate: start, EndDate: end, Duration: 5}, nil
				}
				return nil, gorm.ErrRecordNotFound
			},
		}
		svc := NewService(nil, repo)

		// Not found
		_, err := svc.Update(UpdateParams{
			ID:   99,
			Body: UpdateScheduleInput{},
		})
		if !errors.Is(err, ErrScheduleNotFound) {
			t.Fatalf("expected ErrScheduleNotFound, got %v", err)
		}

		// Success
		newCode := "NEW-01"
		newWork := "New Item"
		updated, err := svc.Update(UpdateParams{
			ID: 1,
			Body: UpdateScheduleInput{
				Code:     &newCode,
				WorkItem: &newWork,
			},
		})
		if err != nil || updated.Code != "NEW-01" || updated.WorkItem != "New Item" {
			t.Fatalf("unexpected update result: %v, updated: %+v", err, updated)
		}
	})

	t.Run("Delete not found and success", func(t *testing.T) {
		repo := &mockScheduleRepo{
			deleteFn: func(id uint) (bool, error) {
				return id == 1, nil
			},
		}
		svc := NewService(nil, repo)

		if err := svc.Delete(DeleteParams{ID: 1}); err != nil {
			t.Fatalf("expected success, got %v", err)
		}
		if err := svc.Delete(DeleteParams{ID: 99}); !errors.Is(err, ErrScheduleNotFound) {
			t.Fatalf("expected ErrScheduleNotFound, got %v", err)
		}
	})
}

func TestScheduleHandler(t *testing.T) {
	start := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 6, 5, 0, 0, 0, 0, time.UTC)
	repo := &mockScheduleRepo{
		listFn: func(opts ListOptions) ([]domain.Schedule, error) {
			return []domain.Schedule{
				{ID: 1, ProjectID: opts.ProjectID, Code: "SCH-01", WorkItem: "Pondasi", StartDate: start, EndDate: end, Duration: 5},
			}, nil
		},
	}
	svc := NewService(nil, repo)
	handler := NewHandler(svc)

	app := fiber.New()
	app.Get("/projects/:id/schedules", handler.listByProject)
	app.Post("/projects/:id/schedules", handler.create)
	app.Put("/schedules/:id", handler.update)
	app.Delete("/schedules/:id", handler.delete)

	t.Run("HTTP ListByProject", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/projects/1/schedules", nil)
		resp, err := app.Test(req)
		if err != nil || resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d, err: %v", resp.StatusCode, err)
		}
	})

	t.Run("HTTP Create success", func(t *testing.T) {
		body := `{"code":"SCH-02","work_item":"Atap","start_date":"2026-06-01","end_date":"2026-06-10"}`
		req := httptest.NewRequest(http.MethodPost, "/projects/1/schedules", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil || resp.StatusCode != http.StatusCreated {
			t.Fatalf("expected 201, got %d, err: %v", resp.StatusCode, err)
		}
	})
}

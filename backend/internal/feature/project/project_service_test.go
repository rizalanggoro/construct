package project

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"musashi/backend/internal/crud"
	"musashi/backend/internal/domain"
	"musashi/backend/internal/feature/projectplant"
	"musashi/backend/internal/feature/projectsection"
)

type mockProjectRepo struct {
	listFn       func(q string, page, perPage int) ([]domain.Project, int64, error)
	findByIDFn   func(id uint) (*domain.Project, error)
	findByNameFn func(name string, excludeID *uint) (*domain.Project, error)
	createFn     func(p *domain.Project) error
	updateFn     func(p *domain.Project) error
	deleteFn     func(id uint) (bool, error)
	listTotal    int64
}

func (m *mockProjectRepo) List(_ *gorm.DB, opts ListOptions) ([]domain.Project, error) {
	if m.listFn != nil {
		items, total, err := m.listFn(opts.Keyword, opts.Page, opts.PerPage)
		m.listTotal = total
		return items, err
	}
	return nil, nil
}

func (m *mockProjectRepo) Count(_ *gorm.DB, _ ListOptions) (int64, error) {
	return m.listTotal, nil
}

func (m *mockProjectRepo) Find(_ *gorm.DB, opts FindOptions) (*domain.Project, error) {
	if opts.ID != nil {
		if m.findByIDFn != nil {
			return m.findByIDFn(*opts.ID)
		}
		return nil, gorm.ErrRecordNotFound
	}
	if opts.Name != nil && m.findByNameFn != nil {
		return m.findByNameFn(*opts.Name, opts.ExcludeID)
	}
	return nil, ErrFindRequiresIDOrName
}

func (m *mockProjectRepo) Create(_ *gorm.DB, p *domain.Project) error {
	if m.createFn != nil {
		return m.createFn(p)
	}
	p.ID = 1
	p.CreatedAt = time.Now()
	p.UpdatedAt = time.Now()
	return nil
}

func (m *mockProjectRepo) Update(_ *gorm.DB, p *domain.Project) error {
	if m.updateFn != nil {
		return m.updateFn(p)
	}
	p.UpdatedAt = time.Now()
	return nil
}

func (m *mockProjectRepo) Delete(_ *gorm.DB, id uint) (bool, error) {
	if m.deleteFn != nil {
		return m.deleteFn(id)
	}
	return true, nil
}

type mockSectionRepo struct {
	projectsection.Repository
	codes map[string]bool
}

func (m *mockSectionRepo) Find(_ *gorm.DB, opts projectsection.FindOptions) (*domain.ProjectSectionRecord, error) {
	code := ""
	if opts.Code != nil {
		code = *opts.Code
	}
	if m != nil && m.codes[strings.ToLower(strings.TrimSpace(code))] {
		return &domain.ProjectSectionRecord{Code: code}, nil
	}
	return nil, gorm.ErrRecordNotFound
}

type mockPlantRepo struct {
	projectplant.Repository
	codes map[string]bool
}

func (m *mockPlantRepo) Find(_ *gorm.DB, opts projectplant.FindOptions) (*domain.ProjectPlantRecord, error) {
	code := ""
	if opts.Code != nil {
		code = *opts.Code
	}
	if m != nil && m.codes[strings.ToLower(strings.TrimSpace(code))] {
		return &domain.ProjectPlantRecord{Code: code}, nil
	}
	return nil, gorm.ErrRecordNotFound
}

func masterRepos() (projectsection.Repository, projectplant.Repository) {
	return &mockSectionRepo{codes: map[string]bool{
			"ga building": true,
			"ehs":         true,
			"wellfare":    true,
		}}, &mockPlantRepo{codes: map[string]bool{
			"cikarang": true,
			"karawang": true,
		}}
}

func TestProjectService(t *testing.T) {
	t.Run("List default pagination and query", func(t *testing.T) {
		repo := &mockProjectRepo{
			listFn: func(q string, page, perPage int) ([]domain.Project, int64, error) {
				if page != 1 || perPage != 25 {
					t.Errorf("expected page=1, perPage=25, got %d, %d", page, perPage)
				}
				return []domain.Project{
					{ID: 1, Name: "Proj 1"},
					{ID: 2, Name: "Proj 2"},
				}, 2, nil
			},
		}
		sections, plants := masterRepos()
		svc := NewService(nil, repo, sections, plants)
		list, total, err := svc.List(ListParams{Pagination: &crud.PaginationParams{}})
		if err != nil || total != 2 || len(list) != 2 {
			t.Fatalf("unexpected list result: %v, total: %d", err, total)
		}
	})

	t.Run("List without pagination", func(t *testing.T) {
		repo := &mockProjectRepo{
			listFn: func(_ string, page, perPage int) ([]domain.Project, int64, error) {
				if page != 0 || perPage != 0 {
					t.Errorf("expected no pagination, got page=%d, perPage=%d", page, perPage)
				}
				return []domain.Project{{ID: 1, Name: "Proj 1"}}, 1, nil
			},
		}
		sections, plants := masterRepos()
		svc := NewService(nil, repo, sections, plants)
		list, total, err := svc.List(ListParams{Keyword: "Proj", Pagination: nil})
		if err != nil || total != 1 || len(list) != 1 {
			t.Fatalf("unexpected list result: %v, total: %d", err, total)
		}
	})

	t.Run("Get found and not found", func(t *testing.T) {
		repo := &mockProjectRepo{
			findByIDFn: func(id uint) (*domain.Project, error) {
				if id == 1 {
					return &domain.Project{ID: 1, Name: "Proj 1"}, nil
				}
				return nil, gorm.ErrRecordNotFound
			},
		}
		sections, plants := masterRepos()
		svc := NewService(nil, repo, sections, plants)

		got, err := svc.Get(GetParams{ID: 1})
		if err != nil || got.Name != "Proj 1" {
			t.Fatalf("unexpected get: %v, got: %+v", err, got)
		}

		_, err = svc.Get(GetParams{ID: 999})
		if !errors.Is(err, ErrProjectNotFound) {
			t.Fatalf("expected ErrProjectNotFound, got %v", err)
		}
	})

	t.Run("Create validation & duplicate check", func(t *testing.T) {
		repo := &mockProjectRepo{
			findByNameFn: func(name string, excludeID *uint) (*domain.Project, error) {
				if name == "Duplicate" {
					return &domain.Project{ID: 2, Name: "Duplicate"}, nil
				}
				return nil, gorm.ErrRecordNotFound
			},
		}
		sections, plants := masterRepos()
		svc := NewService(nil, repo, sections, plants)

		// Empty name
		_, err := svc.Create(CreateParams{Body: CreateProjectInput{Name: "   "}})
		if !errors.Is(err, ErrProjectNameRequired) {
			t.Fatalf("expected ErrProjectNameRequired, got %v", err)
		}

		// Duplicate name
		_, err = svc.Create(CreateParams{Body: CreateProjectInput{Name: "Duplicate"}})
		if !errors.Is(err, ErrProjectAlreadyExists) {
			t.Fatalf("expected ErrProjectAlreadyExists, got %v", err)
		}

		// Invalid section
		_, err = svc.Create(CreateParams{Body: CreateProjectInput{Name: "New Proj", Section: "InvalidSec"}})
		if !errors.Is(err, ErrSectionNotFound) {
			t.Fatalf("expected ErrSectionNotFound, got %v", err)
		}

		// Invalid plant
		_, err = svc.Create(CreateParams{Body: CreateProjectInput{Name: "New Proj", Section: "GA Building", Plant: "InvalidPlant"}})
		if !errors.Is(err, ErrPlantNotFound) {
			t.Fatalf("expected ErrPlantNotFound, got %v", err)
		}

		// Success
		plan := "2026-06-01"
		created, err := svc.Create(CreateParams{
			Body: CreateProjectInput{
				Name:               "New Project",
				Section:            "GA Building",
				Plant:              "Cikarang",
				Budget:             "1000000",
				ImplementationPlan: &plan,
			},
		})
		if err != nil || created.Name != "New Project" {
			t.Fatalf("unexpected error creating project: %v", err)
		}
	})

	t.Run("Update not found & duplicate name", func(t *testing.T) {
		repo := &mockProjectRepo{
			findByIDFn: func(id uint) (*domain.Project, error) {
				if id == 1 {
					return &domain.Project{ID: 1, Name: "Original"}, nil
				}
				return nil, gorm.ErrRecordNotFound
			},
			findByNameFn: func(name string, excludeID *uint) (*domain.Project, error) {
				if name == "Existing Other" {
					return &domain.Project{ID: 2, Name: "Existing Other"}, nil
				}
				return nil, gorm.ErrRecordNotFound
			},
		}
		sections, plants := masterRepos()
		svc := NewService(nil, repo, sections, plants)

		// Not found
		_, err := svc.Update(UpdateParams{ID: 99, Body: UpdateProjectInput{Name: strPtr("New")}})
		if !errors.Is(err, ErrProjectNotFound) {
			t.Fatalf("expected ErrProjectNotFound, got %v", err)
		}

		// Duplicate name
		_, err = svc.Update(UpdateParams{ID: 1, Body: UpdateProjectInput{Name: strPtr("Existing Other")}})
		if !errors.Is(err, ErrProjectAlreadyExists) {
			t.Fatalf("expected ErrProjectAlreadyExists, got %v", err)
		}

		// Invalid section update
		_, err = svc.Update(UpdateParams{ID: 1, Body: UpdateProjectInput{Section: strPtr("Wrong")}})
		if !errors.Is(err, ErrSectionNotFound) {
			t.Fatalf("expected ErrSectionNotFound, got %v", err)
		}

		// Invalid plant update
		_, err = svc.Update(UpdateParams{ID: 1, Body: UpdateProjectInput{Plant: strPtr("Wrong")}})
		if !errors.Is(err, ErrPlantNotFound) {
			t.Fatalf("expected ErrPlantNotFound, got %v", err)
		}

		// Success update
		updated, err := svc.Update(UpdateParams{
			ID: 1,
			Body: UpdateProjectInput{
				Name:        strPtr("Updated Name"),
				Section:     strPtr("EHS"),
				Plant:       strPtr("Karawang"),
				Budget:      strPtr("2000000"),
				ProgressSPB: strPtr("done"),
				Status:      strPtr("on_going"),
			},
		})
		if err != nil || updated.Name != "Updated Name" || updated.Section != "EHS" || updated.Plant != "Karawang" || updated.ProgressSPB != "done" {
			t.Fatalf("unexpected update error: %v", err)
		}
	})

	t.Run("Delete success & not found", func(t *testing.T) {
		repo := &mockProjectRepo{
			deleteFn: func(id uint) (bool, error) {
				return id == 1, nil
			},
		}
		sections, plants := masterRepos()
		svc := NewService(nil, repo, sections, plants)

		if err := svc.Delete(DeleteParams{ID: 1}); err != nil {
			t.Fatalf("expected success, got %v", err)
		}

		if err := svc.Delete(DeleteParams{ID: 99}); !errors.Is(err, ErrProjectNotFound) {
			t.Fatalf("expected ErrProjectNotFound, got %v", err)
		}
	})
}

func TestProjectHandler(t *testing.T) {
	repo := &mockProjectRepo{
		listFn: func(q string, page, perPage int) ([]domain.Project, int64, error) {
			return []domain.Project{{ID: 1, Name: "Gedung A"}}, 1, nil
		},
		findByIDFn: func(id uint) (*domain.Project, error) {
			if id == 1 {
				return &domain.Project{ID: 1, Name: "Gedung A"}, nil
			}
			return nil, gorm.ErrRecordNotFound
		},
	}
	sections, plants := masterRepos()
	svc := NewService(nil, repo, sections, plants)
	handler := NewHandler(svc)

	app := fiber.New()
	app.Get("/projects", handler.List)
	app.Get("/projects/:id", handler.Get)
	app.Post("/projects", handler.Create)
	app.Put("/projects/:id", handler.Update)
	app.Delete("/projects/:id", handler.Delete)

	t.Run("HTTP List", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/projects?page=1&per_page=10", nil)
		resp, err := app.Test(req)
		if err != nil || resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d, err: %v", resp.StatusCode, err)
		}
	})

	t.Run("HTTP Get existing", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/projects/1", nil)
		resp, err := app.Test(req)
		if err != nil || resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d, err: %v", resp.StatusCode, err)
		}
	})

	t.Run("HTTP Get not found", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/projects/99", nil)
		resp, err := app.Test(req)
		if err != nil || resp.StatusCode != http.StatusNotFound {
			t.Fatalf("expected 404, got %d, err: %v", resp.StatusCode, err)
		}
	})

	t.Run("HTTP Create success", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/projects", strings.NewReader(`{"name":"New Proj","section":"GA Building","plant":"Cikarang"}`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil || resp.StatusCode != http.StatusCreated {
			t.Fatalf("expected 201, got %d, err: %v", resp.StatusCode, err)
		}
	})
}

func strPtr(s string) *string {
	return &s
}

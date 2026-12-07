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

	"construct/backend/internal/crud"
	"construct/backend/internal/domain"
	"construct/backend/internal/feature/projectplant"
	"construct/backend/internal/feature/projectsection"
)

type mockProjectRepo struct {
	listFn       func(q string, page, perPage int, workspaceID uint) ([]domain.Project, int64, error)
	findByIDFn   func(id uint, workspaceID uint) (*domain.Project, error)
	findByNameFn func(name string, excludeID *uint, workspaceID uint) (*domain.Project, error)
	createFn     func(p *domain.Project) error
	updateFn     func(p *domain.Project) error
	deleteFn     func(id uint, workspaceID uint) (bool, error)
	listTotal    int64
}

func (m *mockProjectRepo) List(_ *gorm.DB, opts ListOptions) ([]domain.Project, error) {
	if m.listFn != nil {
		items, total, err := m.listFn(opts.Keyword, opts.Page, opts.PerPage, opts.WorkspaceID)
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
			return m.findByIDFn(*opts.ID, opts.WorkspaceID)
		}
		return nil, gorm.ErrRecordNotFound
	}
	if opts.Name != nil && m.findByNameFn != nil {
		return m.findByNameFn(*opts.Name, opts.ExcludeID, opts.WorkspaceID)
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

func (m *mockProjectRepo) Delete(_ *gorm.DB, id uint, workspaceID uint) (bool, error) {
	if m.deleteFn != nil {
		return m.deleteFn(id, workspaceID)
	}
	return true, nil
}

type mockSectionRepo struct {
	projectsection.Repository
	codes map[string]bool
}

func (m *mockSectionRepo) Find(_ *gorm.DB, opts projectsection.FindOptions) (*domain.ProjectSectionRecord, error) {
	// Master data belongs to workspace 1; other tenants must not resolve it.
	if opts.WorkspaceID != 1 {
		return nil, gorm.ErrRecordNotFound
	}
	code := ""
	if opts.Code != nil {
		code = *opts.Code
	}
	if m != nil && m.codes[strings.ToLower(strings.TrimSpace(code))] {
		return &domain.ProjectSectionRecord{WorkspaceID: opts.WorkspaceID, Code: code}, nil
	}
	return nil, gorm.ErrRecordNotFound
}

type mockPlantRepo struct {
	projectplant.Repository
	codes map[string]bool
}

func (m *mockPlantRepo) Find(_ *gorm.DB, opts projectplant.FindOptions) (*domain.ProjectPlantRecord, error) {
	// Master data belongs to workspace 1; other tenants must not resolve it.
	if opts.WorkspaceID != 1 {
		return nil, gorm.ErrRecordNotFound
	}
	code := ""
	if opts.Code != nil {
		code = *opts.Code
	}
	if m != nil && m.codes[strings.ToLower(strings.TrimSpace(code))] {
		return &domain.ProjectPlantRecord{WorkspaceID: opts.WorkspaceID, Code: code}, nil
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
			listFn: func(q string, page, perPage int, workspaceID uint) ([]domain.Project, int64, error) {
				if page != 1 || perPage != 25 {
					t.Errorf("expected page=1, perPage=25, got %d, %d", page, perPage)
				}
				if workspaceID != 1 {
					t.Errorf("expected workspaceID=1, got %d", workspaceID)
				}
				return []domain.Project{
					{ID: 1, WorkspaceID: 1, Name: "Proj 1"},
					{ID: 2, WorkspaceID: 1, Name: "Proj 2"},
				}, 2, nil
			},
		}
		sections, plants := masterRepos()
		svc := NewService(nil, repo, sections, plants)
		res, err := svc.List(ListParams{WorkspaceID: 1, Pagination: &crud.PaginationParams{}})
		if err != nil || res.Total != 2 || len(res.Data) != 2 {
			t.Fatalf("unexpected list result: %v, total: %d", err, res.Total)
		}
	})

	t.Run("List without pagination", func(t *testing.T) {
		repo := &mockProjectRepo{
			listFn: func(_ string, page, perPage int, workspaceID uint) ([]domain.Project, int64, error) {
				if page != 0 || perPage != 0 {
					t.Errorf("expected no pagination, got page=%d, perPage=%d", page, perPage)
				}
				if workspaceID != 1 {
					t.Errorf("expected workspaceID=1, got %d", workspaceID)
				}
				return []domain.Project{{ID: 1, WorkspaceID: 1, Name: "Proj 1"}}, 1, nil
			},
		}
		sections, plants := masterRepos()
		svc := NewService(nil, repo, sections, plants)
		res, err := svc.List(ListParams{WorkspaceID: 1, Keyword: "Proj", Pagination: nil})
		if err != nil || res.Total != 1 || len(res.Data) != 1 {
			t.Fatalf("unexpected list result: %v, total: %d", err, res.Total)
		}
	})

	t.Run("Get found and not found", func(t *testing.T) {
		repo := &mockProjectRepo{
			findByIDFn: func(id uint, workspaceID uint) (*domain.Project, error) {
				if workspaceID != 1 {
					return nil, gorm.ErrRecordNotFound
				}
				if id == 1 {
					return &domain.Project{ID: 1, WorkspaceID: 1, Name: "Proj 1"}, nil
				}
				return nil, gorm.ErrRecordNotFound
			},
		}
		sections, plants := masterRepos()
		svc := NewService(nil, repo, sections, plants)

		got, err := svc.Get(GetParams{WorkspaceID: 1, ID: 1})
		if err != nil || got.Data.Name != "Proj 1" {
			t.Fatalf("unexpected get: %v, got: %+v", err, got)
		}

		_, err = svc.Get(GetParams{WorkspaceID: 1, ID: 999})
		if !errors.Is(err, ErrProjectNotFound) {
			t.Fatalf("expected ErrProjectNotFound, got %v", err)
		}
	})

	t.Run("Get other workspace row is invisible", func(t *testing.T) {
		repo := &mockProjectRepo{
			findByIDFn: func(id uint, workspaceID uint) (*domain.Project, error) {
				if id == 1 && workspaceID == 1 {
					return &domain.Project{ID: 1, WorkspaceID: 1, Name: "Proj 1"}, nil
				}
				return nil, gorm.ErrRecordNotFound
			},
		}
		sections, plants := masterRepos()
		svc := NewService(nil, repo, sections, plants)

		_, err := svc.Get(GetParams{WorkspaceID: 2, ID: 1})
		if !errors.Is(err, ErrProjectNotFound) {
			t.Fatalf("expected ErrProjectNotFound for workspace 2, got %v", err)
		}
	})

	t.Run("Create validation & duplicate check", func(t *testing.T) {
		repo := &mockProjectRepo{
			findByNameFn: func(name string, excludeID *uint, workspaceID uint) (*domain.Project, error) {
				if workspaceID != 1 {
					return nil, gorm.ErrRecordNotFound
				}
				if name == "Duplicate" {
					return &domain.Project{ID: 2, WorkspaceID: 1, Name: "Duplicate"}, nil
				}
				return nil, gorm.ErrRecordNotFound
			},
			createFn: func(p *domain.Project) error {
				if p.WorkspaceID != 1 {
					t.Errorf("expected created project workspaceID=1, got %d", p.WorkspaceID)
				}
				p.ID = 1
				return nil
			},
		}
		sections, plants := masterRepos()
		svc := NewService(nil, repo, sections, plants)

		// Empty name
		_, err := svc.Create(CreateParams{WorkspaceID: 1, Body: CreateReq{Name: "   "}})
		if !errors.Is(err, ErrProjectNameRequired) {
			t.Fatalf("expected ErrProjectNameRequired, got %v", err)
		}

		// Duplicate name
		_, err = svc.Create(CreateParams{WorkspaceID: 1, Body: CreateReq{Name: "Duplicate"}})
		if !errors.Is(err, ErrProjectAlreadyExists) {
			t.Fatalf("expected ErrProjectAlreadyExists, got %v", err)
		}

		// Invalid section
		_, err = svc.Create(CreateParams{WorkspaceID: 1, Body: CreateReq{Name: "New Proj", Section: "InvalidSec"}})
		if !errors.Is(err, ErrSectionNotFound) {
			t.Fatalf("expected ErrSectionNotFound, got %v", err)
		}

		// Invalid plant
		_, err = svc.Create(CreateParams{WorkspaceID: 1, Body: CreateReq{Name: "New Proj", Section: "GA Building", Plant: "InvalidPlant"}})
		if !errors.Is(err, ErrPlantNotFound) {
			t.Fatalf("expected ErrPlantNotFound, got %v", err)
		}

		// Section/plant from another workspace must not resolve.
		_, err = svc.Create(CreateParams{WorkspaceID: 2, Body: CreateReq{Name: "New Proj", Section: "GA Building", Plant: "Cikarang"}})
		if !errors.Is(err, ErrSectionNotFound) {
			t.Fatalf("expected ErrSectionNotFound for workspace 2, got %v", err)
		}

		// Success
		plan := "2026-06-01"
		created, err := svc.Create(CreateParams{
			WorkspaceID: 1,
			Body: CreateReq{
				Name:               "New Project",
				Section:            "GA Building",
				Plant:              "Cikarang",
				Budget:             "1000000",
				ImplementationPlan: &plan,
			},
		})
		if err != nil || created.Data.Name != "New Project" {
			t.Fatalf("unexpected error creating project: %v", err)
		}
	})

	t.Run("Update not found & duplicate name", func(t *testing.T) {
		repo := &mockProjectRepo{
			findByIDFn: func(id uint, workspaceID uint) (*domain.Project, error) {
				if workspaceID != 1 {
					return nil, gorm.ErrRecordNotFound
				}
				if id == 1 {
					return &domain.Project{ID: 1, WorkspaceID: 1, Name: "Original"}, nil
				}
				return nil, gorm.ErrRecordNotFound
			},
			findByNameFn: func(name string, excludeID *uint, workspaceID uint) (*domain.Project, error) {
				if workspaceID != 1 {
					return nil, gorm.ErrRecordNotFound
				}
				if name == "Existing Other" {
					return &domain.Project{ID: 2, WorkspaceID: 1, Name: "Existing Other"}, nil
				}
				return nil, gorm.ErrRecordNotFound
			},
			updateFn: func(p *domain.Project) error {
				if p.WorkspaceID != 1 {
					t.Errorf("expected updated project workspaceID=1, got %d", p.WorkspaceID)
				}
				return nil
			},
		}
		sections, plants := masterRepos()
		svc := NewService(nil, repo, sections, plants)

		// Not found
		_, err := svc.Update(UpdateParams{WorkspaceID: 1, ID: 99, Body: UpdateReq{Name: strPtr("New")}})
		if !errors.Is(err, ErrProjectNotFound) {
			t.Fatalf("expected ErrProjectNotFound, got %v", err)
		}

		// Other workspace cannot see the row.
		_, err = svc.Update(UpdateParams{WorkspaceID: 2, ID: 1, Body: UpdateReq{Name: strPtr("New")}})
		if !errors.Is(err, ErrProjectNotFound) {
			t.Fatalf("expected ErrProjectNotFound for workspace 2, got %v", err)
		}

		// Duplicate name
		_, err = svc.Update(UpdateParams{WorkspaceID: 1, ID: 1, Body: UpdateReq{Name: strPtr("Existing Other")}})
		if !errors.Is(err, ErrProjectAlreadyExists) {
			t.Fatalf("expected ErrProjectAlreadyExists, got %v", err)
		}

		// Invalid section update
		_, err = svc.Update(UpdateParams{WorkspaceID: 1, ID: 1, Body: UpdateReq{Section: strPtr("Wrong")}})
		if !errors.Is(err, ErrSectionNotFound) {
			t.Fatalf("expected ErrSectionNotFound, got %v", err)
		}

		// Invalid plant update
		_, err = svc.Update(UpdateParams{WorkspaceID: 1, ID: 1, Body: UpdateReq{Plant: strPtr("Wrong")}})
		if !errors.Is(err, ErrPlantNotFound) {
			t.Fatalf("expected ErrPlantNotFound, got %v", err)
		}

		// Success update
		updated, err := svc.Update(UpdateParams{
			WorkspaceID: 1,
			ID:          1,
			Body: UpdateReq{
				Name:        strPtr("Updated Name"),
				Section:     strPtr("EHS"),
				Plant:       strPtr("Karawang"),
				Budget:      strPtr("2000000"),
				ProgressSPB: boolPtr(true),
				Status:      strPtr("on_going"),
			},
		})
		if err != nil || updated.Data.Name != "Updated Name" || updated.Data.Section != "EHS" || updated.Data.Plant != "Karawang" || !updated.Data.ProgressSPB {
			t.Fatalf("unexpected update error: %v", err)
		}
	})

	t.Run("Delete success & not found", func(t *testing.T) {
		repo := &mockProjectRepo{
			deleteFn: func(id uint, workspaceID uint) (bool, error) {
				return id == 1 && workspaceID == 1, nil
			},
		}
		sections, plants := masterRepos()
		svc := NewService(nil, repo, sections, plants)

		if _, err := svc.Delete(DeleteParams{WorkspaceID: 1, ID: 1}); err != nil {
			t.Fatalf("expected success, got %v", err)
		}

		if _, err := svc.Delete(DeleteParams{WorkspaceID: 1, ID: 99}); !errors.Is(err, ErrProjectNotFound) {
			t.Fatalf("expected ErrProjectNotFound, got %v", err)
		}

		// A row in workspace 1 cannot be deleted through workspace 2.
		if _, err := svc.Delete(DeleteParams{WorkspaceID: 2, ID: 1}); !errors.Is(err, ErrProjectNotFound) {
			t.Fatalf("expected ErrProjectNotFound for workspace 2, got %v", err)
		}
	})
}

func TestProjectHandler(t *testing.T) {
	repo := &mockProjectRepo{
		listFn: func(q string, page, perPage int, workspaceID uint) ([]domain.Project, int64, error) {
			if workspaceID != 1 {
				return nil, 0, errors.New("unexpected workspace")
			}
			return []domain.Project{{ID: 1, WorkspaceID: 1, Name: "Gedung A"}}, 1, nil
		},
		findByIDFn: func(id uint, workspaceID uint) (*domain.Project, error) {
			if workspaceID != 1 {
				return nil, gorm.ErrRecordNotFound
			}
			if id == 1 {
				return &domain.Project{ID: 1, WorkspaceID: 1, Name: "Gedung A"}, nil
			}
			return nil, gorm.ErrRecordNotFound
		},
	}
	sections, plants := masterRepos()
	svc := NewService(nil, repo, sections, plants)
	handler := NewHandler(svc)

	app := fiber.New()
	app.Use(func(c fiber.Ctx) error {
		c.Locals("workspace_id", uint(1))
		return c.Next()
	})
	app.Get("/projects", handler.list)
	app.Get("/projects/:id", handler.get)
	app.Post("/projects", handler.create)
	app.Put("/projects/:id", handler.update)
	app.Delete("/projects/:id", handler.delete)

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

func boolPtr(v bool) *bool {
	return &v
}

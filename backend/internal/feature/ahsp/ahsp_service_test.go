package ahsp

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"construct/backend/internal/crud"
	"construct/backend/internal/domain"
)

type mockAhspRepo struct {
	listFn         func(q string) ([]domain.Ahsp, error)
	countFn        func(opts ListOptions) (int64, error)
	findByIDFn     func(id uint) (*domain.Ahsp, error)
	findByCodeFn   func(code string, excludeID *uint) (*domain.Ahsp, error)
	createFn       func(ahsp *domain.Ahsp) error
	createItemsFn  func(ahspID uint, items []domain.AhspItem) error
	updateFn       func(ahsp *domain.Ahsp) error
	replaceItemsFn func(ahspID uint, items []domain.AhspItem) error
	deleteFn       func(id uint) (bool, error)
}

func (m *mockAhspRepo) List(_ *gorm.DB, opts ListOptions) ([]domain.Ahsp, error) {
	if m.listFn != nil {
		return m.listFn(opts.Keyword)
	}
	return nil, nil
}

func (m *mockAhspRepo) Count(_ *gorm.DB, opts ListOptions) (int64, error) {
	if m.countFn != nil {
		return m.countFn(opts)
	}
	return 0, nil
}

func (m *mockAhspRepo) Find(_ *gorm.DB, opts FindOptions) (*domain.Ahsp, error) {
	if opts.ID != nil && m.findByIDFn != nil {
		return m.findByIDFn(*opts.ID)
	}
	if opts.Code != nil && m.findByCodeFn != nil {
		return m.findByCodeFn(*opts.Code, opts.ExcludeID)
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *mockAhspRepo) FindWithItems(_ *gorm.DB, id uint, _ uint) (*domain.Ahsp, error) {
	if m.findByIDFn != nil {
		return m.findByIDFn(id)
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *mockAhspRepo) Create(_ *gorm.DB, ahsp *domain.Ahsp) error {
	if m.createFn != nil {
		return m.createFn(ahsp)
	}
	ahsp.ID = 1
	return nil
}

func (m *mockAhspRepo) CreateItems(_ *gorm.DB, ahspID uint, items []domain.AhspItem) error {
	if m.createItemsFn != nil {
		return m.createItemsFn(ahspID, items)
	}
	return nil
}

func (m *mockAhspRepo) Update(_ *gorm.DB, ahsp *domain.Ahsp) error {
	if m.updateFn != nil {
		return m.updateFn(ahsp)
	}
	return nil
}

func (m *mockAhspRepo) ReplaceItems(_ *gorm.DB, ahspID uint, items []domain.AhspItem) error {
	if m.replaceItemsFn != nil {
		return m.replaceItemsFn(ahspID, items)
	}
	return nil
}

func (m *mockAhspRepo) Delete(_ *gorm.DB, id uint, _ uint) (bool, error) {
	if m.deleteFn != nil {
		return m.deleteFn(id)
	}
	return true, nil
}

func TestAhspService(t *testing.T) {
	t.Run("List", func(t *testing.T) {
		repo := &mockAhspRepo{
			listFn: func(q string) ([]domain.Ahsp, error) {
				return []domain.Ahsp{
					{ID: 1, Code: "AHSP-01", WorkItem: "Galian", Unit: "m3"},
				}, nil
			},
			countFn: func(opts ListOptions) (int64, error) {
				return 42, nil
			},
		}
		svc := NewService(nil, repo)
		res, err := svc.List(ListParams{
			Keyword:    "",
			Pagination: &crud.PaginationParams{Page: 2, PageSize: 10},
		})
		if err != nil || len(res.Data) != 1 || res.Data[0].Code != "AHSP-01" ||
			res.Total != 42 || res.Page != 2 || res.PageSize != 10 {
			t.Fatalf("unexpected list: %v, res: %+v", err, res)
		}
	})

	t.Run("Get found and not found", func(t *testing.T) {
		repo := &mockAhspRepo{
			findByIDFn: func(id uint) (*domain.Ahsp, error) {
				if id == 1 {
					return &domain.Ahsp{ID: 1, Code: "AHSP-01", WorkItem: "Galian", Unit: "m3"}, nil
				}
				return nil, gorm.ErrRecordNotFound
			},
		}
		svc := NewService(nil, repo)

		got, err := svc.Get(GetParams{ID: 1})
		if err != nil || got.Code != "AHSP-01" {
			t.Fatalf("unexpected get: %v, got: %+v", err, got)
		}

		_, err = svc.Get(GetParams{ID: 99})
		if !errors.Is(err, ErrAhspNotFound) {
			t.Fatalf("expected ErrAhspNotFound, got %v", err)
		}
	})

	t.Run("Create_EmptyCode_GeneratesCode", func(t *testing.T) {
		svc := NewService(nil, &mockAhspRepo{})

		created, err := svc.Create(CreateParams{Body: CreateAhspInput{WorkItem: "Item", Unit: "m3"}})

		if err != nil || created.Code != "AHSP-001" {
			t.Fatalf("expected generated code AHSP-001, got %+v, err: %v", created, err)
		}
	})

	t.Run("Create_MissingWorkItem_ReturnsError", func(t *testing.T) {
		svc := NewService(nil, &mockAhspRepo{})

		_, err := svc.Create(CreateParams{Body: CreateAhspInput{Code: "A", Unit: "m3"}})

		if !errors.Is(err, ErrRequiredFields) {
			t.Fatalf("expected ErrRequiredFields, got %v", err)
		}
	})

	t.Run("Create_DuplicateCode_ReturnsError", func(t *testing.T) {
		repo := &mockAhspRepo{
			findByCodeFn: func(code string, excludeID *uint) (*domain.Ahsp, error) {
				if code == "EXISTING" {
					return &domain.Ahsp{ID: 2, Code: "EXISTING"}, nil
				}
				return nil, gorm.ErrRecordNotFound
			},
		}
		svc := NewService(nil, repo)

		_, err := svc.Create(CreateParams{Body: CreateAhspInput{Code: "EXISTING", WorkItem: "Item", Unit: "m3"}})

		if !errors.Is(err, ErrCodeAlreadyExists) {
			t.Fatalf("expected ErrCodeAlreadyExists, got %v", err)
		}
	})

	t.Run("Update not found and duplicate code", func(t *testing.T) {
		repo := &mockAhspRepo{
			findByIDFn: func(id uint) (*domain.Ahsp, error) {
				if id == 1 {
					return &domain.Ahsp{ID: 1, Code: "AHSP-01"}, nil
				}
				return nil, gorm.ErrRecordNotFound
			},
			findByCodeFn: func(code string, excludeID *uint) (*domain.Ahsp, error) {
				if code == "DUP" {
					return &domain.Ahsp{ID: 2, Code: "DUP"}, nil
				}
				return nil, gorm.ErrRecordNotFound
			},
		}
		svc := NewService(nil, repo)

		// Not found
		_, err := svc.Update(UpdateParams{ID: 99, Body: CreateAhspInput{Code: "A", WorkItem: "B", Unit: "C"}})
		if !errors.Is(err, ErrAhspNotFound) {
			t.Fatalf("expected ErrAhspNotFound, got %v", err)
		}

		// Duplicate code
		_, err = svc.Update(UpdateParams{ID: 1, Body: CreateAhspInput{Code: "DUP", WorkItem: "B", Unit: "C"}})
		if !errors.Is(err, ErrCodeAlreadyExists) {
			t.Fatalf("expected ErrCodeAlreadyExists, got %v", err)
		}

		// Success update
		updated, err := svc.Update(UpdateParams{ID: 1, Body: CreateAhspInput{Code: "UPDATED", WorkItem: "Item 2", Unit: "m3"}})
		if err != nil || updated.Code != "UPDATED" {
			t.Fatalf("unexpected update: %v, updated: %+v", err, updated)
		}
	})

	t.Run("Delete not found and success", func(t *testing.T) {
		repo := &mockAhspRepo{
			deleteFn: func(id uint) (bool, error) {
				return id == 1, nil
			},
		}
		svc := NewService(nil, repo)

		if err := svc.Delete(DeleteParams{ID: 1}); err != nil {
			t.Fatalf("expected success, got %v", err)
		}
		if err := svc.Delete(DeleteParams{ID: 99}); !errors.Is(err, ErrAhspNotFound) {
			t.Fatalf("expected ErrAhspNotFound, got %v", err)
		}
	})
}

func TestAhspHandler(t *testing.T) {
	repo := &mockAhspRepo{
		listFn: func(q string) ([]domain.Ahsp, error) {
			return []domain.Ahsp{{ID: 1, Code: "AHSP-01", WorkItem: "Batu Kali", Unit: "m3"}}, nil
		},
		findByIDFn: func(id uint) (*domain.Ahsp, error) {
			if id == 1 {
				return &domain.Ahsp{ID: 1, Code: "AHSP-01", WorkItem: "Batu Kali", Unit: "m3"}, nil
			}
			return nil, gorm.ErrRecordNotFound
		},
	}
	svc := NewService(nil, repo)
	handler := NewHandler(svc)

	app := fiber.New()
	app.Get("/ahsps", handler.list)
	app.Get("/ahsps/:id", handler.get)
	app.Post("/ahsps", handler.create)
	app.Put("/ahsps/:id", handler.update)
	app.Delete("/ahsps/:id", handler.delete)

	t.Run("HTTP List", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/ahsps", nil)
		resp, err := app.Test(req)
		if err != nil || resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d, err: %v", resp.StatusCode, err)
		}
	})

	t.Run("HTTP Get", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/ahsps/1", nil)
		resp, err := app.Test(req)
		if err != nil || resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d, err: %v", resp.StatusCode, err)
		}
	})

	t.Run("HTTP Create success", func(t *testing.T) {
		body := `{"code":"AHSP-NEW","work_item":"Batu","unit":"m3","overhead_profit_pct":"10","items":[]}`
		req := httptest.NewRequest(http.MethodPost, "/ahsps", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil || resp.StatusCode != http.StatusCreated {
			t.Fatalf("expected 201, got %d, err: %v", resp.StatusCode, err)
		}
	})
}

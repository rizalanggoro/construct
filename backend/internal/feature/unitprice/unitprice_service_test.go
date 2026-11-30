package unitprice

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"musashi/backend/internal/crud"
	"musashi/backend/internal/domain"
	"musashi/backend/internal/feature/unitpricecategory"
)

type mockUnitPriceRepo struct {
	listFn           func(opts ListOptions) ([]domain.UnitPrice, error)
	countFn          func(opts ListOptions) (int64, error)
	findFn           func(opts FindOptions) (*domain.UnitPrice, error)
	countAhspUsageFn func(id uint) (int64, error)
	createFn         func(u *domain.UnitPrice) error
	updateFn         func(u *domain.UnitPrice) error
	deleteFn         func(id uint) (bool, error)
}

func (m *mockUnitPriceRepo) List(db *gorm.DB, opts ListOptions) ([]domain.UnitPrice, error) {
	if m.listFn != nil {
		return m.listFn(opts)
	}
	return nil, nil
}

func (m *mockUnitPriceRepo) Count(db *gorm.DB, opts ListOptions) (int64, error) {
	if m.countFn != nil {
		return m.countFn(opts)
	}
	return 0, nil
}

func (m *mockUnitPriceRepo) Find(db *gorm.DB, opts FindOptions) (*domain.UnitPrice, error) {
	if m.findFn != nil {
		return m.findFn(opts)
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *mockUnitPriceRepo) CountAhspUsage(db *gorm.DB, id uint) (int64, error) {
	if m.countAhspUsageFn != nil {
		return m.countAhspUsageFn(id)
	}
	return 0, nil
}

func (m *mockUnitPriceRepo) Create(db *gorm.DB, u *domain.UnitPrice) error {
	if m.createFn != nil {
		return m.createFn(u)
	}
	u.ID = 1
	return nil
}

func (m *mockUnitPriceRepo) Update(db *gorm.DB, u *domain.UnitPrice) error {
	if m.updateFn != nil {
		return m.updateFn(u)
	}
	return nil
}

func (m *mockUnitPriceRepo) Delete(db *gorm.DB, id uint) (bool, error) {
	if m.deleteFn != nil {
		return m.deleteFn(id)
	}
	return true, nil
}

type mockCategoryRepo struct {
	unitpricecategory.Repository
	categories map[string]*domain.UnitPriceCategoryRecord
}

func newMockCategoryRepo() *mockCategoryRepo {
	return &mockCategoryRepo{categories: map[string]*domain.UnitPriceCategoryRecord{
		"LABOR":     {Code: "LABOR", CodePrefix: "LBR"},
		"MATERIALS": {Code: "MATERIALS", CodePrefix: "MTR"},
	}}
}

func (m *mockCategoryRepo) Find(db *gorm.DB, opts unitpricecategory.FindOptions) (*domain.UnitPriceCategoryRecord, error) {
	if opts.Code == nil {
		return nil, unitpricecategory.ErrFindRequiresIDOrCode
	}
	if c, ok := m.categories[strings.ToUpper(strings.TrimSpace(*opts.Code))]; ok {
		return c, nil
	}
	return nil, gorm.ErrRecordNotFound
}

func TestUnitPriceService(t *testing.T) {
	t.Run("List", func(t *testing.T) {
		repo := &mockUnitPriceRepo{
			listFn: func(opts ListOptions) ([]domain.UnitPrice, error) {
				return []domain.UnitPrice{
					{ID: 1, Code: "UP-01", Category: domain.CategoryLabor, WorkItem: "Tukang", Unit: "OH", UnitPrice: 100000},
				}, nil
			},
			countFn: func(opts ListOptions) (int64, error) {
				return 42, nil
			},
		}
		svc := NewService(nil, repo, newMockCategoryRepo())
		res, err := svc.List(ListParams{
			Keyword:    "",
			Category:   "",
			Pagination: &crud.PaginationParams{Page: 2, PageSize: 10},
		})
		if err != nil || len(res.Data) != 1 || res.Data[0].Code != "UP-01" ||
			res.Total != 42 || res.Page != 2 || res.PageSize != 10 {
			t.Fatalf("unexpected list: %v, res: %+v", err, res)
		}
	})

	t.Run("Create validation & duplicate check", func(t *testing.T) {
		repo := &mockUnitPriceRepo{
			findFn: func(opts FindOptions) (*domain.UnitPrice, error) {
				if opts.Code != nil && *opts.Code == "DUP-01" {
					return &domain.UnitPrice{ID: 2, Code: "DUP-01"}, nil
				}
				return nil, gorm.ErrRecordNotFound
			},
		}
		svc := NewService(nil, repo, newMockCategoryRepo())

		// Required fields (workItem and unit are required)
		_, err := svc.Create(CreateParams{Body: CreateUnitPriceInput{Code: "UP-01", WorkItem: "", Unit: "m3"}})
		if !errors.Is(err, ErrRequiredFields) {
			t.Fatalf("expected ErrRequiredFields, got %v", err)
		}

		// Duplicate code
		_, err = svc.Create(CreateParams{Body: CreateUnitPriceInput{Code: "DUP-01", Category: "LABOR", WorkItem: "Item", Unit: "m3"}})
		if !errors.Is(err, ErrCodeAlreadyExists) {
			t.Fatalf("expected ErrCodeAlreadyExists, got %v", err)
		}

		// Auto generate code when code is empty
		autoCreated, err := svc.Create(CreateParams{Body: CreateUnitPriceInput{
			Code:      "",
			Category:  "MATERIALS",
			WorkItem:  "Pasir",
			Unit:      "m3",
			UnitPrice: "200000",
		}})
		if err != nil || autoCreated.Code != "MTR-001" {
			t.Fatalf("expected auto code MTR-001, got %v, err: %v", autoCreated, err)
		}

		// Success with provided code
		created, err := svc.Create(CreateParams{Body: CreateUnitPriceInput{
			Code:      "UP-NEW",
			Category:  "LABOR",
			WorkItem:  "Mandor",
			Unit:      "OH",
			UnitPrice: "150000",
		}})
		if err != nil || created.Code != "UP-NEW" {
			t.Fatalf("unexpected create: %v, created: %+v", err, created)
		}
	})

	t.Run("Update not found and duplicate code", func(t *testing.T) {
		repo := &mockUnitPriceRepo{
			findFn: func(opts FindOptions) (*domain.UnitPrice, error) {
				if opts.ID != nil && *opts.ID == 1 {
					return &domain.UnitPrice{ID: 1, Code: "UP-01", Category: domain.CategoryLabor, WorkItem: "Tukang", Unit: "OH", UnitPrice: 100000}, nil
				}
				if opts.Code != nil && *opts.Code == "EXISTING" {
					return &domain.UnitPrice{ID: 2, Code: "EXISTING"}, nil
				}
				return nil, gorm.ErrRecordNotFound
			},
		}
		svc := NewService(nil, repo, newMockCategoryRepo())

		// Not found
		_, err := svc.Update(UpdateParams{ID: 99, Body: UpdateUnitPriceInput{}})
		if !errors.Is(err, ErrUnitPriceNotFound) {
			t.Fatalf("expected ErrUnitPriceNotFound, got %v", err)
		}

		// Duplicate code
		dup := "EXISTING"
		_, err = svc.Update(UpdateParams{ID: 1, Body: UpdateUnitPriceInput{Code: &dup}})
		if !errors.Is(err, ErrCodeAlreadyExists) {
			t.Fatalf("expected ErrCodeAlreadyExists, got %v", err)
		}

		// Success update
		newItem := "Tukang Kayu"
		newPrice := "120000"
		updated, err := svc.Update(UpdateParams{ID: 1, Body: UpdateUnitPriceInput{
			WorkItem:  &newItem,
			UnitPrice: &newPrice,
		}})
		if err != nil || updated.WorkItem != "Tukang Kayu" || updated.UnitPrice != "120000" {
			t.Fatalf("unexpected update error: %v", err)
		}
	})

	t.Run("Delete referenced by AHSP error and success", func(t *testing.T) {
		repo := &mockUnitPriceRepo{
			countAhspUsageFn: func(id uint) (int64, error) {
				if id == 10 {
					return 3, nil // in use
				}
				return 0, nil
			},
			deleteFn: func(id uint) (bool, error) {
				return id == 1, nil
			},
		}
		svc := NewService(nil, repo, newMockCategoryRepo())

		// In use
		err := svc.Delete(DeleteParams{ID: 10})
		if !errors.Is(err, ErrReferencedByAhspItem) {
			t.Fatalf("expected ErrReferencedByAhspItem, got %v", err)
		}

		// Not found
		err = svc.Delete(DeleteParams{ID: 99})
		if !errors.Is(err, ErrUnitPriceNotFound) {
			t.Fatalf("expected ErrUnitPriceNotFound, got %v", err)
		}

		// Success
		err = svc.Delete(DeleteParams{ID: 1})
		if err != nil {
			t.Fatalf("expected success, got %v", err)
		}
	})
}

func TestUnitPriceHandler(t *testing.T) {
	repo := &mockUnitPriceRepo{
		listFn: func(opts ListOptions) ([]domain.UnitPrice, error) {
			return []domain.UnitPrice{
				{ID: 1, Code: "UP-01", Category: domain.CategoryLabor, WorkItem: "Tukang", Unit: "OH", UnitPrice: 100000},
			}, nil
		},
	}
	svc := NewService(nil, repo, newMockCategoryRepo())
	handler := NewHandler(svc)

	app := fiber.New()
	app.Get("/unit-prices", handler.list)
	app.Post("/unit-prices", handler.create)
	app.Put("/unit-prices/:id", handler.update)
	app.Delete("/unit-prices/:id", handler.delete)

	t.Run("HTTP List", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/unit-prices?category=LABOR", nil)
		resp, err := app.Test(req)
		if err != nil || resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d, err: %v", resp.StatusCode, err)
		}
	})

	t.Run("HTTP Create success", func(t *testing.T) {
		body := `{"code":"UP-02","category":"MATERIALS","work_item":"Semen","unit":"sak","unit_price":"65000"}`
		req := httptest.NewRequest(http.MethodPost, "/unit-prices", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil || resp.StatusCode != http.StatusCreated {
			t.Fatalf("expected 201, got %d, err: %v", resp.StatusCode, err)
		}
	})
}

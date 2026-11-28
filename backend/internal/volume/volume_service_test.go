package volume

import (
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"musashi/backend/internal/domain"
)

type mockVolumeRepo struct {
	listFn                 func(opts ListOptions) ([]domain.Volume, error)
	findFn                 func(id uint) (*domain.Volume, error)
	findBoqItemByIDFn      func(id uint) (*domain.BoqItem, error)
	findBoqItemInProjectFn func(id uint, projectID uint) (*domain.BoqItem, error)
	findBoqItemsByIDsFn    func(ids []uint) ([]domain.BoqItem, error)
	createBoqItemFn        func(b *domain.BoqItem) error
	updateBoqItemGroupFn   func(id uint, group string) error
	createFn               func(v *domain.Volume) error
	updateFn               func(v *domain.Volume) error
	deleteFn               func(id uint) (bool, error)
}

func (m *mockVolumeRepo) List(_ *gorm.DB, opts ListOptions) ([]domain.Volume, error) {
	if m.listFn != nil {
		return m.listFn(opts)
	}
	return nil, nil
}

func (m *mockVolumeRepo) Find(_ *gorm.DB, opts FindOptions) (*domain.Volume, error) {
	if m.findFn != nil && opts.ID != nil {
		return m.findFn(*opts.ID)
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *mockVolumeRepo) FindBoqItemByID(_ *gorm.DB, id uint) (*domain.BoqItem, error) {
	if m.findBoqItemByIDFn != nil {
		return m.findBoqItemByIDFn(id)
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *mockVolumeRepo) FindBoqItemInProject(_ *gorm.DB, id uint, projectID uint) (*domain.BoqItem, error) {
	if m.findBoqItemInProjectFn != nil {
		return m.findBoqItemInProjectFn(id, projectID)
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *mockVolumeRepo) FindBoqItemsByIDs(_ *gorm.DB, ids []uint) ([]domain.BoqItem, error) {
	if m.findBoqItemsByIDsFn != nil {
		return m.findBoqItemsByIDsFn(ids)
	}
	return nil, nil
}

func (m *mockVolumeRepo) CreateBoqItem(_ *gorm.DB, b *domain.BoqItem) error {
	if m.createBoqItemFn != nil {
		return m.createBoqItemFn(b)
	}
	b.ID = 10
	return nil
}

func (m *mockVolumeRepo) UpdateBoqItemGroup(_ *gorm.DB, id uint, group string) error {
	if m.updateBoqItemGroupFn != nil {
		return m.updateBoqItemGroupFn(id, group)
	}
	return nil
}

func (m *mockVolumeRepo) Create(_ *gorm.DB, v *domain.Volume) error {
	if m.createFn != nil {
		return m.createFn(v)
	}
	v.ID = 1
	return nil
}

func (m *mockVolumeRepo) Update(_ *gorm.DB, v *domain.Volume) error {
	if m.updateFn != nil {
		return m.updateFn(v)
	}
	return nil
}

func (m *mockVolumeRepo) Delete(_ *gorm.DB, id uint) (bool, error) {
	if m.deleteFn != nil {
		return m.deleteFn(id)
	}
	return true, nil
}

func TestCalcQuantities(t *testing.T) {
	t.Run("with dimensions box", func(t *testing.T) {
		l, w, h := 10.0, 2.0, 3.0
		qty, total := calcQuantities("box", "m3", &l, &w, &h, 0, 2.5, nil)
		if qty != 60.0 {
			t.Errorf("expected qty 60, got %f", qty)
		}
		if total != 150.0 {
			t.Errorf("expected total 150, got %f", total)
		}
	})

	t.Run("cylinder bore pile", func(t *testing.T) {
		d, h := 0.4, 6.0 // D=0.4m, Depth=6m
		qty, total := calcQuantities("cylinder", "m3", &d, nil, &h, 0, 10, nil)
		expectedQty := 0.25 * 3.141592653589793 * 0.4 * 0.4 * 6.0
		if math.Abs(qty-expectedQty) > 0.001 {
			t.Errorf("expected qty %f, got %f", expectedQty, qty)
		}
		if math.Abs(total-(expectedQty*10)) > 0.001 {
			t.Errorf("expected total %f, got %f", expectedQty*10, total)
		}
	})

	t.Run("area P x L", func(t *testing.T) {
		l, w := 12.0, 5.0
		qty, total := calcQuantities("area_pl", "m2", &l, &w, nil, 0, 1, nil)
		if qty != 60.0 || total != 60.0 {
			t.Errorf("expected 60/60, got %f/%f", qty, total)
		}
	})

	t.Run("weight rebar P x BJ", func(t *testing.T) {
		l, bj := 12.0, 1.042 // 12m length, 1.042 kg/m
		qty, total := calcQuantities("weight_rebar", "kg", &l, &bj, nil, 0, 20, nil)
		expectedQty := 12.0 * 1.042
		if math.Abs(qty-expectedQty) > 0.0001 || math.Abs(total-(expectedQty*20)) > 0.0001 {
			t.Errorf("expected %f/%f, got %f/%f", expectedQty, expectedQty*20, qty, total)
		}
	})

	t.Run("lot and unit", func(t *testing.T) {
		qty, total := calcQuantities("unit_only", "lot", nil, nil, nil, 0, 1, nil)
		if qty != 1.0 || total != 1.0 {
			t.Errorf("expected 1/1, got %f/%f", qty, total)
		}
	})

	t.Run("without dimensions uses planned volume", func(t *testing.T) {
		qty, total := calcQuantities("", "", nil, nil, nil, 45.0, 0, nil)
		if qty != 45.0 || total != 45.0 {
			t.Errorf("expected 45/45, got %f/%f", qty, total)
		}
	})
}

func TestVolumeService(t *testing.T) {
	now := time.Now()
	l, w, h := 5.0, 2.0, 1.0

	t.Run("List", func(t *testing.T) {
		repo := &mockVolumeRepo{
			listFn: func(opts ListOptions) ([]domain.Volume, error) {
				return []domain.Volume{
					{
						ID:            1,
						BoqItemID:     10,
						Date:          &now,
						Length:        &l,
						Width:         &w,
						Height:        &h,
						Quantity:      10,
						UnitWeight:    1,
						TotalQuantity: 10,
						Description:   "Section 1",
					},
				}, nil
			},
			findBoqItemsByIDsFn: func(ids []uint) ([]domain.BoqItem, error) {
				return []domain.BoqItem{
					{ID: 10, WorkItem: "Galian", Unit: "m3", PlannedVolume: 10},
				}, nil
			},
		}
		svc := NewService(nil, repo)
		rows, err := svc.List(1, "")
		if err != nil || len(rows) != 1 || rows[0].WorkItem != "Galian" {
			t.Fatalf("unexpected rows: %v, rows: %+v", err, rows)
		}
	})

	t.Run("Create with existing boq item", func(t *testing.T) {
		repo := &mockVolumeRepo{
			findBoqItemInProjectFn: func(id uint, projectID uint) (*domain.BoqItem, error) {
				if id == 10 {
					return &domain.BoqItem{ID: 10, ProjectID: projectID, WorkItem: "Galian", Unit: "m3"}, nil
				}
				return nil, gorm.ErrRecordNotFound
			},
		}
		svc := NewService(nil, repo)

		// Non-existent boq item
		_, err := svc.Create(1, CreateVolumeInput{BoqItemID: strPtr("99")})
		if !errors.Is(err, ErrBoqItemNotFound) {
			t.Fatalf("expected ErrBoqItemNotFound, got %v", err)
		}

		// Valid boq item
		created, err := svc.Create(1, CreateVolumeInput{
			BoqItemID:  strPtr("10"),
			Length:     strPtr("5"),
			Width:      strPtr("2"),
			Height:     strPtr("1"),
			UnitWeight: "1",
		})
		if err != nil || created.Quantity != "10.0000" {
			t.Fatalf("unexpected create: %v, created: %+v", err, created)
		}
	})

	t.Run("Create with new boq item", func(t *testing.T) {
		svc := NewService(nil, &mockVolumeRepo{})

		// Missing required field
		_, err := svc.Create(1, CreateVolumeInput{WorkItem: "", Unit: "m3"})
		if !errors.Is(err, ErrRequiredBoqField) {
			t.Fatalf("expected ErrRequiredBoqField, got %v", err)
		}

		// Success
		created, err := svc.Create(1, CreateVolumeInput{
			WorkItem:      "Pengecoran",
			Unit:          "m3",
			PlannedVolume: "25",
		})
		if err != nil || created.WorkItem != "Pengecoran" {
			t.Fatalf("unexpected create: %v, created: %+v", err, created)
		}
	})

	t.Run("Update not found and success", func(t *testing.T) {
		repo := &mockVolumeRepo{
			findFn: func(id uint) (*domain.Volume, error) {
				if id == 1 {
					return &domain.Volume{ID: 1, BoqItemID: 10, Quantity: 10, UnitWeight: 1, TotalQuantity: 10}, nil
				}
				return nil, gorm.ErrRecordNotFound
			},
			findBoqItemByIDFn: func(id uint) (*domain.BoqItem, error) {
				return &domain.BoqItem{ID: 10, WorkItem: "Galian", Unit: "m3"}, nil
			},
		}
		svc := NewService(nil, repo)

		// Not found
		_, err := svc.Update(99, UpdateVolumeInput{})
		if !errors.Is(err, ErrVolumeNotFound) {
			t.Fatalf("expected ErrVolumeNotFound, got %v", err)
		}

		// Success
		newDesc := "Updated Desc"
		updated, err := svc.Update(1, UpdateVolumeInput{
			Description: &newDesc,
		})
		if err != nil || updated.Description != "Updated Desc" {
			t.Fatalf("unexpected update: %v, updated: %+v", err, updated)
		}
	})

	t.Run("Delete not found and success", func(t *testing.T) {
		repo := &mockVolumeRepo{
			deleteFn: func(id uint) (bool, error) {
				return id == 1, nil
			},
		}
		svc := NewService(nil, repo)

		if err := svc.Delete(1); err != nil {
			t.Fatalf("expected success, got %v", err)
		}
		if err := svc.Delete(99); !errors.Is(err, ErrVolumeNotFound) {
			t.Fatalf("expected ErrVolumeNotFound, got %v", err)
		}
	})
}

func TestVolumeHandler(t *testing.T) {
	repo := &mockVolumeRepo{
		listFn: func(opts ListOptions) ([]domain.Volume, error) {
			return []domain.Volume{{ID: 1, BoqItemID: 10}}, nil
		},
		findBoqItemsByIDsFn: func(ids []uint) ([]domain.BoqItem, error) {
			return []domain.BoqItem{{ID: 10, WorkItem: "Galian", Unit: "m3"}}, nil
		},
	}
	svc := NewService(nil, repo)
	handler := NewHandler(svc)

	app := fiber.New()
	app.Get("/projects/:id/volumes", handler.List)
	app.Post("/projects/:id/volumes", handler.Create)
	app.Put("/volumes/:id", handler.Update)
	app.Delete("/volumes/:id", handler.Delete)

	t.Run("HTTP List", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/projects/1/volumes", nil)
		resp, err := app.Test(req)
		if err != nil || resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d, err: %v", resp.StatusCode, err)
		}
	})

	t.Run("HTTP Create success", func(t *testing.T) {
		body := `{"work_item":"Pasang Bata","unit":"m2","planned_volume":"50"}`
		req := httptest.NewRequest(http.MethodPost, "/projects/1/volumes", strings.NewReader(body))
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

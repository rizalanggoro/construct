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
	listFn   func(opts ListOptions) ([]domain.Volume, error)
	findFn   func(id uint) (*domain.Volume, error)
	createFn func(v *domain.Volume) error
	updateFn func(v *domain.Volume) error
	deleteFn func(id uint) (bool, error)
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

func TestCalcQuantities_FormulasAndDimensions_ReturnsExpectedQuantities(t *testing.T) {
	t.Run("BoxDimensions_ReturnsVolumeTimesUnitWeight", func(t *testing.T) {
		l, w, h := 10.0, 2.0, 3.0
		qty, total := calcQuantities("box", "m3", &l, &w, &h, 0, 2.5, nil)
		if qty != 60.0 || total != 150.0 {
			t.Fatalf("expected 60/150, got %f/%f", qty, total)
		}
	})

	t.Run("CylinderFormula_ReturnsCylinderVolume", func(t *testing.T) {
		d, h := 0.4, 6.0
		qty, total := calcQuantities("cylinder", "m3", &d, nil, &h, 0, 10, nil)
		expectedQty := 0.25 * math.Pi * d * d * h
		if math.Abs(qty-expectedQty) > 0.001 || math.Abs(total-(expectedQty*10)) > 0.001 {
			t.Fatalf("expected %f/%f, got %f/%f", expectedQty, expectedQty*10, qty, total)
		}
	})

	t.Run("AreaFormula_ReturnsLengthTimesWidth", func(t *testing.T) {
		l, w := 12.0, 5.0
		qty, total := calcQuantities("area_pl", "m2", &l, &w, nil, 0, 1, nil)
		if qty != 60.0 || total != 60.0 {
			t.Fatalf("expected 60/60, got %f/%f", qty, total)
		}
	})

	t.Run("WeightFormula_ReturnsLengthTimesUnitWeight", func(t *testing.T) {
		l, bj := 12.0, 1.042
		qty, total := calcQuantities("weight_rebar", "kg", &l, &bj, nil, 0, 20, nil)
		expectedQty := l * bj
		if math.Abs(qty-expectedQty) > 0.0001 || math.Abs(total-(expectedQty*20)) > 0.0001 {
			t.Fatalf("expected %f/%f, got %f/%f", expectedQty, expectedQty*20, qty, total)
		}
	})

	t.Run("UnitOnlyFormula_ReturnsOne", func(t *testing.T) {
		qty, total := calcQuantities("unit_only", "lot", nil, nil, nil, 0, 1, nil)
		if qty != 1.0 || total != 1.0 {
			t.Fatalf("expected 1/1, got %f/%f", qty, total)
		}
	})

	t.Run("NoDimensions_FallsBackToPlannedVolume", func(t *testing.T) {
		qty, total := calcQuantities("", "", nil, nil, nil, 45.0, 0, nil)
		if qty != 45.0 || total != 45.0 {
			t.Fatalf("expected 45/45, got %f/%f", qty, total)
		}
	})
}

func TestVolumeService_List_DenormalizedFields_ReturnsRows(t *testing.T) {
	now := time.Now()
	l, w, h := 5.0, 2.0, 1.0
	repo := &mockVolumeRepo{
		listFn: func(opts ListOptions) ([]domain.Volume, error) {
			return []domain.Volume{
				{
					ID:            1,
					ProjectID:     1,
					Group:         "B",
					WorkItem:      "Galian",
					Unit:          "m3",
					PlannedVolume: 10,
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
	}

	rows, err := NewService(nil, repo).List(ListParams{ProjectID: 1, Keyword: ""})
	if err != nil || len(rows) != 1 || rows[0].WorkItem != "Galian" || rows[0].Group != "B" {
		t.Fatalf("unexpected rows: %v, rows: %+v", err, rows)
	}
}

func TestVolumeService_Create_MissingWorkItem_ReturnsError(t *testing.T) {
	_, err := NewService(nil, &mockVolumeRepo{}).Create(CreateParams{
		ProjectID: 1,
		Body:      CreateVolumeInput{Unit: "m3"},
	})
	if !errors.Is(err, ErrRequiredFields) {
		t.Fatalf("expected ErrRequiredFields, got %v", err)
	}
}

func TestVolumeService_Create_Dimensions_ReturnsCalculatedRow(t *testing.T) {
	created, err := NewService(nil, &mockVolumeRepo{}).Create(CreateParams{
		ProjectID: 1,
		Body: CreateVolumeInput{
			Group:         "B",
			WorkItem:      "Galian",
			Unit:          "m3",
			PlannedVolume: "25",
			Length:        strPtr("5"),
			Width:         strPtr("2"),
			Height:        strPtr("1"),
			UnitWeight:    "1",
		},
	})
	if err != nil || created.WorkItem != "Galian" || created.Quantity != "10.0000" {
		t.Fatalf("unexpected create: %v, created: %+v", err, created)
	}
	if created.Group != "B" || created.PlannedVolume != "25.0000" {
		t.Fatalf("expected denormalized fields on row, got %+v", created)
	}
}

func TestVolumeService_Update_MissingRow_ReturnsError(t *testing.T) {
	_, err := NewService(nil, &mockVolumeRepo{}).Update(UpdateParams{ID: 99, Body: UpdateVolumeInput{}})
	if !errors.Is(err, ErrVolumeNotFound) {
		t.Fatalf("expected ErrVolumeNotFound, got %v", err)
	}
}

func TestVolumeService_Update_ValidInput_ReturnsUpdatedRow(t *testing.T) {
	repo := &mockVolumeRepo{
		findFn: func(id uint) (*domain.Volume, error) {
			if id == 1 {
				return &domain.Volume{
					ID: 1, ProjectID: 1, Group: "B", WorkItem: "Galian", Unit: "m3",
					PlannedVolume: 10, Quantity: 10, UnitWeight: 1, TotalQuantity: 10,
				}, nil
			}
			return nil, gorm.ErrRecordNotFound
		},
	}
	newDesc := "Updated Desc"
	updated, err := NewService(nil, repo).Update(UpdateParams{
		ID: 1,
		Body: UpdateVolumeInput{
			Description: &newDesc,
		},
	})
	if err != nil || updated.Description != newDesc || updated.WorkItem != "Galian" {
		t.Fatalf("unexpected update: %v, updated: %+v", err, updated)
	}
}

func TestVolumeService_Delete_MissingRow_ReturnsError(t *testing.T) {
	repo := &mockVolumeRepo{
		deleteFn: func(id uint) (bool, error) {
			return id == 1, nil
		},
	}
	svc := NewService(nil, repo)
	if err := svc.Delete(DeleteParams{ID: 99}); !errors.Is(err, ErrVolumeNotFound) {
		t.Fatalf("expected ErrVolumeNotFound, got %v", err)
	}
	if err := svc.Delete(DeleteParams{ID: 1}); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
}

func TestVolumeHandler_List_ValidProject_ReturnsOK(t *testing.T) {
	repo := &mockVolumeRepo{
		listFn: func(opts ListOptions) ([]domain.Volume, error) {
			return []domain.Volume{{ID: 1, ProjectID: 1, WorkItem: "Galian", Unit: "m3"}}, nil
		},
	}
	app := fiber.New()
	app.Get("/projects/:id/volumes", NewHandler(NewService(nil, repo)).list)

	req := httptest.NewRequest(http.MethodGet, "/projects/1/volumes", nil)
	resp, err := app.Test(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d, err: %v", resp.StatusCode, err)
	}
}

func TestVolumeHandler_Create_ValidBody_ReturnsCreated(t *testing.T) {
	app := fiber.New()
	app.Post("/projects/:id/volumes", NewHandler(NewService(nil, &mockVolumeRepo{})).create)

	body := `{"work_item":"Pasang Bata","unit":"m2","planned_volume":"50"}`
	req := httptest.NewRequest(http.MethodPost, "/projects/1/volumes", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil || resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d, err: %v", resp.StatusCode, err)
	}
}

func strPtr(s string) *string {
	return &s
}

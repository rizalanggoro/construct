package rab

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"construct/backend/internal/domain"
	"construct/backend/internal/feature/volume"
)

type mockRabRepo struct {
	listFn   func(opts ListOptions) ([]domain.RabItem, error)
	findFn   func(id uint) (*domain.RabItem, error)
	createFn func(item *domain.RabItem) error
	updateFn func(item *domain.RabItem) error
	deleteFn func(id uint) (bool, error)
}

func (m *mockRabRepo) List(_ *gorm.DB, opts ListOptions) ([]domain.RabItem, error) {
	if m.listFn != nil {
		return m.listFn(opts)
	}
	return nil, nil
}

func (m *mockRabRepo) Find(_ *gorm.DB, opts FindOptions) (*domain.RabItem, error) {
	if m.findFn != nil && opts.ID != nil {
		return m.findFn(*opts.ID)
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *mockRabRepo) Create(_ *gorm.DB, item *domain.RabItem) error {
	if m.createFn != nil {
		return m.createFn(item)
	}
	item.ID = 1
	return nil
}

func (m *mockRabRepo) Update(_ *gorm.DB, item *domain.RabItem) error {
	if m.updateFn != nil {
		return m.updateFn(item)
	}
	return nil
}

func (m *mockRabRepo) Delete(_ *gorm.DB, id uint, _ uint) (bool, error) {
	if m.deleteFn != nil {
		return m.deleteFn(id)
	}
	return true, nil
}

type mockVolumeRepo struct {
	findFn func(opts volume.FindOptions) (*domain.Volume, error)
}

func (m *mockVolumeRepo) Find(_ *gorm.DB, opts volume.FindOptions) (*domain.Volume, error) {
	if m.findFn != nil {
		return m.findFn(opts)
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *mockVolumeRepo) List(_ *gorm.DB, _ volume.ListOptions) ([]domain.Volume, error) {
	return nil, nil
}

func (m *mockVolumeRepo) Create(_ *gorm.DB, v *domain.Volume) error {
	v.ID = 10
	return nil
}

func (m *mockVolumeRepo) Update(_ *gorm.DB, _ *domain.Volume) error {
	return nil
}

func (m *mockVolumeRepo) Delete(_ *gorm.DB, _ uint, _ uint) (bool, error) {
	return true, nil
}

func TestRoundHalfUp_FractionalValues_RoundHalfAwayFromZero(t *testing.T) {
	if got := roundHalfUp(10.5); got != 11 {
		t.Fatalf("roundHalfUp(10.5) = %d, want 11", got)
	}
	if got := roundHalfUp(10.4); got != 10 {
		t.Fatalf("roundHalfUp(10.4) = %d, want 10", got)
	}
	if got := roundHalfUp(-5.5); got != -6 {
		t.Fatalf("roundHalfUp(-5.5) = %d, want -6", got)
	}
}

func TestRabService_GetProjectRab_MultipleItems_ReturnsTotal(t *testing.T) {
	repo := &mockRabRepo{
		listFn: func(opts ListOptions) ([]domain.RabItem, error) {
			return []domain.RabItem{
				{ID: 1, ProjectID: opts.ProjectID, WorkItem: "Item 1", Unit: "m3", Volume: 10, UnitPrice: 50000, TotalCost: 500000},
				{ID: 2, ProjectID: opts.ProjectID, WorkItem: "Item 2", Unit: "m2", Volume: 20, UnitPrice: 10000, TotalCost: 200000},
			}, nil
		},
	}

	res, err := NewService(nil, repo, &mockVolumeRepo{}).GetProjectRab(GetProjectRabParams{ProjectID: 1, Keyword: ""})
	if err != nil || res.TotalRab != "700000" || len(res.Items) != 2 {
		t.Fatalf("unexpected rab result: %v, total: %s", err, res.TotalRab)
	}
}

func TestRabService_Create_MissingWorkItem_ReturnsError(t *testing.T) {
	_, err := NewService(nil, &mockRabRepo{}, &mockVolumeRepo{}).Create(CreateParams{
		ProjectID: 1,
		Body:      CreateRabItemInput{Unit: "m3"},
	})
	if !errors.Is(err, ErrRequiredRabField) {
		t.Fatalf("expected ErrRequiredRabField, got %v", err)
	}
}

func TestRabService_Create_ValidInput_CalculatesTotalCost(t *testing.T) {
	created, err := NewService(nil, &mockRabRepo{}, &mockVolumeRepo{}).Create(CreateParams{
		ProjectID: 1,
		Body: CreateRabItemInput{
			WorkItem:  "Galian",
			Unit:      "m3",
			Volume:    "12.5",
			UnitPrice: "100000",
		},
	})
	if err != nil || created.TotalCost != "1250000" {
		t.Fatalf("unexpected create: %v, created: %+v", err, created)
	}
}

func TestRabService_Create_VolumeProvided_InheritsGroup(t *testing.T) {
	var repoItem *domain.RabItem
	repo := &mockRabRepo{
		createFn: func(item *domain.RabItem) error {
			repoItem = item
			item.ID = 1
			return nil
		},
	}
	volumes := &mockVolumeRepo{
		findFn: func(opts volume.FindOptions) (*domain.Volume, error) {
			if opts.ID != nil && *opts.ID == 10 {
				return &domain.Volume{ID: 10, Group: "Pekerjaan Tanah"}, nil
			}
			return nil, gorm.ErrRecordNotFound
		},
	}
	svc := NewService(nil, repo, volumes)

	created, err := svc.Create(CreateParams{
		ProjectID: 1,
		Body: CreateRabItemInput{
			VolumeID: ptrString("10"),
			Group:    "Fallback",
			WorkItem: "Galian",
			Unit:     "m3",
		},
	})
	if err != nil || created.Group != "Pekerjaan Tanah" || repoItem.Group != "Pekerjaan Tanah" {
		t.Fatalf("unexpected create: %v, created: %+v, repoItem: %+v", err, created, repoItem)
	}
	if repoItem.VolumeID == nil || *repoItem.VolumeID != 10 {
		t.Fatalf("expected VolumeID to be persisted, got %+v", repoItem.VolumeID)
	}

	created, err = svc.Create(CreateParams{
		ProjectID: 1,
		Body: CreateRabItemInput{
			VolumeID: ptrString("99"),
			Group:    "Fallback",
			WorkItem: "Galian",
			Unit:     "m3",
		},
	})
	if err != nil || created.Group != "Fallback" {
		t.Fatalf("unexpected create: %v, created: %+v", err, created)
	}
}

func TestRabService_Update_MissingRow_ReturnsError(t *testing.T) {
	_, err := NewService(nil, &mockRabRepo{}, &mockVolumeRepo{}).Update(UpdateParams{ID: 99, Body: UpdateRabItemInput{}})
	if !errors.Is(err, ErrRabItemNotFound) {
		t.Fatalf("expected ErrRabItemNotFound, got %v", err)
	}
}

func TestRabService_Update_ValidInput_RecalculatesTotalCost(t *testing.T) {
	repo := &mockRabRepo{
		findFn: func(id uint) (*domain.RabItem, error) {
			if id == 1 {
				return &domain.RabItem{ID: 1, ProjectID: 10, WorkItem: "Galian", Unit: "m3", Volume: 10, UnitPrice: 100000, TotalCost: 1000000}, nil
			}
			return nil, gorm.ErrRecordNotFound
		},
	}
	newVol, newPrice := "20", "150000"
	updated, err := NewService(nil, repo, &mockVolumeRepo{}).Update(UpdateParams{
		ID: 1,
		Body: UpdateRabItemInput{
			Volume:    &newVol,
			UnitPrice: &newPrice,
		},
	})
	if err != nil || updated.TotalCost != "3000000" {
		t.Fatalf("unexpected update: %v, updated: %+v", err, updated)
	}
}

func TestRabService_Delete_MissingRow_ReturnsError(t *testing.T) {
	repo := &mockRabRepo{
		deleteFn: func(id uint) (bool, error) {
			return id == 1, nil
		},
	}
	svc := NewService(nil, repo, &mockVolumeRepo{})
	if err := svc.Delete(DeleteParams{ID: 99}); !errors.Is(err, ErrRabItemNotFound) {
		t.Fatalf("expected ErrRabItemNotFound, got %v", err)
	}
	if err := svc.Delete(DeleteParams{ID: 1}); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
}

func ptrString(s string) *string {
	return &s
}

func TestRabHandler_GetProjectRab_ValidProject_ReturnsOK(t *testing.T) {
	repo := &mockRabRepo{
		listFn: func(opts ListOptions) ([]domain.RabItem, error) {
			return []domain.RabItem{{ID: 1, ProjectID: opts.ProjectID, WorkItem: "Pondasi", Unit: "m3", Volume: 5, UnitPrice: 100000, TotalCost: 500000}}, nil
		},
	}
	app := fiber.New()
	app.Get("/projects/:id/rab", NewHandler(NewService(nil, repo, &mockVolumeRepo{})).getProjectRab)

	req := httptest.NewRequest(http.MethodGet, "/projects/1/rab", nil)
	resp, err := app.Test(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d, err: %v", resp.StatusCode, err)
	}
}

func TestRabHandler_Create_ValidBody_ReturnsCreated(t *testing.T) {
	app := fiber.New()
	app.Post("/projects/:id/rab", NewHandler(NewService(nil, &mockRabRepo{}, &mockVolumeRepo{})).create)

	body := `{"work_item":"Dinding","unit":"m2","volume":"20","unit_price":"50000"}`
	req := httptest.NewRequest(http.MethodPost, "/projects/1/rab", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil || resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d, err: %v", resp.StatusCode, err)
	}
}

package projectplant

import (
	"errors"
	"strconv"
	"strings"
	"testing"

	"gorm.io/gorm"

	"construct/backend/internal/domain"
)

type mockRepo struct {
	items      map[uint]*domain.ProjectPlantRecord
	references int64
	nextID     uint
}

func newMockRepo() *mockRepo {
	return &mockRepo{
		items:  map[uint]*domain.ProjectPlantRecord{},
		nextID: 1,
	}
}

func (m *mockRepo) List(_ *gorm.DB, opts ListOptions) ([]domain.ProjectPlantRecord, error) {
	q := opts.Keyword
	items := make([]domain.ProjectPlantRecord, 0, len(m.items))
	for _, item := range m.items {
		if q == "" || strings.Contains(strings.ToLower(item.Code), strings.ToLower(q)) ||
			strings.Contains(strings.ToLower(item.Name), strings.ToLower(q)) {
			items = append(items, *item)
		}
	}
	return items, nil
}

func (m *mockRepo) Find(_ *gorm.DB, opts FindOptions) (*domain.ProjectPlantRecord, error) {
	if opts.ID != nil && opts.Code != nil {
		return nil, ErrFindAmbiguous
	}
	if opts.ID != nil {
		if item, ok := m.items[*opts.ID]; ok {
			return item, nil
		}
		return nil, gorm.ErrRecordNotFound
	}
	if opts.Code == nil {
		return nil, ErrFindRequiresIDOrCode
	}
	for id, item := range m.items {
		if opts.ExcludeID != nil && id == *opts.ExcludeID {
			continue
		}
		if strings.EqualFold(item.Code, *opts.Code) {
			return item, nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *mockRepo) Create(_ *gorm.DB, item *domain.ProjectPlantRecord) error {
	item.ID = m.nextID
	m.nextID++
	m.items[item.ID] = item
	return nil
}

func (m *mockRepo) Update(_ *gorm.DB, item *domain.ProjectPlantRecord) error {
	m.items[item.ID] = item
	return nil
}

func (m *mockRepo) CountReferences(_ *gorm.DB, _ uint, code string) (int64, error) {
	return m.references, nil
}

func (m *mockRepo) Delete(_ *gorm.DB, id uint, _ uint) (bool, error) {
	if _, ok := m.items[id]; !ok {
		return false, nil
	}
	delete(m.items, id)
	return true, nil
}

func parseTestID(t *testing.T, id string) uint {
	t.Helper()
	n, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		t.Fatalf("invalid ID %q: %v", id, err)
	}
	return uint(n)
}

func TestProjectPlantService(t *testing.T) {
	t.Run("Create_ValidInput_TrimsCodeAndName", func(t *testing.T) {
		svc := NewService(nil, newMockRepo())

		created, err := svc.Create(CreateParams{Body: CreateProjectPlantInput{Code: "  Cikarang  ", Name: " Cikarang "}})

		if err != nil || created.Code != "Cikarang" || created.Name != "Cikarang" {
			t.Fatalf("unexpected create result: %+v, err: %v", created, err)
		}
	})

	t.Run("Create_DuplicateCode_ReturnsError", func(t *testing.T) {
		repo := newMockRepo()
		svc := NewService(nil, repo)
		if _, err := svc.Create(CreateParams{Body: CreateProjectPlantInput{Code: "Cikarang", Name: "Cikarang"}}); err != nil {
			t.Fatal(err)
		}

		_, err := svc.Create(CreateParams{Body: CreateProjectPlantInput{Code: "cikarang", Name: "Duplicate"}})

		if !errors.Is(err, ErrCodeAlreadyExists) {
			t.Fatalf("expected ErrCodeAlreadyExists, got %v", err)
		}
	})

	t.Run("Create_EmptyCode_GeneratesCode", func(t *testing.T) {
		svc := NewService(nil, newMockRepo())

		created, err := svc.Create(CreateParams{Body: CreateProjectPlantInput{Code: " ", Name: "Karawang"}})

		if err != nil || created.Code != "PLT-001" {
			t.Fatalf("expected generated code PLT-001, got %+v, err: %v", created, err)
		}
	})

	t.Run("list and filter", func(t *testing.T) {
		repo := newMockRepo()
		svc := NewService(nil, repo)
		if _, err := svc.Create(CreateParams{Body: CreateProjectPlantInput{Code: "Karawang", Name: "Karawang Plant"}}); err != nil {
			t.Fatal(err)
		}
		all, err := svc.List(ListParams{Keyword: ""})
		if err != nil || len(all) != 1 {
			t.Fatalf("unexpected list: %+v, err: %v", all, err)
		}
		filtered, err := svc.List(ListParams{Keyword: "plant"})
		if err != nil || len(filtered) != 1 || filtered[0].Code != "Karawang" {
			t.Fatalf("unexpected filter: %+v, err: %v", filtered, err)
		}
	})

	t.Run("update and not found", func(t *testing.T) {
		repo := newMockRepo()
		svc := NewService(nil, repo)
		created, err := svc.Create(CreateParams{Body: CreateProjectPlantInput{Code: "Karawang", Name: "Karawang"}})
		if err != nil {
			t.Fatal(err)
		}

		name := "Karawang Plant"
		updated, err := svc.Update(UpdateParams{ID: parseTestID(t, created.ID), Body: UpdateProjectPlantInput{Name: &name}})
		if err != nil || updated.Name != name {
			t.Fatalf("unexpected update: %+v, err: %v", updated, err)
		}

		_, err = svc.Update(UpdateParams{ID: 999, Body: UpdateProjectPlantInput{Name: &name}})
		if !errors.Is(err, ErrPlantNotFound) {
			t.Fatalf("expected ErrPlantNotFound, got %v", err)
		}
	})

	t.Run("delete guards references", func(t *testing.T) {
		repo := newMockRepo()
		svc := NewService(nil, repo)
		created, err := svc.Create(CreateParams{Body: CreateProjectPlantInput{Code: "Karawang", Name: "Karawang"}})
		if err != nil {
			t.Fatal(err)
		}

		repo.references = 1
		if err := svc.Delete(DeleteParams{ID: parseTestID(t, created.ID)}); !errors.Is(err, ErrPlantInUse) {
			t.Fatalf("expected ErrPlantInUse, got %v", err)
		}

		repo.references = 0
		if err := svc.Delete(DeleteParams{ID: parseTestID(t, created.ID)}); err != nil {
			t.Fatalf("unexpected delete error: %v", err)
		}
		if err := svc.Delete(DeleteParams{ID: parseTestID(t, created.ID)}); !errors.Is(err, ErrPlantNotFound) {
			t.Fatalf("expected ErrPlantNotFound, got %v", err)
		}
	})
}

package unitpricecategory

import (
	"errors"
	"testing"

	"gorm.io/gorm"

	"musashi/backend/internal/domain"
)

type mockRepo struct {
	items      map[uint]*domain.UnitPriceCategoryRecord
	references int64
	nextID     uint
}

func newMockRepo() *mockRepo {
	return &mockRepo{items: map[uint]*domain.UnitPriceCategoryRecord{}, nextID: 1}
}

func (m *mockRepo) List(db *gorm.DB, opts ListOptions) ([]domain.UnitPriceCategoryRecord, error) {
	items := make([]domain.UnitPriceCategoryRecord, 0, len(m.items))
	for _, c := range m.items {
		items = append(items, *c)
	}
	return items, nil
}

func (m *mockRepo) Find(db *gorm.DB, opts FindOptions) (*domain.UnitPriceCategoryRecord, error) {
	if opts.ID != nil {
		if c, ok := m.items[*opts.ID]; ok {
			return c, nil
		}
		return nil, gorm.ErrRecordNotFound
	}
	if opts.Code == nil {
		return nil, ErrFindRequiresIDOrCode
	}
	for id, c := range m.items {
		if opts.ExcludeID != nil && id == *opts.ExcludeID {
			continue
		}
		if c.Code == *opts.Code {
			return c, nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *mockRepo) CountReferences(db *gorm.DB, code string) (int64, error) {
	return m.references, nil
}

func (m *mockRepo) Create(db *gorm.DB, c *domain.UnitPriceCategoryRecord) error {
	c.ID = m.nextID
	m.nextID++
	m.items[c.ID] = c
	return nil
}

func (m *mockRepo) Update(db *gorm.DB, c *domain.UnitPriceCategoryRecord) error {
	m.items[c.ID] = c
	return nil
}

func (m *mockRepo) Delete(db *gorm.DB, id uint) (bool, error) {
	if _, ok := m.items[id]; !ok {
		return false, nil
	}
	delete(m.items, id)
	return true, nil
}

func TestUnitPriceCategoryService_Create_EmptyCode_GeneratesCode(t *testing.T) {
	svc := NewService(nil, newMockRepo())

	created, err := svc.Create(CreateParams{Body: CreateUnitPriceCategoryInput{Name: "Otomatis", CodePrefix: "AUTO"}})

	if err != nil || created.Code != "CAT-001" {
		t.Fatalf("expected generated code CAT-001, got %+v, err: %v", created, err)
	}
}

func TestUnitPriceCategoryService(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(nil, repo)

	created, err := svc.Create(CreateParams{Body: CreateUnitPriceCategoryInput{Code: " labor ", Name: "Tenaga Kerja", CodePrefix: "lbr"}})
	if err != nil || created.Code != "LABOR" || created.CodePrefix != "LBR" || !created.IsActive {
		t.Fatalf("unexpected create: %+v, err: %v", created, err)
	}

	if _, err := svc.Create(CreateParams{Body: CreateUnitPriceCategoryInput{Code: "LABOR", Name: "Duplicate"}}); !errors.Is(err, ErrCodeAlreadyExists) {
		t.Fatalf("expected ErrCodeAlreadyExists, got %v", err)
	}

	defaultPrefix, err := svc.Create(CreateParams{Body: CreateUnitPriceCategoryInput{Code: "SUBCON", Name: "Subkon"}})
	if err != nil || defaultPrefix.CodePrefix != "UP" {
		t.Fatalf("expected default prefix UP, got %+v, err: %v", defaultPrefix, err)
	}

	repo.references = 2
	if err := svc.Delete(DeleteParams{ID: 1}); !errors.Is(err, ErrCategoryInUse) {
		t.Fatalf("expected ErrCategoryInUse, got %v", err)
	}

	repo.references = 0
	if err := svc.Delete(DeleteParams{ID: 1}); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
}

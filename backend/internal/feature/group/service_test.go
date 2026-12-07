package group

import (
	"strings"
	"testing"

	"gorm.io/gorm"

	"construct/backend/internal/domain"
	"construct/backend/utils"
)

type mockRepo struct {
	items  map[uint]*domain.Group
	nextID uint
}

func newMockRepo() *mockRepo {
	return &mockRepo{items: map[uint]*domain.Group{}, nextID: 1}
}

func (m *mockRepo) Create(_ *gorm.DB, g *domain.Group) error {
	g.ID = m.nextID
	m.nextID++
	m.items[g.ID] = g
	return nil
}

func (m *mockRepo) Find(_ *gorm.DB, opts FindOptions) (*domain.Group, error) {
	if opts.ID != nil {
		if g, ok := m.items[*opts.ID]; ok {
			return g, nil
		}
		return nil, gorm.ErrRecordNotFound
	}
	if opts.Code == nil {
		return nil, ErrFindRequiresIDOrCode
	}
	for id, g := range m.items {
		if opts.ExcludeID != nil && id == *opts.ExcludeID {
			continue
		}
		if strings.EqualFold(g.Code, *opts.Code) {
			return g, nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *mockRepo) List(_ *gorm.DB, _ ListOptions) ([]domain.Group, error) {
	items := make([]domain.Group, 0, len(m.items))
	for _, g := range m.items {
		items = append(items, *g)
	}
	return items, nil
}

func (m *mockRepo) Update(_ *gorm.DB, g *domain.Group) error {
	m.items[g.ID] = g
	return nil
}

func (m *mockRepo) Delete(_ *gorm.DB, id uint, _ uint) (bool, error) {
	if _, ok := m.items[id]; !ok {
		return false, nil
	}
	delete(m.items, id)
	return true, nil
}

func (m *mockRepo) RenameCode(_ *gorm.DB, _ uint, _, _ string) error { return nil }

func (m *mockRepo) CountReferences(_ *gorm.DB, _ uint, _ string) (int64, error) { return 0, nil }

func TestGroupService_Create_EmptyCode_GeneratesCode(t *testing.T) {
	svc := NewService(nil, newMockRepo())

	created, err := svc.Create(CreateParams{Body: CreateGroupInput{Code: " ", Name: "Finishing"}})

	if err != nil || created.Code != "GRP-001" {
		t.Fatalf("expected generated code GRP-001, got %+v, err: %v", created, err)
	}
}

func TestGroupService_Create_EmptyName_ReturnsError(t *testing.T) {
	svc := NewService(nil, newMockRepo())

	_, err := svc.Create(CreateParams{Body: CreateGroupInput{Code: "C", Name: " "}})

	if err == nil {
		t.Fatal("expected an error for an empty name")
	}
}

func TestGroupService_Update_EmptyCode_KeepsExistingCode(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(nil, repo)
	created, err := svc.Create(CreateParams{Body: CreateGroupInput{Code: "C", Name: "Finishing"}})
	if err != nil {
		t.Fatal(err)
	}

	id, err := utils.ParseID(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	emptyCode := " "
	updated, err := svc.Update(UpdateParams{ID: id, Body: UpdateGroupInput{Code: &emptyCode}})

	if err != nil || updated.Code != "C" {
		t.Fatalf("expected code to stay C, got %+v, err: %v", updated, err)
	}
}

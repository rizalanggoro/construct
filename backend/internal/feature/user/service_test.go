package user

import (
	"errors"
	"testing"

	"gorm.io/gorm"

	"construct/backend/internal/domain"
)

type stubRepo struct {
	items []domain.User
}

func (s *stubRepo) Find(_ *gorm.DB, opts FindOptions) (*domain.User, error) {
	for i := range s.items {
		if opts.ID != nil && s.items[i].ID == *opts.ID {
			return &s.items[i], nil
		}
		if opts.Email != nil && s.items[i].Email == *opts.Email {
			return &s.items[i], nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func (s *stubRepo) List(_ *gorm.DB, opts ListOptions) ([]domain.User, error) {
	if opts.WorkspaceID == nil {
		return s.items, nil
	}
	var out []domain.User
	for _, u := range s.items {
		if u.WorkspaceID != nil && *u.WorkspaceID == *opts.WorkspaceID {
			out = append(out, u)
		}
	}
	return out, nil
}

func (s *stubRepo) Create(_ *gorm.DB, entity *domain.User) error {
	entity.ID = uint(len(s.items) + 1)
	s.items = append(s.items, *entity)
	return nil
}

func (s *stubRepo) Update(_ *gorm.DB, entity *domain.User) error {
	for i := range s.items {
		if s.items[i].ID == entity.ID {
			s.items[i] = *entity
			return nil
		}
	}
	return gorm.ErrRecordNotFound
}

func (s *stubRepo) Delete(_ *gorm.DB, _ uint, _ uint) (bool, error) {
	return false, nil
}

func TestUserService_CreateUser_DuplicateEmail_ReturnsAlreadyExists(t *testing.T) {
	// Arrange
	workspaceID := uint(1)
	svc := NewService(nil, &stubRepo{items: []domain.User{
		{ID: 1, Email: "staff@construct.local", Role: domain.RoleMember, WorkspaceID: &workspaceID},
	}})

	// Act
	_, err := svc.CreateUser(CreateUserParams{
		WorkspaceID: &workspaceID,
		Body: CreateUserReq{
			Email: "staff@construct.local", Password: "secret", Role: "member",
		},
	})

	// Assert
	if !errors.Is(err, ErrUserAlreadyExists) {
		t.Fatalf("expected ErrUserAlreadyExists, got %v", err)
	}
}

func TestUserService_CreateUser_MemberWithoutWorkspace_ReturnsError(t *testing.T) {
	// Arrange
	svc := NewService(nil, &stubRepo{})

	// Act
	_, err := svc.CreateUser(CreateUserParams{Body: CreateUserReq{
		Email: "new@construct.local", Password: "secret", Role: "member",
	}})

	// Assert
	if !errors.Is(err, ErrWorkspaceRequired) {
		t.Fatalf("expected ErrWorkspaceRequired, got %v", err)
	}
}

func TestUserService_CreateUser_GlobalAdminWithWorkspace_ReturnsError(t *testing.T) {
	// Arrange
	workspaceID := uint(1)
	svc := NewService(nil, &stubRepo{})

	// Act
	_, err := svc.CreateUser(CreateUserParams{
		WorkspaceID: &workspaceID,
		Body:        CreateUserReq{Email: "admin@construct.local", Password: "secret", Role: "admin"},
	})

	// Assert
	if !errors.Is(err, ErrAdminHasWorkspace) {
		t.Fatalf("expected ErrAdminHasWorkspace, got %v", err)
	}
}

func TestUserService_UpdateUser_InvalidRole_ReturnsError(t *testing.T) {
	// Arrange
	svc := NewService(nil, &stubRepo{})

	// Act
	_, err := svc.UpdateUser(UpdateUserParams{
		UserID: 1,
		Body:   UpdateUserReq{Role: "owner"},
	})

	// Assert
	if !errors.Is(err, ErrInvalidRole) {
		t.Fatalf("expected ErrInvalidRole, got %v", err)
	}
}

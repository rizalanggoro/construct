package workspace

import (
	"errors"
	"strings"
	"testing"

	"gorm.io/gorm"

	"construct/backend/internal/domain"
	userfeature "construct/backend/internal/feature/user"
)

type stubWorkspaces struct {
	items []domain.Workspace
}

func (s *stubWorkspaces) Create(_ *gorm.DB, entity *domain.Workspace) error {
	entity.ID = uint(len(s.items) + 1)
	s.items = append(s.items, *entity)
	return nil
}

func (s *stubWorkspaces) List(_ *gorm.DB, _ ListOptions) ([]domain.Workspace, error) {
	return s.items, nil
}

func (s *stubWorkspaces) Find(_ *gorm.DB, opts FindOptions) (*domain.Workspace, error) {
	for i := range s.items {
		if s.items[i].ID == opts.ID {
			return &s.items[i], nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func (s *stubWorkspaces) Update(_ *gorm.DB, entity *domain.Workspace) error {
	for i := range s.items {
		if s.items[i].ID == entity.ID {
			s.items[i] = *entity
			return nil
		}
	}
	return gorm.ErrRecordNotFound
}

func (s *stubWorkspaces) Delete(_ *gorm.DB, id uint, _ uint) (bool, error) {
	for i := range s.items {
		if s.items[i].ID == id {
			s.items = append(s.items[:i], s.items[i+1:]...)
			return true, nil
		}
	}
	return false, nil
}

type stubUsers struct {
	items []domain.User
}

func (s *stubUsers) Find(_ *gorm.DB, opts userfeature.FindOptions) (*domain.User, error) {
	for i := range s.items {
		if opts.ID != nil && s.items[i].ID == *opts.ID {
			return &s.items[i], nil
		}
		if opts.Email != nil && strings.EqualFold(s.items[i].Email, *opts.Email) {
			return &s.items[i], nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func (s *stubUsers) List(_ *gorm.DB, opts userfeature.ListOptions) ([]domain.User, error) {
	var out []domain.User
	for _, u := range s.items {
		if opts.WorkspaceID != nil {
			if u.WorkspaceID == nil || *u.WorkspaceID != *opts.WorkspaceID {
				continue
			}
		}
		out = append(out, u)
	}
	return out, nil
}

func (s *stubUsers) Create(_ *gorm.DB, entity *domain.User) error {
	entity.ID = uint(len(s.items) + 1)
	s.items = append(s.items, *entity)
	return nil
}

func (s *stubUsers) Update(_ *gorm.DB, entity *domain.User) error {
	for i := range s.items {
		if s.items[i].ID == entity.ID {
			s.items[i] = *entity
			return nil
		}
	}
	return gorm.ErrRecordNotFound
}

func (s *stubUsers) Delete(_ *gorm.DB, id uint, _ uint) (bool, error) {
	for i := range s.items {
		if s.items[i].ID == id {
			s.items = append(s.items[:i], s.items[i+1:]...)
			return true, nil
		}
	}
	return false, nil
}

func (s *stubUsers) ListUsers(params userfeature.ListUsersParams) ([]domain.User, error) {
	return s.List(nil, userfeature.ListOptions{WorkspaceID: params.WorkspaceID})
}

func (s *stubUsers) CreateUser(params userfeature.CreateUserParams) (*domain.User, error) {
	u := &domain.User{
		ID:           uint(len(s.items) + 1),
		Email:        params.Body.Email,
		Name:         params.Body.Name,
		PasswordHash: "hashed",
		Role:         domain.UserRole(strings.ToLower(params.Body.Role)),
		WorkspaceID:  params.WorkspaceID,
	}
	s.items = append(s.items, *u)
	return u, nil
}

func (s *stubUsers) UpdateUser(params userfeature.UpdateUserParams) (*domain.User, error) {
	u, err := s.Find(nil, userfeature.FindOptions{ID: &params.UserID})
	if err != nil {
		return nil, err
	}
	u.Role = domain.UserRole(strings.ToLower(params.Body.Role))
	if params.Body.WorkspaceID != nil {
		u.WorkspaceID = params.Body.WorkspaceID
	}
	return u, nil
}

func (s *stubUsers) DeleteUser(params userfeature.DeleteUserParams) error {
	_, err := s.Delete(nil, params.ID, 0)
	return err
}

func newTestService() (*Service, *stubWorkspaces, *stubUsers) {
	ws := &stubWorkspaces{items: []domain.Workspace{{ID: 1, Name: "PT Construct"}}}
	workspaceID := uint(1)
	users := &stubUsers{items: []domain.User{
		{ID: 1, Email: "admin@construct.local", Role: domain.RoleAdmin},
		{ID: 2, Email: "manager@construct.local", Role: domain.RoleManager, WorkspaceID: &workspaceID},
		{ID: 3, Email: "staff@construct.local", Role: domain.RoleMember, WorkspaceID: &workspaceID},
	}}
	return NewService(nil, ws, users), ws, users
}

func TestWorkspaceService_ResolveAccess_Admin_ReturnsWorkspaceManager(t *testing.T) {
	// Arrange
	svc, _, _ := newTestService()

	// Act
	role, err := svc.ResolveAccess(1, 999)

	// Assert
	if err != nil || role != domain.RoleManager {
		t.Fatalf("expected manager role, got %q, err %v", role, err)
	}
}

func TestWorkspaceService_ResolveAccess_Member_ReturnsMemberRole(t *testing.T) {
	// Arrange
	svc, _, _ := newTestService()

	// Act
	role, err := svc.ResolveAccess(3, 1)

	// Assert
	if err != nil || role != domain.RoleMember {
		t.Fatalf("expected member role, got %q, err %v", role, err)
	}
}

func TestWorkspaceService_ResolveAccess_OtherWorkspace_ReturnsError(t *testing.T) {
	// Arrange
	svc, _, _ := newTestService()

	// Act
	_, err := svc.ResolveAccess(3, 999)

	// Assert
	if !errors.Is(err, ErrMemberNotFound) {
		t.Fatalf("expected ErrMemberNotFound, got %v", err)
	}
}

func TestWorkspaceService_ListWorkspaces_Member_ReturnsOnlyOwnWorkspace(t *testing.T) {
	// Arrange
	svc, ws, _ := newTestService()
	ws.items = append(ws.items, domain.Workspace{ID: 2, Name: "Other"})

	// Act
	result, err := svc.ListWorkspaces(ListWorkspacesParams{UserID: 3})

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 1 || result[0].ID != 1 {
		t.Fatalf("expected only workspace 1, got %+v", result)
	}
}

func TestWorkspaceService_ListMembers_WorkspaceUsers_ReturnsOnlyThatWorkspace(t *testing.T) {
	// Arrange
	svc, _, _ := newTestService()

	// Act
	result, err := svc.ListMembers(ListMembersParams{WorkspaceID: 1})

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 2 {
		t.Fatalf("expected manager and member, got %d rows", len(result))
	}
	for _, m := range result {
		if m.Role == domain.RoleAdmin {
			t.Fatal("global admin must not be listed as a workspace member")
		}
	}
}

func TestWorkspaceService_AddMember_ValidInput_SetsWorkspace(t *testing.T) {
	// Arrange
	svc, _, _ := newTestService()

	// Act
	result, err := svc.AddMember(AddMemberParams{
		WorkspaceID: 1,
		Body: AddMemberReq{
			Email: "new@construct.local", Name: "New", Password: "secret", Role: "member",
		},
	})

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.WorkspaceID != 1 || result.UserEmail != "new@construct.local" {
		t.Fatalf("unexpected member: %+v", result)
	}
}

func TestWorkspaceService_AddMember_GlobalAdminRole_ReturnsInvalidRole(t *testing.T) {
	// Arrange
	svc, _, _ := newTestService()

	// Act
	_, err := svc.AddMember(AddMemberParams{
		WorkspaceID: 1,
		Body: AddMemberReq{
			Email: "other@construct.local", Password: "secret", Role: string(domain.RoleAdmin),
		},
	})

	// Assert
	if !errors.Is(err, userfeature.ErrInvalidRole) {
		t.Fatalf("expected ErrInvalidRole, got %v", err)
	}
}

func TestWorkspaceService_RemoveMember_GlobalAdmin_ReturnsNotFound(t *testing.T) {
	// Arrange
	svc, _, _ := newTestService()

	// Act
	deleted, err := svc.RemoveMember(RemoveMemberParams{WorkspaceID: 1, UserID: 1})

	// Assert
	if deleted || !errors.Is(err, ErrMemberNotFound) {
		t.Fatalf("expected ErrMemberNotFound and no deletion, got deleted=%v err=%v", deleted, err)
	}
}

func TestWorkspaceService_UpdateWorkspace_ValidName_ReturnsUpdatedWorkspace(t *testing.T) {
	// Arrange
	svc, _, _ := newTestService()

	// Act
	result, err := svc.UpdateWorkspace(UpdateWorkspaceParams{
		ID:   1,
		Body: UpdateWorkspaceReq{Name: "PT Construct Baru"},
	})

	// Assert
	if err != nil || result.Name != "PT Construct Baru" {
		t.Fatalf("expected updated workspace, got %+v err=%v", result, err)
	}
}

func TestWorkspaceService_UpdateWorkspace_EmptyName_ReturnsError(t *testing.T) {
	// Arrange
	svc, _, _ := newTestService()

	// Act
	_, err := svc.UpdateWorkspace(UpdateWorkspaceParams{
		ID:   1,
		Body: UpdateWorkspaceReq{Name: "  "},
	})

	// Assert
	if !errors.Is(err, ErrNameRequired) {
		t.Fatalf("expected ErrNameRequired, got %v", err)
	}
}

func TestWorkspaceService_DeleteWorkspace_ExistingID_ReturnsTrue(t *testing.T) {
	// Arrange
	svc, _, _ := newTestService()

	// Act
	deleted, err := svc.DeleteWorkspace(DeleteWorkspaceParams{ID: 1})

	// Assert
	if err != nil || !deleted {
		t.Fatalf("expected workspace to be deleted, got deleted=%v err=%v", deleted, err)
	}
}

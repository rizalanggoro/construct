package workspace

import (
	"errors"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"musashi/backend/internal/domain"
	userfeature "musashi/backend/internal/feature/user"
)

var (
	ErrNameRequired       = errors.New("workspace name is required")
	ErrWorkspaceNotFound  = errors.New("workspace not found")
	ErrEmailRequired      = errors.New("email is required")
	ErrUserNotFound       = errors.New("user not found")
	ErrAlreadyMember      = errors.New("user is already a member of this workspace")
	ErrMemberNotFound     = errors.New("member not found")
	ErrInvalidCredentials = errors.New("invalid email or password")
)

// Service owns tenant and workspace user management.
type Service struct {
	db         *gorm.DB
	workspaces WorkspaceRepository
	users      userfeature.Repository
}

func NewService(
	db *gorm.DB,
	workspaces WorkspaceRepository,
	users userfeature.Repository,
) *Service {
	return &Service{db: db, workspaces: workspaces, users: users}
}

func toMemberItem(u *domain.User, workspaceID uint) MemberItem {
	return MemberItem{
		ID:          u.ID,
		CreatedAt:   u.CreatedAt,
		UpdatedAt:   u.UpdatedAt,
		WorkspaceID: workspaceID,
		UserID:      u.ID,
		UserName:    u.Name,
		UserEmail:   u.Email,
		Role:        u.Role,
	}
}

// ResolveAccess is the WorkspaceAccess callback used by the HTTP middleware.
// A global admin is treated as a manager of every workspace.
func (s *Service) ResolveAccess(userID uint, workspaceID uint) (domain.UserRole, error) {
	u, err := s.users.Find(s.db, userfeature.FindOptions{ID: &userID})
	if err != nil {
		return "", err
	}
	if u.Role == domain.RoleSuperAdmin {
		return domain.RoleAdmin, nil
	}
	if u.WorkspaceID == nil || *u.WorkspaceID != workspaceID {
		return "", ErrMemberNotFound
	}
	return u.Role, nil
}

type ListWorkspacesParams struct {
	UserID       uint
	IsSuperAdmin bool
}

func (s *Service) ListWorkspaces(params ListWorkspacesParams) ([]WorkspaceItem, error) {
	u, err := s.users.Find(s.db, userfeature.FindOptions{ID: &params.UserID})
	if err != nil {
		return nil, err
	}
	role := u.Role
	if role == domain.RoleSuperAdmin {
		role = domain.RoleAdmin
	}
	if params.IsSuperAdmin {
		all, err := s.workspaces.List(s.db, ListOptions{})
		if err != nil {
			return nil, err
		}
		result := make([]WorkspaceItem, len(all))
		for i := range all {
			result[i] = WorkspaceItem{Workspace: all[i], Role: role}
		}
		return result, nil
	}
	if u.WorkspaceID == nil {
		return []WorkspaceItem{}, nil
	}
	w, err := s.workspaces.Find(s.db, FindOptions{ID: *u.WorkspaceID})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return []WorkspaceItem{}, nil
		}
		return nil, err
	}
	return []WorkspaceItem{{Workspace: *w, Role: role}}, nil
}

type CreateWorkspaceParams struct {
	Body CreateWorkspaceReq
}

func (s *Service) CreateWorkspace(params CreateWorkspaceParams) (*domain.Workspace, error) {
	name := strings.TrimSpace(params.Body.Name)
	if name == "" {
		return nil, ErrNameRequired
	}
	w := &domain.Workspace{Name: name}
	if err := s.workspaces.Create(s.db, w); err != nil {
		return nil, err
	}
	return w, nil
}

type UpdateWorkspaceParams struct {
	ID   uint
	Body UpdateWorkspaceReq
}

func (s *Service) UpdateWorkspace(params UpdateWorkspaceParams) (*domain.Workspace, error) {
	name := strings.TrimSpace(params.Body.Name)
	if name == "" {
		return nil, ErrNameRequired
	}
	w, err := s.workspaces.Find(s.db, FindOptions{ID: params.ID})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrWorkspaceNotFound
		}
		return nil, err
	}
	w.Name = name
	if err := s.workspaces.Update(s.db, w); err != nil {
		return nil, err
	}
	return w, nil
}

type DeleteWorkspaceParams struct {
	ID uint
}

func (s *Service) DeleteWorkspace(params DeleteWorkspaceParams) (bool, error) {
	return s.workspaces.Delete(s.db, params.ID, 0)
}

type ListMembersParams struct {
	WorkspaceID  uint
	CallerUserID uint
}

func (s *Service) ListMembers(params ListMembersParams) ([]MemberItem, error) {
	users, err := s.users.List(s.db, userfeature.ListOptions{
		WorkspaceID: &params.WorkspaceID,
	})
	if err != nil {
		return nil, err
	}
	result := make([]MemberItem, 0, len(users))
	for _, u := range users {
		if u.WorkspaceID == nil || *u.WorkspaceID != params.WorkspaceID {
			continue
		}
		result = append(result, toMemberItem(&u, params.WorkspaceID))
	}
	return result, nil
}

// createMember persists a new user directly through the repository.
func (s *Service) createMember(workspaceID uint, name, email, password, role string) (*domain.User, error) {
	if password == "" {
		return nil, userfeature.ErrPasswordRequired
	}
	if _, err := s.users.Find(s.db, userfeature.FindOptions{Email: &email}); err == nil {
		return nil, userfeature.ErrUserAlreadyExists
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	u := &domain.User{
		Name:         name,
		Email:        email,
		PasswordHash: string(hash),
		Role:         domain.UserRole(role),
		WorkspaceID:  &workspaceID,
	}
	if err := s.users.Create(s.db, u); err != nil {
		return nil, err
	}
	return u, nil
}

type AddMemberParams struct {
	WorkspaceID        uint
	CallerIsSuperAdmin bool
	Body               AddMemberReq
}

func (s *Service) AddMember(params AddMemberParams) (*MemberItem, error) {
	email := strings.TrimSpace(params.Body.Email)
	if email == "" {
		return nil, ErrEmailRequired
	}
	role := strings.ToLower(strings.TrimSpace(params.Body.Role))
	if role == "" {
		role = string(domain.RoleMember)
	}
	if role == string(domain.RoleSuperAdmin) && !params.CallerIsSuperAdmin {
		return nil, userfeature.ErrInvalidRole
	}
	u, err := s.createMember(
		params.WorkspaceID,
		strings.TrimSpace(params.Body.Name),
		email,
		params.Body.Password,
		role,
	)
	if err != nil {
		return nil, err
	}
	item := toMemberItem(u, params.WorkspaceID)
	return &item, nil
}

type UpdateMemberRoleParams struct {
	WorkspaceID uint
	UserID      uint
	Body        UpdateMemberRoleReq
}

func (s *Service) UpdateMemberRole(params UpdateMemberRoleParams) (*MemberItem, error) {
	u, err := s.users.Find(s.db, userfeature.FindOptions{ID: &params.UserID})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrMemberNotFound
		}
		return nil, err
	}
	if u.Role == domain.RoleSuperAdmin || u.WorkspaceID == nil || *u.WorkspaceID != params.WorkspaceID {
		return nil, ErrMemberNotFound
	}

	role := strings.ToLower(strings.TrimSpace(params.Body.Role))
	if role != string(domain.RoleAdmin) && role != string(domain.RoleMember) {
		return nil, userfeature.ErrInvalidRole
	}

	if params.Body.Name != nil {
		name := strings.TrimSpace(*params.Body.Name)
		if name == "" {
			return nil, userfeature.ErrNameRequired
		}
		u.Name = name
	}
	if params.Body.Email != nil {
		email := strings.TrimSpace(*params.Body.Email)
		if email == "" {
			return nil, userfeature.ErrEmailRequired
		}
		if email != u.Email {
			existing, err := s.users.Find(s.db, userfeature.FindOptions{Email: &email})
			if err == nil && existing.ID != u.ID {
				return nil, userfeature.ErrUserAlreadyExists
			}
			if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, err
			}
			u.Email = email
		}
	}
	if params.Body.Password != nil && *params.Body.Password != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(*params.Body.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		u.PasswordHash = string(hash)
	}
	u.Role = domain.UserRole(role)

	if err := s.users.Update(s.db, u); err != nil {
		return nil, err
	}
	item := toMemberItem(u, params.WorkspaceID)
	return &item, nil
}

type RemoveMemberParams struct {
	WorkspaceID        uint
	UserID             uint
	CallerIsSuperAdmin bool
}

func (s *Service) RemoveMember(params RemoveMemberParams) (bool, error) {
	u, err := s.users.Find(s.db, userfeature.FindOptions{ID: &params.UserID})
	if err != nil || u.Role == domain.RoleSuperAdmin {
		return false, ErrMemberNotFound
	}
	if u.WorkspaceID == nil || *u.WorkspaceID != params.WorkspaceID {
		return false, ErrMemberNotFound
	}
	deleted, err := s.users.Delete(s.db, params.UserID, 0)
	if err != nil {
		return false, err
	}
	if !deleted {
		return false, ErrMemberNotFound
	}
	return true, nil
}

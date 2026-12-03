package user

import (
	"errors"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"musashi/backend/internal/domain"
)

var (
	ErrNameRequired      = errors.New("name is required")
	ErrEmailRequired     = errors.New("email is required")
	ErrPasswordRequired  = errors.New("password is required")
	ErrInvalidRole       = errors.New("invalid role")
	ErrUserNotFound      = errors.New("user not found")
	ErrUserAlreadyExists = errors.New("user with that email already exists")
	ErrWorkspaceRequired = errors.New("workspace is required for this role")
	ErrAdminHasWorkspace = errors.New("global admin cannot belong to a workspace")
	ErrWorkspaceMismatch = errors.New("user does not belong to this workspace")
	ErrCannotManageAdmin = errors.New("global admin cannot be managed here")
)

// Service owns global user account management.
type Service struct {
	db   *gorm.DB
	repo Repository
}

func NewService(db *gorm.DB, repo Repository) *Service {
	return &Service{db: db, repo: repo}
}

type ListUsersParams struct {
	WorkspaceID *uint
	Include     []string
	Keyword     string
}

func (s *Service) ListUsers(params ListUsersParams) ([]domain.User, error) {
	opts := ListOptions{
		WorkspaceID: params.WorkspaceID,
		Keyword:     params.Keyword,
	}
	for _, name := range params.Include {
		switch name {
		case "workspace":
			opts.IncludeWorkspace = true
		}
	}
	return s.repo.List(s.db, opts)
}

type CreateUserParams struct {
	WorkspaceID *uint
	Body        CreateUserReq
}

func (s *Service) CreateUser(params CreateUserParams) (*domain.User, error) {
	email := strings.TrimSpace(params.Body.Email)
	if email == "" {
		return nil, ErrEmailRequired
	}
	password := params.Body.Password
	if password == "" {
		return nil, ErrPasswordRequired
	}
	role := domain.UserRole(strings.ToLower(strings.TrimSpace(params.Body.Role)))
	if role == "" {
		role = domain.RoleMember
	}
	if role != domain.RoleMember && role != domain.RoleAdmin && role != domain.RoleSuperAdmin {
		return nil, ErrInvalidRole
	}
	if role == domain.RoleSuperAdmin {
		if params.WorkspaceID != nil {
			return nil, ErrAdminHasWorkspace
		}
	} else if params.WorkspaceID == nil {
		return nil, ErrWorkspaceRequired
	}
	if _, err := s.repo.Find(s.db, FindOptions{Email: &email}); err == nil {
		return nil, ErrUserAlreadyExists
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	u := &domain.User{
		Email:        email,
		Name:         strings.TrimSpace(params.Body.Name),
		PasswordHash: string(hash),
		Role:         role,
		WorkspaceID:  params.WorkspaceID,
	}
	if err := s.repo.Create(s.db, u); err != nil {
		return nil, err
	}
	return u, nil
}

type UpdateUserParams struct {
	UserID uint
	Body   UpdateUserReq
}

func (s *Service) UpdateUser(params UpdateUserParams) (*domain.User, error) {
	role := domain.UserRole(strings.ToLower(strings.TrimSpace(params.Body.Role)))
	if role != "" && role != domain.RoleSuperAdmin && role != domain.RoleAdmin && role != domain.RoleMember {
		return nil, ErrInvalidRole
	}

	u, err := s.repo.Find(s.db, FindOptions{ID: &params.UserID})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	if params.Body.Name != nil {
		name := strings.TrimSpace(*params.Body.Name)
		if name == "" {
			return nil, ErrNameRequired
		}
		u.Name = name
	}
	if params.Body.Email != nil {
		email := strings.TrimSpace(*params.Body.Email)
		if email == "" {
			return nil, ErrEmailRequired
		}
		if email != u.Email {
			existing, err := s.repo.Find(s.db, FindOptions{Email: &email})
			if err == nil && existing.ID != u.ID {
				return nil, ErrUserAlreadyExists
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
	if role != "" {
		u.Role = role
	}

	if u.Role == domain.RoleSuperAdmin {
		if params.Body.WorkspaceID != nil {
			return nil, ErrAdminHasWorkspace
		}
		u.WorkspaceID = nil
	} else {
		workspaceID := params.Body.WorkspaceID
		if workspaceID == nil {
			workspaceID = u.WorkspaceID
		}
		if workspaceID == nil {
			return nil, ErrWorkspaceRequired
		}
		u.WorkspaceID = workspaceID
	}

	if err := s.repo.Update(s.db, u); err != nil {
		return nil, err
	}
	return u, nil
}

type DeleteUserParams struct {
	ID          uint
	WorkspaceID *uint
}

func (s *Service) DeleteUser(params DeleteUserParams) error {
	u, err := s.repo.Find(s.db, FindOptions{ID: &params.ID})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrUserNotFound
		}
		return err
	}
	if params.WorkspaceID != nil {
		if u.Role == domain.RoleSuperAdmin {
			return ErrCannotManageAdmin
		}
		if u.WorkspaceID == nil || *u.WorkspaceID != *params.WorkspaceID {
			return ErrWorkspaceMismatch
		}
	}
	_, err = s.repo.Delete(s.db, params.ID, 0)
	return err
}

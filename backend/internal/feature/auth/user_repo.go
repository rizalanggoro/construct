package auth

import (
	"errors"

	"gorm.io/gorm"

	"musashi/backend/internal/crud"
	"musashi/backend/internal/domain"
	"musashi/backend/internal/model"
)

var (
	ErrFindRequiresIDOrEmail = errors.New("provide id or email")
	ErrFindAmbiguousUser     = errors.New("provide only one of id or email")
)

type UserFindOptions struct {
	ID    *uint
	Email *string
}

type UserListOptions struct{}

type UserRepository = crud.Repository[domain.User, UserFindOptions, UserListOptions]

type userRepository struct{}

func NewUserRepository() UserRepository {
	return &userRepository{}
}

func (r *userRepository) Find(db *gorm.DB, opts UserFindOptions) (*domain.User, error) {
	if opts.ID == nil && opts.Email == nil {
		return nil, ErrFindRequiresIDOrEmail
	}
	if opts.ID != nil && opts.Email != nil {
		return nil, ErrFindAmbiguousUser
	}

	query := db.Model(&model.User{})
	if opts.ID != nil {
		query = query.Where("id = ?", *opts.ID)
	} else {
		query = query.Where("lower(email) = lower(?)", *opts.Email)
	}

	var u model.User
	if err := query.First(&u).Error; err != nil {
		return nil, err
	}
	return u.ToDomain(), nil
}

func (r *userRepository) Create(db *gorm.DB, entity *domain.User) error {
	return ErrNotImplemented
}

func (r *userRepository) List(db *gorm.DB, opts UserListOptions) ([]domain.User, error) {
	return nil, ErrNotImplemented
}

func (r *userRepository) Update(db *gorm.DB, entity *domain.User) error {
	return ErrNotImplemented
}

func (r *userRepository) Delete(db *gorm.DB, id uint) (bool, error) {
	return false, ErrNotImplemented
}

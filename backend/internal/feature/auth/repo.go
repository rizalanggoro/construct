package auth

import (
	"strings"

	"gorm.io/gorm"

	"musashi/backend/internal/domain"
	"musashi/backend/internal/model"
)

type Repository interface {
	FindByEmail(db *gorm.DB, email string) (*domain.User, error)
	FindByID(db *gorm.DB, id uint) (*domain.User, error)
}

type repository struct{}

func NewRepository() Repository {
	return &repository{}
}

func (r *repository) FindByEmail(db *gorm.DB, email string) (*domain.User, error) {
	var u model.User
	if err := db.Where("lower(email) = ?", strings.ToLower(email)).First(&u).Error; err != nil {
		return nil, err
	}
	return u.ToDomain(), nil
}

func (r *repository) FindByID(db *gorm.DB, id uint) (*domain.User, error) {
	var u model.User
	if err := db.First(&u, id).Error; err != nil {
		return nil, err
	}
	return u.ToDomain(), nil
}

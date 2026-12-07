package auth

import (
	"errors"

	"gorm.io/gorm"

	"construct/backend/internal/crud"
	"construct/backend/internal/domain"
	"construct/backend/internal/model"
)

var (
	ErrFindRequiresIDOrToken = errors.New("provide id or token")
	ErrFindAmbiguous         = errors.New("provide only one of id or token")
	ErrNotImplemented        = errors.New("not implemented")
)

type RefreshTokenFindOptions struct {
	ID    *uint
	Token *string
}

type RefreshTokenListOptions struct{}

type RefreshTokenRepository = crud.Repository[domain.RefreshToken, RefreshTokenFindOptions, RefreshTokenListOptions]

type refreshTokenRepository struct{}

func NewRefreshTokenRepository() RefreshTokenRepository {
	return &refreshTokenRepository{}
}

func (r *refreshTokenRepository) Create(db *gorm.DB, entity *domain.RefreshToken) error {
	m := model.FromRefreshTokenDomain(entity)
	if err := db.Create(m).Error; err != nil {
		return err
	}
	*entity = *m.ToDomain()
	return nil
}

func (r *refreshTokenRepository) Find(db *gorm.DB, opts RefreshTokenFindOptions) (*domain.RefreshToken, error) {
	if opts.ID == nil && opts.Token == nil {
		return nil, ErrFindRequiresIDOrToken
	}
	if opts.ID != nil && opts.Token != nil {
		return nil, ErrFindAmbiguous
	}

	query := db.Model(&model.RefreshToken{})
	if opts.ID != nil {
		query = query.Where("id = ?", *opts.ID)
	} else {
		query = query.Where("token = ?", *opts.Token)
	}

	var m model.RefreshToken
	if err := query.First(&m).Error; err != nil {
		return nil, err
	}
	return m.ToDomain(), nil
}

func (r *refreshTokenRepository) List(db *gorm.DB, opts RefreshTokenListOptions) ([]domain.RefreshToken, error) {
	return nil, ErrNotImplemented
}

func (r *refreshTokenRepository) Update(db *gorm.DB, entity *domain.RefreshToken) error {
	return ErrNotImplemented
}

func (r *refreshTokenRepository) Delete(db *gorm.DB, id uint, workspaceID uint) (bool, error) {
	// Refresh tokens are global; workspaceID is ignored.
	res := db.Delete(&model.RefreshToken{}, id)
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

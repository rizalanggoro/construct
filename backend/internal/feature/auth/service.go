package auth

import (
	"errors"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"construct/backend/internal/domain"
	userfeature "construct/backend/internal/feature/user"
	"construct/backend/internal/platform/config"
)

// UserRepository is the user lookup contract required by the auth service.
type UserRepository interface {
	Find(db *gorm.DB, opts userfeature.FindOptions) (*domain.User, error)
}

const RefreshCookieName = "construct_refresh_token"

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrTokenExpired       = errors.New("token expired")
	ErrInvalidToken       = errors.New("invalid token format")
	ErrInvalidSignature   = errors.New("invalid signature")
)

type Claims struct {
	jwt.RegisteredClaims
	Email string          `json:"email,omitempty"`
	Name  string          `json:"name,omitempty"`
	Role  domain.UserRole `json:"role,omitempty"`
}

type Service struct {
	db          *gorm.DB
	userRepo    UserRepository
	refreshRepo RefreshTokenRepository
	cfg         config.Config
}

func NewService(db *gorm.DB, userRepo UserRepository, refreshRepo RefreshTokenRepository, cfg config.Config) *Service {
	return &Service{db: db, userRepo: userRepo, refreshRepo: refreshRepo, cfg: cfg}
}

func (s *Service) signToken(user *domain.User) (string, error) {
	now := time.Now()
	claims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatUint(uint64(user.ID), 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.cfg.JWTAccessTTL)),
			ID:        uuid.NewString(),
		},
		Email: user.Email,
		Name:  user.Name,
		Role:  user.Role,
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(s.cfg.JWTAccessSecret))
}

type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"-"`
	ExpiresIn    int    `json:"expires_in"`
}

func (s *Service) issuePair(db *gorm.DB, user *domain.User) (*TokenPair, error) {
	access, err := s.signToken(user)
	if err != nil {
		return nil, err
	}
	refresh := &domain.RefreshToken{
		UserID:    user.ID,
		Token:     uuid.NewString(),
		ExpiresAt: time.Now().Add(s.cfg.JWTRefreshTTL),
	}
	if err := s.refreshRepo.Create(db, refresh); err != nil {
		return nil, err
	}
	return &TokenPair{
		AccessToken:  access,
		RefreshToken: refresh.Token,
		ExpiresIn:    int(s.cfg.JWTAccessTTL.Seconds()),
	}, nil
}

func (s *Service) parseToken(token string) (*SessionPayload, error) {
	claims := &Claims{}
	parsed, err := jwt.ParseWithClaims(token, claims, func(t *jwt.Token) (interface{}, error) {
		if t.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, ErrInvalidSignature
		}
		return []byte(s.cfg.JWTAccessSecret), nil
	})
	if err != nil {
		switch {
		case errors.Is(err, jwt.ErrTokenExpired):
			return nil, ErrTokenExpired
		case errors.Is(err, jwt.ErrTokenSignatureInvalid):
			return nil, ErrInvalidSignature
		default:
			return nil, ErrInvalidToken
		}
	}
	if !parsed.Valid || claims.ExpiresAt == nil || claims.Subject == "" {
		return nil, ErrInvalidToken
	}
	id, err := strconv.ParseUint(claims.Subject, 10, 64)
	if err != nil {
		return nil, ErrInvalidToken
	}
	return &SessionPayload{
		UserID:    uint(id),
		Email:     claims.Email,
		Name:      claims.Name,
		Role:      claims.Role,
		ExpiresAt: claims.ExpiresAt.Unix(),
	}, nil
}

type LoginParams struct {
	Body LoginReq
}

func (s *Service) Login(params LoginParams) (*domain.User, *TokenPair, error) {
	email := params.Body.Email
	user, err := s.userRepo.Find(s.db, userfeature.FindOptions{Email: &email})
	if err != nil {
		return nil, nil, ErrInvalidCredentials
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(params.Body.Password)); err != nil {
		return nil, nil, ErrInvalidCredentials
	}

	pair, err := s.issuePair(s.db, user)
	if err != nil {
		return nil, nil, err
	}
	return user, pair, nil
}

type RefreshParams struct {
	Token string
}

func (s *Service) Refresh(params RefreshParams) (*domain.User, *TokenPair, error) {
	var user *domain.User
	var pair *TokenPair

	fn := func(tx *gorm.DB) error {
		stored, err := s.refreshRepo.Find(tx, RefreshTokenFindOptions{Token: &params.Token})
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrInvalidToken
			}
			return err
		}
		if time.Now().After(stored.ExpiresAt) {
			if _, err := s.refreshRepo.Delete(tx, stored.ID, 0); err != nil {
				return err
			}
			return ErrInvalidToken
		}

		user, err = s.userRepo.Find(tx, userfeature.FindOptions{ID: &stored.UserID})
		if err != nil {
			return err
		}
		if _, err := s.refreshRepo.Delete(tx, stored.ID, 0); err != nil {
			return err
		}

		pair, err = s.issuePair(tx, user)
		return err
	}

	var err error
	if s.db == nil {
		err = fn(nil)
	} else {
		err = s.db.Transaction(fn)
	}
	if err != nil {
		return nil, nil, err
	}
	return user, pair, nil
}

type LogoutParams struct {
	Token string
}

func (s *Service) Logout(params LogoutParams) error {
	if params.Token == "" {
		return nil
	}
	stored, err := s.refreshRepo.Find(s.db, RefreshTokenFindOptions{Token: &params.Token})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return err
	}
	_, err = s.refreshRepo.Delete(s.db, stored.ID, 0)
	return err
}

type ParseTokenParams struct {
	Token string
}

func (s *Service) ParseToken(params ParseTokenParams) (*SessionPayload, error) {
	return s.parseToken(params.Token)
}

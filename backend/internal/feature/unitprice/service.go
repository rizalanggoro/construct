package unitprice

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"gorm.io/gorm"

	"musashi/backend/internal/domain"
	"musashi/backend/internal/feature/unitpricecategory"
)

var (
	ErrUnitPriceNotFound    = errors.New("unit price not found")
	ErrRequiredFields       = errors.New("work item and unit are required")
	ErrCodeAlreadyExists    = errors.New("unit price with that code already exists")
	ErrReferencedByAhspItem = errors.New("cannot delete unit price: referenced by one or more AHSP items")
	ErrCategoryNotFound     = errors.New("unit price category not found")
)

// CategoryRepository is the minimal contract needed to resolve a category code
// and its auto-generated code prefix. The db handle is passed per call so the
// service can share its transaction scope with the category repository.
type CategoryRepository interface {
	Find(db *gorm.DB, opts unitpricecategory.FindOptions) (*domain.UnitPriceCategoryRecord, error)
}

type Service interface {
	List(q, category string) ([]UnitPriceDTO, error)
	Create(input CreateUnitPriceInput) (*UnitPriceDTO, error)
	Update(id uint, input UpdateUnitPriceInput) (*UnitPriceDTO, error)
	Delete(id uint) error
}

type service struct {
	db         *gorm.DB
	repo       Repository
	categories CategoryRepository
}

func NewService(db *gorm.DB, repo Repository, categories CategoryRepository) Service {
	return &service{db: db, repo: repo, categories: categories}
}

func (s *service) List(q, category string) ([]UnitPriceDTO, error) {
	items, err := s.repo.List(s.db, ListOptions{
		Keyword:  strings.TrimSpace(q),
		Category: strings.TrimSpace(category),
	})
	if err != nil {
		return nil, err
	}

	data := make([]UnitPriceDTO, len(items))
	for i := range items {
		data[i] = toDTO(&items[i])
	}
	return data, nil
}

func (s *service) resolveCategory(code string) (*domain.UnitPriceCategoryRecord, error) {
	category, err := s.categories.Find(s.db, unitpricecategory.FindOptions{Code: &code})
	if err != nil || category == nil {
		if errors.Is(err, gorm.ErrRecordNotFound) || err == nil {
			return nil, ErrCategoryNotFound
		}
		return nil, err
	}
	return category, nil
}

func (s *service) Create(input CreateUnitPriceInput) (*UnitPriceDTO, error) {
	code := strings.TrimSpace(input.Code)
	if input.WorkItem == "" || input.Unit == "" {
		return nil, ErrRequiredFields
	}

	category, err := s.resolveCategory(input.Category)
	if err != nil {
		return nil, err
	}

	if code == "" {
		prefix := category.CodePrefix
		if prefix == "" {
			prefix = "UP"
		}
		for i := 1; ; i++ {
			candidate := fmt.Sprintf("%s-%03d", prefix, i)
			existing, err := s.repo.Find(s.db, FindOptions{Code: &candidate})
			if err != nil || existing == nil {
				code = candidate
				break
			}
		}
	} else {
		existing, err := s.repo.Find(s.db, FindOptions{Code: &code})
		if err == nil && existing != nil {
			return nil, fmt.Errorf("%w: '%s'", ErrCodeAlreadyExists, code)
		}
	}

	price, _ := strconv.ParseInt(input.UnitPrice, 10, 64)

	item := domain.UnitPrice{
		Code:      code,
		Category:  domain.UnitPriceCategory(category.Code),
		WorkItem:  input.WorkItem,
		Unit:      input.Unit,
		UnitPrice: price,
		Note:      input.Note,
	}

	if err := s.repo.Create(s.db, &item); err != nil {
		return nil, err
	}

	dto := toDTO(&item)
	return &dto, nil
}

func (s *service) Update(id uint, input UpdateUnitPriceInput) (*UnitPriceDTO, error) {
	item, err := s.repo.Find(s.db, FindOptions{ID: &id})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUnitPriceNotFound
		}
		return nil, err
	}

	if input.Code != nil {
		newCode := strings.TrimSpace(*input.Code)
		if newCode != "" && !strings.EqualFold(newCode, item.Code) {
			existing, err := s.repo.Find(s.db, FindOptions{Code: &newCode, ExcludeID: &id})
			if err == nil && existing != nil {
				return nil, fmt.Errorf("%w: '%s'", ErrCodeAlreadyExists, newCode)
			}
			item.Code = newCode
		}
	}
	if input.Category != nil {
		category, err := s.resolveCategory(*input.Category)
		if err != nil {
			return nil, err
		}
		item.Category = domain.UnitPriceCategory(category.Code)
	}
	if input.WorkItem != nil {
		item.WorkItem = *input.WorkItem
	}
	if input.Unit != nil {
		item.Unit = *input.Unit
	}
	if input.UnitPrice != nil {
		p, _ := strconv.ParseInt(*input.UnitPrice, 10, 64)
		item.UnitPrice = p
	}
	if input.Note != nil {
		item.Note = *input.Note
	}

	if err := s.repo.Update(s.db, item); err != nil {
		return nil, err
	}

	dto := toDTO(item)
	return &dto, nil
}

func (s *service) Delete(id uint) error {
	count, err := s.repo.CountAhspUsage(s.db, id)
	if err != nil {
		return err
	}
	if count > 0 {
		return ErrReferencedByAhspItem
	}

	deleted, err := s.repo.Delete(s.db, id)
	if err != nil {
		return err
	}
	if !deleted {
		return ErrUnitPriceNotFound
	}
	return nil
}

package unitprice

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"gorm.io/gorm"

	"construct/backend/internal/crud"
	"construct/backend/internal/domain"
	"construct/backend/internal/feature/unitpricecategory"
)

var (
	ErrUnitPriceNotFound    = errors.New("unit price not found")
	ErrRequiredFields       = errors.New("work item and unit are required")
	ErrCodeAlreadyExists    = errors.New("unit price with that code already exists")
	ErrReferencedByAhspItem = errors.New("cannot delete unit price: referenced by one or more AHSP items")
	ErrCategoryNotFound     = errors.New("unit price category not found")
)

type Service struct {
	db         *gorm.DB
	repo       Repository
	categories unitpricecategory.Repository
}

func NewService(
	db *gorm.DB,
	repo Repository,
	categories unitpricecategory.Repository,
) *Service {
	return &Service{
		db:         db,
		repo:       repo,
		categories: categories,
	}
}

type ListParams struct {
	WorkspaceID uint
	Keyword     string
	Category    string
	Pagination  *crud.PaginationParams
}

func (s *Service) List(params ListParams) (*UnitPriceListRes, error) {
	opts := ListOptions{
		WorkspaceID: params.WorkspaceID,
		Keyword:     strings.TrimSpace(params.Keyword),
		Category:    strings.TrimSpace(params.Category),
	}
	page, pageSize := 0, 0
	if params.Pagination != nil {
		p := params.Pagination.Normalize()
		opts.Paginate = true
		opts.Page = p.Page
		opts.PerPage = p.PageSize
		page, pageSize = p.Page, p.PageSize
	}

	items, err := s.repo.List(s.db, opts)
	if err != nil {
		return nil, err
	}
	total, err := s.repo.Count(s.db, opts)
	if err != nil {
		return nil, err
	}

	data := make([]UnitPriceDTO, len(items))
	for i := range items {
		data[i] = toDTO(&items[i])
	}

	res := toListRes(data, page, pageSize, total)
	return &res, nil
}

func (s *Service) resolveCategory(code string, workspaceID uint) (*domain.UnitPriceCategoryRecord, error) {
	category, err := s.categories.Find(s.db, unitpricecategory.FindOptions{
		WorkspaceID: workspaceID,
		Code:        &code,
	})
	if err != nil || category == nil {
		if errors.Is(err, gorm.ErrRecordNotFound) || err == nil {
			return nil, ErrCategoryNotFound
		}
		return nil, err
	}
	return category, nil
}

type CreateParams struct {
	WorkspaceID uint
	Body        CreateUnitPriceInput
}

func (s *Service) Create(params CreateParams) (*UnitPriceDTO, error) {
	input := params.Body
	code := strings.TrimSpace(input.Code)
	if input.WorkItem == "" || input.Unit == "" {
		return nil, ErrRequiredFields
	}

	category, err := s.resolveCategory(input.Category, params.WorkspaceID)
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
			existing, err := s.repo.Find(s.db, FindOptions{
				WorkspaceID: params.WorkspaceID,
				Code:        &candidate,
			})
			if err != nil || existing == nil {
				code = candidate
				break
			}
		}
	} else {
		existing, err := s.repo.Find(s.db, FindOptions{
			WorkspaceID: params.WorkspaceID,
			Code:        &code,
		})
		if err == nil && existing != nil {
			return nil, fmt.Errorf("%w: '%s'", ErrCodeAlreadyExists, code)
		}
	}

	price, _ := strconv.ParseInt(input.UnitPrice, 10, 64)

	item := domain.UnitPrice{
		WorkspaceID: params.WorkspaceID,
		Code:        code,
		Category:    domain.UnitPriceCategory(category.Code),
		WorkItem:    input.WorkItem,
		Unit:        input.Unit,
		UnitPrice:   price,
		Note:        input.Note,
	}

	if err := s.repo.Create(s.db, &item); err != nil {
		return nil, err
	}

	dto := toDTO(&item)
	return &dto, nil
}

type UpdateParams struct {
	WorkspaceID uint
	ID          uint
	Body        UpdateUnitPriceInput
}

func (s *Service) Update(params UpdateParams) (*UnitPriceDTO, error) {
	input := params.Body
	id := params.ID
	item, err := s.repo.Find(s.db, FindOptions{ID: &id, WorkspaceID: params.WorkspaceID})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUnitPriceNotFound
		}
		return nil, err
	}

	if input.Code != nil {
		newCode := strings.TrimSpace(*input.Code)
		if newCode != "" && !strings.EqualFold(newCode, item.Code) {
			existing, err := s.repo.Find(s.db, FindOptions{
				WorkspaceID: params.WorkspaceID,
				Code:        &newCode,
				ExcludeID:   &id,
			})
			if err == nil && existing != nil {
				return nil, fmt.Errorf("%w: '%s'", ErrCodeAlreadyExists, newCode)
			}
			item.Code = newCode
		}
	}
	if input.Category != nil {
		category, err := s.resolveCategory(*input.Category, params.WorkspaceID)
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

type DeleteParams struct {
	WorkspaceID uint
	ID          uint
}

func (s *Service) Delete(params DeleteParams) error {
	count, err := s.repo.CountAhspUsage(s.db, params.ID, params.WorkspaceID)
	if err != nil {
		return err
	}
	if count > 0 {
		return ErrReferencedByAhspItem
	}

	deleted, err := s.repo.Delete(s.db, params.ID, params.WorkspaceID)
	if err != nil {
		return err
	}
	if !deleted {
		return ErrUnitPriceNotFound
	}
	return nil
}

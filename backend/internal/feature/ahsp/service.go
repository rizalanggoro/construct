package ahsp

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"gorm.io/gorm"

	"construct/backend/internal/crud"
	"construct/backend/internal/domain"
	"construct/backend/internal/model"
	"construct/backend/utils"
)

var (
	ErrAhspNotFound               = errors.New("ahsp not found")
	ErrCodeAlreadyExists          = errors.New("ahsp with that code already exists")
	ErrRequiredFields             = errors.New("work item and unit are required")
	ErrUnitPriceNotFound          = errors.New("unit price not found")
	ErrUnitPriceWorkspaceMismatch = errors.New("referenced unit price belongs to another workspace")
)

// unitPriceLookup resolves a referenced unit price so its workspace can be
// checked. It is a field on Service so unit tests can supply a mock without a
// database handle.
type unitPriceLookup func(tx *gorm.DB, workspaceID uint, id uint) (*domain.UnitPrice, error)

type Service struct {
	db              *gorm.DB
	repo            Repository
	lookupUnitPrice unitPriceLookup
}

func NewService(
	db *gorm.DB,
	repo Repository,
) *Service {
	s := &Service{db: db, repo: repo}
	s.lookupUnitPrice = defaultUnitPriceLookup(db)
	return s
}

// defaultUnitPriceLookup looks up the referenced unit price without scoping by
// workspace: the caller compares its WorkspaceID and rejects cross-tenant refs.
func defaultUnitPriceLookup(db *gorm.DB) unitPriceLookup {
	return func(tx *gorm.DB, _ uint, id uint) (*domain.UnitPrice, error) {
		h := tx
		if h == nil {
			h = db
		}
		if h == nil {
			// No database handle: repository mocks own the validation in tests.
			return nil, nil
		}
		var m model.UnitPrice
		if err := h.First(&m, id).Error; err != nil {
			return nil, err
		}
		return m.ToDomain(), nil
	}
}

// validateUnitPriceRefs rejects references to missing or cross-workspace unit
// prices before any AHSP rows are persisted.
func (s *Service) validateUnitPriceRefs(tx *gorm.DB, workspaceID uint, items []domain.AhspItem) error {
	for _, item := range items {
		if item.UnitPriceID == nil {
			continue
		}
		up, err := s.lookupUnitPrice(tx, workspaceID, *item.UnitPriceID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("%w: %d", ErrUnitPriceNotFound, *item.UnitPriceID)
			}
			return err
		}
		if up == nil {
			continue
		}
		if up.WorkspaceID != workspaceID {
			return fmt.Errorf("%w: unit price %d", ErrUnitPriceWorkspaceMismatch, *item.UnitPriceID)
		}
	}
	return nil
}

// withTx runs fn in a transaction when a db handle is available. A nil handle
// is allowed so services can be exercised with repository mocks in unit tests.
func (s *Service) withTx(fn func(tx *gorm.DB) error) error {
	if s.db == nil {
		return fn(nil)
	}
	return s.db.Transaction(fn)
}

func roundHalfUp(val float64) int64 {
	if val < 0 {
		return int64(math.Ceil(val - 0.5))
	}
	return int64(math.Floor(val + 0.5))
}

func calculateAndBuild(workspaceID uint, input CreateAhspInput) (*domain.Ahsp, []domain.AhspItem, error) {
	code := strings.TrimSpace(input.Code)
	if input.WorkItem == "" || input.Unit == "" {
		return nil, nil, ErrRequiredFields
	}

	overheadPct := 10.0
	if input.OverheadProfitPct != "" {
		if p, err := strconv.ParseFloat(input.OverheadProfitPct, 64); err == nil {
			overheadPct = p
		}
	}

	var totalLabor int64
	var totalMaterial int64
	var totalEquipment int64
	var totalCost int64

	items := make([]domain.AhspItem, len(input.Items))
	for i, inItem := range input.Items {
		coef, _ := strconv.ParseFloat(inItem.Coefficient, 64)
		price, _ := strconv.ParseInt(inItem.UnitPrice, 10, 64)
		cost := roundHalfUp(coef * float64(price))
		totalCost += cost

		cat := domain.UnitPriceCategory(inItem.Category)
		switch cat {
		case domain.CategoryLabor:
			totalLabor += cost
		case domain.CategoryMaterials:
			totalMaterial += cost
		case domain.CategoryEquipment:
			totalEquipment += cost
		}

		var upID *uint
		if inItem.UnitPriceID != nil && *inItem.UnitPriceID != "" {
			if parsed, err := utils.ParseID(*inItem.UnitPriceID); err == nil {
				upID = &parsed
			}
		}

		items[i] = domain.AhspItem{
			Category:    cat,
			Sort:        inItem.Sort,
			Description: inItem.Description,
			Code:        inItem.Code,
			Unit:        inItem.Unit,
			Coefficient: coef,
			UnitPrice:   price,
			Cost:        cost,
			UnitPriceID: upID,
		}
	}

	totalCostD := totalCost
	overheadCostE := roundHalfUp((overheadPct / 100.0) * float64(totalCostD))
	unitPriceOfWorkF := totalCostD + overheadCostE

	ahsp := &domain.Ahsp{
		WorkspaceID:       workspaceID,
		Code:              code,
		WorkItem:          input.WorkItem,
		Unit:              input.Unit,
		OverheadProfitPct: overheadPct,
		TotalLabor:        totalLabor,
		TotalMaterial:     totalMaterial,
		TotalEquipment:    totalEquipment,
		TotalCost:         totalCostD,
		UnitPriceOfWork:   unitPriceOfWorkF,
		Note:              input.Note,
	}

	return ahsp, items, nil
}

type ListParams struct {
	WorkspaceID uint
	Keyword     string
	Pagination  *crud.PaginationParams
}

func (s *Service) List(params ListParams) (*AhspListRes, error) {
	opts := ListOptions{
		WorkspaceID: params.WorkspaceID,
		Keyword:     strings.TrimSpace(params.Keyword),
	}
	page, pageSize := 0, 0
	if params.Pagination != nil {
		p := params.Pagination.Normalize()
		opts.Paginate = true
		opts.Page = p.Page
		opts.PerPage = p.PageSize
		page, pageSize = p.Page, p.PageSize
	}

	ahsps, err := s.repo.List(s.db, opts)
	if err != nil {
		return nil, err
	}
	total, err := s.repo.Count(s.db, opts)
	if err != nil {
		return nil, err
	}

	data := make([]AhspDTO, len(ahsps))
	for i := range ahsps {
		data[i] = toAhspDTO(&ahsps[i])
	}

	res := toListRes(data, page, pageSize, total)
	return &res, nil
}

type GetParams struct {
	WorkspaceID uint
	ID          uint
}

func (s *Service) Get(params GetParams) (*AhspDetailDTO, error) {
	a, err := s.repo.FindWithItems(s.db, params.ID, params.WorkspaceID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrAhspNotFound
		}
		return nil, err
	}

	itemsDTO := make([]AhspItemDTO, len(a.Items))
	for i := range a.Items {
		itemsDTO[i] = toItemDTO(&a.Items[i])
	}

	return &AhspDetailDTO{
		AhspDTO: toAhspDTO(a),
		Items:   itemsDTO,
	}, nil
}

type CreateParams struct {
	WorkspaceID uint
	Body        CreateAhspInput
}

func (s *Service) Create(params CreateParams) (*AhspDetailDTO, error) {
	input := params.Body
	ahsp, items, err := calculateAndBuild(params.WorkspaceID, input)
	if err != nil {
		return nil, err
	}

	if ahsp.Code == "" {
		ahsp.Code = utils.GenerateCode("AHSP", func(candidate string) bool {
			existing, err := s.repo.Find(s.db, FindOptions{WorkspaceID: params.WorkspaceID, Code: &candidate})
			return err == nil && existing != nil
		})
	}

	existing, err := s.repo.Find(s.db, FindOptions{WorkspaceID: params.WorkspaceID, Code: &ahsp.Code})
	if err == nil && existing != nil {
		return nil, fmt.Errorf("%w: '%s'", ErrCodeAlreadyExists, ahsp.Code)
	}

	if err := s.withTx(func(tx *gorm.DB) error {
		if err := s.validateUnitPriceRefs(tx, params.WorkspaceID, items); err != nil {
			return err
		}
		if err := s.repo.Create(tx, ahsp); err != nil {
			return err
		}
		return s.repo.CreateItems(tx, ahsp.ID, items)
	}); err != nil {
		return nil, err
	}

	itemsDTO := make([]AhspItemDTO, len(items))
	for i := range items {
		itemsDTO[i] = toItemDTO(&items[i])
	}

	return &AhspDetailDTO{
		AhspDTO: toAhspDTO(ahsp),
		Items:   itemsDTO,
	}, nil
}

type UpdateParams struct {
	WorkspaceID uint
	ID          uint
	Body        CreateAhspInput
}

func (s *Service) Update(params UpdateParams) (*AhspDetailDTO, error) {
	input := params.Body
	id := params.ID
	ahsp, items, err := calculateAndBuild(params.WorkspaceID, input)
	if err != nil {
		return nil, err
	}

	ahsp.ID = id
	if err := s.withTx(func(tx *gorm.DB) error {
		existing, err := s.repo.FindWithItems(tx, id, params.WorkspaceID)
		if err != nil {
			return err
		}
		if strings.TrimSpace(input.Code) == "" {
			ahsp.Code = existing.Code
		}
		if !strings.EqualFold(ahsp.Code, existing.Code) {
			dup, err := s.repo.Find(tx, FindOptions{
				WorkspaceID: params.WorkspaceID,
				Code:        &ahsp.Code,
				ExcludeID:   &id,
			})
			if err == nil && dup != nil {
				return fmt.Errorf("%w: '%s'", ErrCodeAlreadyExists, ahsp.Code)
			}
		}
		if err := s.validateUnitPriceRefs(tx, params.WorkspaceID, items); err != nil {
			return err
		}
		if err := s.repo.Update(tx, ahsp); err != nil {
			return err
		}
		return s.repo.ReplaceItems(tx, id, items)
	}); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrAhspNotFound
		}
		return nil, err
	}

	itemsDTO := make([]AhspItemDTO, len(items))
	for i := range items {
		itemsDTO[i] = toItemDTO(&items[i])
	}

	return &AhspDetailDTO{
		AhspDTO: toAhspDTO(ahsp),
		Items:   itemsDTO,
	}, nil
}

type DeleteParams struct {
	WorkspaceID uint
	ID          uint
}

func (s *Service) Delete(params DeleteParams) error {
	deleted, err := s.repo.Delete(s.db, params.ID, params.WorkspaceID)
	if err != nil {
		return err
	}
	if !deleted {
		return ErrAhspNotFound
	}
	return nil
}

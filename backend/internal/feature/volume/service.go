package volume

import (
	"errors"
	"math"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"construct/backend/internal/domain"
	"construct/backend/utils"
)

var (
	ErrVolumeNotFound          = errors.New("volume row not found")
	ErrRequiredFields          = errors.New("work item and unit are required")
	ErrCrossWorkspaceReference = errors.New("referenced record belongs to a different workspace")
)

// crossWorkspaceRef reports whether a referenced row exists but belongs to a
// different workspace. Missing rows are left to the caller's existing handling.
// A nil db (used by unit tests with mocked repos) skips the check.
func (s *Service) crossWorkspaceRef(table string, id, workspaceID uint) bool {
	if s.db == nil || id == 0 {
		return false
	}
	var owner uint
	if err := s.db.Table(table).Where("id = ?", id).Select("workspace_id").Scan(&owner).Error; err != nil {
		return false
	}
	return owner != 0 && owner != workspaceID
}

type Service struct {
	db   *gorm.DB
	repo Repository
}

func NewService(
	db *gorm.DB,
	repo Repository,
) *Service {
	return &Service{
		db:   db,
		repo: repo,
	}
}

func calcQuantities(formula, unit string, length, width, height *float64, unitWeight float64, customQty *float64) (float64, float64) {
	if unitWeight <= 0 {
		unitWeight = 1
	}

	if customQty != nil && *customQty > 0 {
		return *customQty, (*customQty) * unitWeight
	}

	u := strings.ToLower(strings.TrimSpace(unit))
	f := strings.ToLower(strings.TrimSpace(formula))

	var l, w, h float64
	if length != nil {
		l = *length
	}
	if width != nil {
		w = *width
	}
	if height != nil {
		h = *height
	}

	var qty float64

	switch f {
	case "cylinder": // 1/4 * pi * D^2 * T (lubang bor / bore pile / tiang silinder)
		depth := h
		if depth <= 0 && w > 0 {
			depth = w
		}
		if depth <= 0 {
			depth = 1
		}
		qty = 0.25 * math.Pi * l * l * depth

	case "area_circle": // 1/4 * pi * D^2 (lingkaran)
		qty = 0.25 * math.Pi * l * l

	case "area_pl": // P x L
		qty = l * w

	case "area_pt": // P x T
		qty = l * h

	case "area_lt": // L x T
		qty = w * h

	case "linear_p": // P (meter lari)
		qty = l

	case "linear_t": // T (meter lari tinggi)
		qty = h

	case "weight_rebar": // P * berat_jenis (kg)
		bj := w
		if bj <= 0 {
			bj = 1
		}
		qty = l * bj

	case "unit_only": // lot, pcs, unit
		qty = 1.0

	case "box": // P x L x T
		qty = l * w * h

	default:
		// Smart auto-detection fallback if formula not explicitly set
		switch u {
		case "lot", "ls", "lumpsum", "unit", "pcs", "titik", "buah", "set", "btg", "bh":
			qty = 1.0
		case "m'", "m", "meter", "ml":
			if l > 0 {
				qty = l
			} else if h > 0 {
				qty = h
			} else if w > 0 {
				qty = w
			}
		case "m2", "m²":
			if l > 0 && w > 0 {
				qty = l * w
			} else if l > 0 && h > 0 {
				qty = l * h
			} else if w > 0 && h > 0 {
				qty = w * h
			} else if l > 0 {
				qty = 0.25 * math.Pi * l * l
			}
		case "kg", "ton":
			if l > 0 && w > 0 {
				qty = l * w
			} else if l > 0 {
				qty = l
			}
		case "m3", "m³":
			if l > 0 && w > 0 && h > 0 {
				qty = l * w * h
			} else if l > 0 && h > 0 { // silinder D x T
				qty = 0.25 * math.Pi * l * l * h
			}
		default:
			if l > 0 && w > 0 && h > 0 {
				qty = l * w * h
			} else if l > 0 && w > 0 {
				qty = l * w
			} else if l > 0 && h > 0 {
				qty = l * h
			} else if l > 0 {
				qty = l
			}
		}
	}

	totalQty := qty * unitWeight
	return qty, totalQty
}

type ListParams struct {
	ProjectID   uint
	WorkspaceID uint
	Keyword     string
}

func (s *Service) List(params ListParams) ([]VolumeRowDTO, error) {
	volumes, err := s.repo.List(s.db, ListOptions{
		ProjectID:   params.ProjectID,
		WorkspaceID: params.WorkspaceID,
		Keyword:     strings.TrimSpace(params.Keyword),
	})
	if err != nil {
		return nil, err
	}

	data := make([]VolumeRowDTO, len(volumes))
	for i := range volumes {
		data[i] = toRowDTO(&volumes[i])
	}
	return data, nil
}

type CreateParams struct {
	ProjectID   uint
	WorkspaceID uint
	Body        CreateVolumeInput
}

func (s *Service) Create(params CreateParams) (*VolumeRowDTO, error) {
	input := params.Body
	projectID := params.ProjectID
	workspaceID := params.WorkspaceID

	if strings.TrimSpace(input.WorkItem) == "" || strings.TrimSpace(input.Unit) == "" {
		return nil, ErrRequiredFields
	}

	// References must belong to the active workspace.
	if s.crossWorkspaceRef("projects", projectID, workspaceID) {
		return nil, ErrCrossWorkspaceReference
	}

	var ahspID *uint
	if input.AhspID != nil && *input.AhspID != "" {
		if parsed, err := utils.ParseID(*input.AhspID); err == nil {
			if s.crossWorkspaceRef("ahsps", parsed, workspaceID) {
				return nil, ErrCrossWorkspaceReference
			}
			ahspID = &parsed
		}
	}

	var lVal, wVal, hVal *float64
	if input.Length != nil && *input.Length != "" {
		v, _ := strconv.ParseFloat(*input.Length, 64)
		lVal = &v
	}
	if input.Width != nil && *input.Width != "" {
		v, _ := strconv.ParseFloat(*input.Width, 64)
		wVal = &v
	}
	if input.Height != nil && *input.Height != "" {
		v, _ := strconv.ParseFloat(*input.Height, 64)
		hVal = &v
	}

	uWeight := 1.0
	if input.UnitWeight != "" {
		if w, err := strconv.ParseFloat(input.UnitWeight, 64); err == nil && w > 0 {
			uWeight = w
		}
	}

	formulaStr := ""
	if input.Formula != nil {
		formulaStr = *input.Formula
	}

	var customQty *float64
	if input.Quantity != nil && *input.Quantity != "" {
		if q, err := strconv.ParseFloat(*input.Quantity, 64); err == nil && q > 0 {
			customQty = &q
		}
	}

	qty, totalQty := calcQuantities(formulaStr, input.Unit, lVal, wVal, hVal, uWeight, customQty)

	var dateVal *time.Time
	if input.Date != nil && *input.Date != "" {
		if t, err := time.Parse("2006-01-02", *input.Date); err == nil {
			dateVal = &t
		}
	}

	vol := domain.Volume{
		ProjectID:     projectID,
		Group:         input.Group,
		AhspID:        ahspID,
		WorkItem:      input.WorkItem,
		Unit:          input.Unit,
		Date:          dateVal,
		Length:        lVal,
		Width:         wVal,
		Height:        hVal,
		Quantity:      qty,
		UnitWeight:    uWeight,
		TotalQuantity: totalQty,
		Formula:       formulaStr,
		Description:   input.Description,
	}

	if err := s.repo.Create(s.db, &vol); err != nil {
		return nil, err
	}

	dto := toRowDTO(&vol)
	return &dto, nil
}

type UpdateParams struct {
	ID   uint
	Body UpdateVolumeInput
}

func (s *Service) Update(params UpdateParams) (*VolumeRowDTO, error) {
	input := params.Body
	id := params.ID

	vol, err := s.repo.Find(s.db, FindOptions{ID: &id})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrVolumeNotFound
		}
		return nil, err
	}

	if input.Group != nil {
		vol.Group = *input.Group
	}
	if input.WorkItem != nil {
		vol.WorkItem = *input.WorkItem
	}
	if input.Unit != nil {
		vol.Unit = *input.Unit
	}
	if input.AhspID != nil {
		if *input.AhspID == "" {
			vol.AhspID = nil
		} else if parsed, err := utils.ParseID(*input.AhspID); err == nil {
			vol.AhspID = &parsed
		}
	}
	if input.Date != nil {
		if *input.Date != "" {
			if t, err := time.Parse("2006-01-02", *input.Date); err == nil {
				vol.Date = &t
			}
		} else {
			vol.Date = nil
		}
	}
	if input.Length != nil {
		if *input.Length != "" {
			v, _ := strconv.ParseFloat(*input.Length, 64)
			vol.Length = &v
		} else {
			vol.Length = nil
		}
	}
	if input.Width != nil {
		if *input.Width != "" {
			v, _ := strconv.ParseFloat(*input.Width, 64)
			vol.Width = &v
		} else {
			vol.Width = nil
		}
	}
	if input.Height != nil {
		if *input.Height != "" {
			v, _ := strconv.ParseFloat(*input.Height, 64)
			vol.Height = &v
		} else {
			vol.Height = nil
		}
	}
	if input.UnitWeight != nil {
		w, _ := strconv.ParseFloat(*input.UnitWeight, 64)
		if w <= 0 {
			w = 1.0
		}
		vol.UnitWeight = w
	}
	if input.Formula != nil {
		vol.Formula = *input.Formula
	}
	if input.Description != nil {
		vol.Description = *input.Description
	}

	var customQty *float64
	if input.Quantity != nil && *input.Quantity != "" {
		if q, err := strconv.ParseFloat(*input.Quantity, 64); err == nil && q > 0 {
			customQty = &q
		}
	}

	vol.Quantity, vol.TotalQuantity = calcQuantities(vol.Formula, vol.Unit, vol.Length, vol.Width, vol.Height, vol.UnitWeight, customQty)

	if err := s.repo.Update(s.db, vol); err != nil {
		return nil, err
	}

	dto := toRowDTO(vol)
	return &dto, nil
}

type DeleteParams struct {
	WorkspaceID uint
	ID          uint
}

func (s *Service) Delete(params DeleteParams) error {
	id := params.ID

	deleted, err := s.repo.Delete(s.db, id, params.WorkspaceID)
	if err != nil {
		return err
	}
	if !deleted {
		return ErrVolumeNotFound
	}
	return nil
}

package rab

import (
	"errors"
	"math"
	"strconv"
	"strings"

	"gorm.io/gorm"

	"musashi/backend/internal/domain"
	"musashi/backend/internal/feature/boq"
	"musashi/backend/utils"
)

var (
	ErrRabItemNotFound  = errors.New("rab item not found")
	ErrRequiredRabField = errors.New("work item and unit are required")
)

type Service interface {
	GetProjectRab(projectID uint, q string) (*RabResponseDTO, error)
	Create(projectID uint, input CreateRabItemInput) (*RabItemDTO, error)
	Update(id uint, input UpdateRabItemInput) (*RabItemDTO, error)
	Delete(id uint) error
}

type service struct {
	db    *gorm.DB
	repo  Repository
	items boq.ItemRepository
}

func NewService(db *gorm.DB, repo Repository, items boq.ItemRepository) Service {
	return &service{db: db, repo: repo, items: items}
}

func roundHalfUp(val float64) int64 {
	if val < 0 {
		return int64(math.Ceil(val - 0.5))
	}
	return int64(math.Floor(val + 0.5))
}

func (s *service) GetProjectRab(projectID uint, q string) (*RabResponseDTO, error) {
	items, err := s.repo.List(s.db, ListOptions{
		ProjectID: projectID,
		Keyword:   strings.TrimSpace(q),
	})
	if err != nil {
		return nil, err
	}

	var totalRab int64
	itemsDTO := make([]RabItemDTO, len(items))
	for i, item := range items {
		totalRab += item.TotalCost
		itemsDTO[i] = toDTO(&item)
	}

	return &RabResponseDTO{
		ProjectID: utils.FormatID(projectID),
		Items:     itemsDTO,
		TotalRab:  strconv.FormatInt(totalRab, 10),
	}, nil
}

func (s *service) Create(projectID uint, input CreateRabItemInput) (*RabItemDTO, error) {
	if strings.TrimSpace(input.WorkItem) == "" || strings.TrimSpace(input.Unit) == "" {
		return nil, ErrRequiredRabField
	}

	vol, _ := strconv.ParseFloat(input.Volume, 64)
	price, _ := strconv.ParseInt(input.UnitPrice, 10, 64)
	totalCost := roundHalfUp(vol * float64(price))

	var boqID *uint
	group := input.Group
	if input.BoqItemID != nil && *input.BoqItemID != "" {
		if parsed, err := utils.ParseID(*input.BoqItemID); err == nil {
			boqID = &parsed
			if b, err := s.items.Find(s.db, boq.FindOptions{ID: &parsed}); err == nil && b.Group != "" {
				group = b.Group
			}
		}
	}

	item := domain.RabItem{
		ProjectID: projectID,
		Group:     group,
		BoqItemID: boqID,
		WorkItem:  input.WorkItem,
		Unit:      input.Unit,
		Volume:    vol,
		UnitPrice: price,
		TotalCost: totalCost,
	}

	if err := s.repo.Create(s.db, &item); err != nil {
		return nil, err
	}

	dto := toDTO(&item)
	return &dto, nil
}

func (s *service) Update(id uint, input UpdateRabItemInput) (*RabItemDTO, error) {
	item, err := s.repo.Find(s.db, FindOptions{ID: &id})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrRabItemNotFound
		}
		return nil, err
	}

	if input.Group != nil {
		item.Group = *input.Group
	}
	if input.WorkItem != nil {
		item.WorkItem = *input.WorkItem
	}
	if input.Unit != nil {
		item.Unit = *input.Unit
	}
	if input.Volume != nil {
		v, _ := strconv.ParseFloat(*input.Volume, 64)
		item.Volume = v
	}
	if input.UnitPrice != nil {
		p, _ := strconv.ParseInt(*input.UnitPrice, 10, 64)
		item.UnitPrice = p
	}
	item.TotalCost = roundHalfUp(item.Volume * float64(item.UnitPrice))

	if err := s.repo.Update(s.db, item); err != nil {
		return nil, err
	}

	dto := toDTO(item)
	return &dto, nil
}

func (s *service) Delete(id uint) error {
	deleted, err := s.repo.Delete(s.db, id)
	if err != nil {
		return err
	}
	if !deleted {
		return ErrRabItemNotFound
	}
	return nil
}

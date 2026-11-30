package volume

import (
	"fmt"

	"musashi/backend/internal/domain"
	"musashi/backend/utils"
)

type VolumeRowDTO struct {
	ID            string  `json:"id"`
	Group         string  `json:"group"`
	WorkItem      string  `json:"work_item"`
	Unit          string  `json:"unit"`
	PlannedVolume string  `json:"planned_volume"`
	Date          *string `json:"date"`
	Length        *string `json:"length"`
	Width         *string `json:"width"`
	Height        *string `json:"height"`
	Quantity      string  `json:"quantity"`
	UnitWeight    string  `json:"unit_weight"`
	TotalQuantity string  `json:"total_quantity"`
	Formula       string  `json:"formula"`
	Description   string  `json:"description"`
}

type CreateVolumeInput struct {
	Group         string  `json:"group,omitempty"`
	AhspID        *string `json:"ahsp_id,omitempty"`
	WorkItem      string  `json:"work_item"`
	Unit          string  `json:"unit"`
	PlannedVolume string  `json:"planned_volume"`
	Date          *string `json:"date,omitempty"`
	Length        *string `json:"length,omitempty"`
	Width         *string `json:"width,omitempty"`
	Height        *string `json:"height,omitempty"`
	Formula       *string `json:"formula,omitempty"`
	Quantity      *string `json:"quantity,omitempty"`
	UnitWeight    string  `json:"unit_weight"`
	Description   string  `json:"description"`
}

type UpdateVolumeInput struct {
	Group         *string `json:"group,omitempty"`
	AhspID        *string `json:"ahsp_id,omitempty"`
	WorkItem      *string `json:"work_item,omitempty"`
	Unit          *string `json:"unit,omitempty"`
	PlannedVolume *string `json:"planned_volume,omitempty"`
	Date          *string `json:"date,omitempty"`
	Length        *string `json:"length,omitempty"`
	Width         *string `json:"width,omitempty"`
	Height        *string `json:"height,omitempty"`
	Formula       *string `json:"formula,omitempty"`
	Quantity      *string `json:"quantity,omitempty"`
	UnitWeight    *string `json:"unit_weight,omitempty"`
	Description   *string `json:"description,omitempty"`
}

func toRowDTO(v *domain.Volume) VolumeRowDTO {
	dto := VolumeRowDTO{
		ID:            utils.FormatID(v.ID),
		Group:         v.Group,
		WorkItem:      v.WorkItem,
		Unit:          v.Unit,
		PlannedVolume: fmt.Sprintf("%.4f", v.PlannedVolume),
		Quantity:      fmt.Sprintf("%.4f", v.Quantity),
		UnitWeight:    fmt.Sprintf("%.4f", v.UnitWeight),
		TotalQuantity: fmt.Sprintf("%.4f", v.TotalQuantity),
		Formula:       v.Formula,
		Description:   v.Description,
	}
	if v.Date != nil {
		d := v.Date.Format("2006-01-02")
		dto.Date = &d
	}
	if v.Length != nil {
		l := fmt.Sprintf("%.4f", *v.Length)
		dto.Length = &l
	}
	if v.Width != nil {
		w := fmt.Sprintf("%.4f", *v.Width)
		dto.Width = &w
	}
	if v.Height != nil {
		h := fmt.Sprintf("%.4f", *v.Height)
		dto.Height = &h
	}
	return dto
}

package unitpricecategory

import (
	"construct/backend/internal/domain"
	"construct/backend/utils"
)

type UnitPriceCategoryDTO struct {
	ID         string `json:"id"`
	Code       string `json:"code"`
	Name       string `json:"name"`
	CodePrefix string `json:"code_prefix"`
}

type CreateUnitPriceCategoryInput struct {
	Code       string `json:"code,omitempty" example:"LABOR"`
	Name       string `json:"name" example:"Labor" validate:"required"`
	CodePrefix string `json:"code_prefix" example:"LBR"`
}

type UpdateUnitPriceCategoryInput struct {
	Code       *string `json:"code,omitempty" example:"LABOR"`
	Name       *string `json:"name,omitempty" example:"Tenaga Kerja"`
	CodePrefix *string `json:"code_prefix,omitempty" example:"LBR"`
}

func toDTO(c *domain.UnitPriceCategoryRecord) UnitPriceCategoryDTO {
	return UnitPriceCategoryDTO{
		ID:         utils.FormatID(c.ID),
		Code:       c.Code,
		Name:       c.Name,
		CodePrefix: c.CodePrefix,
	}
}
